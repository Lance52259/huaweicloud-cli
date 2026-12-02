// Copyright (c) 2026 Huawei Technologies Co., Ltd.
package token

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"sort"
	"strings"
	"time"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/pkg/apis/clientauthentication"
	clientauthv1beta1 "k8s.io/client-go/pkg/apis/clientauthentication/v1beta1"
	"hwcloudcli/util"
)

// Token represents a Kubernetes token with expiration
type Token struct {
	Token               string
	ExpirationTimestamp time.Time
}

const (
	// KindExecCredential is the Kubernetes API kind for ExecCredential
	kindExecCredential         = "ExecCredential"
	execInfoEnvKey             = "KUBERNETES_EXEC_INFO"
	presignedRequestExpiration = 15 * time.Minute
	// 使用 /v5/caller-identity 接口路径，与 cce-iam-authenticator 保持一致，集群侧 token 校验依赖此路径
	callerIdentityAPIPath = "/v5/caller-identity"
	// token 前缀使用 cce-k8s-v1.，与集群侧验证逻辑保持一致
	tokenPrefixV1       = "cce-k8s-v1."
	headerProjectID     = "X-Project-Id"
	headerClusterID     = "X-Cluster-Id"
	headerSdkDate       = "X-Sdk-Date"
	headerSecurityToken = "X-Security-Token"
	headerAuthorization = "Authorization"
	algoSDKHMAC         = "SDK-HMAC-SHA256"
)

// GenerateToken generates a Kubernetes token with proper expiration
func GenerateToken(opts *Options) (*Token, error) {
	if err := opts.Validate(); err != nil {
		return nil, fmt.Errorf("invalid options: %w", err)
	}
	defer util.ClearByteMemory(opts.AccessKey, opts.SecretKey, opts.SecurityToken)

	presignedURL, headers, err := generatePresignedURL(opts)
	if err != nil {
		return nil, fmt.Errorf("failed to generate presigned URL: %w", err)
	}

	encodedToken, err := encodeTokenPayload(presignedURL, headers)
	if err != nil {
		return nil, fmt.Errorf("failed to encode token payload: %w", err)
	}

	// Set token expiration to 14 minutes from now (1 minute buffer)
	tokenExpiration := time.Now().Add(presignedRequestExpiration - 1*time.Minute)

	return &Token{
		Token:               tokenPrefixV1 + encodedToken,
		ExpirationTimestamp: tokenExpiration,
	}, nil
}

// FormatJSON formats the token as JSON for Kubernetes exec credential
func FormatJSON(t *Token) (string, error) {
	apiVersion := clientauthv1beta1.SchemeGroupVersion.String()
	env := os.Getenv(execInfoEnvKey)

	if env != "" {
		cred := &clientauthentication.ExecCredential{}
		if err := json.Unmarshal([]byte(env), cred); err == nil {
			apiVersion = cred.APIVersion
		}
	}

	expirationTimestamp := metav1.NewTime(t.ExpirationTimestamp)
	execInput := &clientauthv1beta1.ExecCredential{
		TypeMeta: metav1.TypeMeta{
			APIVersion: apiVersion,
			Kind:       kindExecCredential,
		},
		Status: &clientauthv1beta1.ExecCredentialStatus{
			ExpirationTimestamp: &expirationTimestamp,
			Token:               t.Token,
		},
	}

	enc, err := json.Marshal(execInput)
	if err != nil {
		return "", fmt.Errorf("failed to marshal exec credential: %w", err)
	}

	return string(enc), nil
}

// generatePresignedURL 创建预签名 URL 和请求头
func generatePresignedURL(opts *Options) (string, http.Header, error) {
	base, err := url.Parse(opts.STSEndpoint)
	if err != nil {
		return "", nil, fmt.Errorf("invalid STS endpoint URL: %w", err)
	}
	fullURL := base.ResolveReference(&url.URL{Path: callerIdentityAPIPath}).String()

	req, err := http.NewRequest(http.MethodGet, fullURL, nil)
	if err != nil {
		return "", nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header = make(http.Header)
	req.Header.Set(headerProjectID, opts.ProjectID)
	req.Header.Set(headerClusterID, opts.ClusterID)

	signRequest(req, opts.AccessKey, opts.SecretKey, opts.SecurityToken)

	return req.URL.String(), req.Header, nil
}

// signRequest 使用 HMAC-SHA256 对请求签名，签名逻辑与 cce-iam-authenticator 的 core.Signer 保持一致
func signRequest(r *http.Request, accessKey, secretKey, securityToken []byte) {
	t := time.Now()
	dateStr := t.UTC().Format("20060102T150405Z")

	r.Header.Set(headerSdkDate, dateStr)
	if len(securityToken) > 0 {
		r.Header.Set(headerSecurityToken, string(securityToken))
	}

	// 收集 SignedHeaders：遍历 request header，不含 host
	signedHeaders := getSignedHeaders(r)

	canonicalRequest := buildCanonicalRequest(r, signedHeaders)

	// 构建 StringToSign
	stringToSign := buildStringToSign(canonicalRequest, dateStr)

	// 使用原始 SecretKey 作为签名密钥，不做二次 HMAC 派生
	signature := computeSignature(stringToSign, secretKey)

	authHeader := buildAuthHeaderValue(signature, string(accessKey), signedHeaders)
	r.Header.Set(headerAuthorization, authHeader)
}

// getSignedHeaders 收集 request header 中的所有 key（不含 host），转小写并排序
func getSignedHeaders(r *http.Request) []string {
	var a []string
	for key := range r.Header {
		a = append(a, strings.ToLower(key))
	}
	sort.Strings(a)
	return a
}

// buildCanonicalRequest 构建规范化请求字符串
func buildCanonicalRequest(r *http.Request, signedHeaders []string) string {
	canURI := canonicalURI(r.URL.Path)
	queryStr := canonicalQueryString(r.URL.Query())
	canHeaders := buildCanonicalHeaders(r, signedHeaders)
	payloadHash := fmt.Sprintf("%x", sha256.Sum256([]byte{}))

	return fmt.Sprintf("%s\n%s\n%s\n%s\n%s\n%s",
		r.Method, canURI, queryStr, canHeaders,
		strings.Join(signedHeaders, ";"), payloadHash)
}

// canonicalURI 规范化 URI，末尾补 "/"
func canonicalURI(path string) string {
	urlpath := path
	if urlpath == "" || urlpath[len(urlpath)-1] != '/' {
		urlpath = urlpath + "/"
	}
	return urlpath
}

// canonicalQueryString 规范化查询字符串
func canonicalQueryString(query map[string][]string) string {
	var keys []string
	for key := range query {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	var parts []string
	for _, key := range keys {
		vals := query[key]
		sort.Strings(vals)
		for _, v := range vals {
			parts = append(parts, fmt.Sprintf("%s=%s", key, v))
		}
	}
	return strings.Join(parts, "&")
}

// buildCanonicalHeaders 规范化 header，末尾加 \n
func buildCanonicalHeaders(r *http.Request, signedHeaders []string) string {
	var a []string
	headerMap := make(map[string][]string)
	for k, v := range r.Header {
		headerMap[strings.ToLower(k)] = v
	}
	for _, key := range signedHeaders {
		value := headerMap[key]
		if key == "host" {
			value = []string{r.Host}
		}
		sort.Strings(value)
		for _, v := range value {
			a = append(a, key+":"+strings.TrimSpace(v))
		}
	}
	return fmt.Sprintf("%s\n", strings.Join(a, "\n"))
}

// buildStringToSign 构建待签名字符串
func buildStringToSign(canonicalRequest string, dateStr string) string {
	hash := sha256.New()
	hash.Write([]byte(canonicalRequest))
	return fmt.Sprintf("%s\n%s\n%x", algoSDKHMAC, dateStr, hash.Sum(nil))
}

// computeSignature 使用原始 SecretKey 计算 HMAC-SHA256 签名
func computeSignature(stringToSign string, key []byte) string {
	h := hmac.New(sha256.New, key)
	h.Write([]byte(stringToSign))
	return fmt.Sprintf("%x", h.Sum(nil))
}

// buildAuthHeaderValue 构建 Authorization header 值
func buildAuthHeaderValue(signature, accessKey string, signedHeaders []string) string {
	return fmt.Sprintf("%s Access=%s, SignedHeaders=%s, Signature=%s",
		algoSDKHMAC, accessKey, strings.Join(signedHeaders, ";"), signature)
}

// encodeTokenPayload 使用 RawURLEncoding 编码 token payload，与 cce-iam-authenticator 保持一致
func encodeTokenPayload(url string, headers http.Header) (string, error) {
	// payload 使用短字段名 "u" 和 "h"，与集群侧验证逻辑保持一致
	payload := tokenPayload{
		URL:     url,
		Headers: headersToMap(headers),
	}

	data, err := json.Marshal(payload)
	if err != nil {
		return "", fmt.Errorf("failed to marshal token payload: %w", err)
	}

	// 使用 RawURLEncoding（不含填充符），与 cce-iam-authenticator 保持一致
	return base64.RawURLEncoding.EncodeToString(data), nil
}

// headersToMap 将 http.Header 转换为 map[string][]string
func headersToMap(headers http.Header) map[string][]string {
	result := make(map[string][]string)
	for k, v := range headers {
		result[k] = v
	}
	return result
}

// tokenPayload token payload 结构，字段名 "u" 和 "h" 与 cce-iam-authenticator 保持一致
type tokenPayload struct {
	URL     string              `json:"u"`
	Headers map[string][]string `json:"h"`
}
