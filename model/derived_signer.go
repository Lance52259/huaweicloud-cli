// Package model
// Copyright (c) 2026 Huawei Technologies Co., Ltd.
package model

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strings"
	"time"

	"golang.org/x/crypto/hkdf"

	"hwcloudcli/common"
	"hwcloudcli/config"
	"hwcloudcli/util"
)

type derivedAKSKAuth struct {
	ak                     []byte
	sk                     []byte
	st                     []byte
	derivedAuthServiceName string
	regionId               string
}

// 衍生AKSK方式
func signDerivedAKSK(req *http.Request, derivedAKSKAuth derivedAKSKAuth) error {
	if len(derivedAKSKAuth.ak) == 0 || len(derivedAKSKAuth.sk) == 0 {
		return util.UseTagError(util.GetMessageWithTwoParam(util.MSG_PROFILE_AUTH_MODE_PARAM_EMPTY_ERROR, string(common.AkSk), config.CliAccessKey+util.Comma+config.CliSecretKey))
	}
	if len(derivedAKSKAuth.st) > 0 {
		// 添加临时token：临时token必须和临时AKSK同时使用
		req.Header.Add(util.HeaderSecurityToken, string(derivedAKSKAuth.st))
	}

	// step1: 获取基准时间并添加header
	t := setBasicDateForHeader(req)

	// step2: 生成衍生AK/SK的Cred信息
	signedHeaderKeys := signedHeaders(req.Header)
	canonicalReq, err := canonicalRequest(req, signedHeaderKeys)
	if err != nil {
		return err
	}

	info := t.UTC().Format(util.DerivedDateFormat) + util.RefSeparator + derivedAKSKAuth.regionId + util.RefSeparator + derivedAKSKAuth.derivedAuthServiceName
	stringToSign, err := stringToSignDerived(canonicalReq, info, t)
	if err != nil {
		return err
	}

	derivedSk, err := getDerivationKey(derivedAKSKAuth.ak, derivedAKSKAuth.sk, info)
	if err != nil {
		return err
	}
	cert, err := signDerived(stringToSign, derivedSk)
	if err != nil {
		return err
	}

	req.Header[util.HeaderAuth] = []string{fmt.Sprintf("%s Credential=%s/%s, SignedHeaders=%s, Signature=%s", util.DerivationAlgorithm, derivedAKSKAuth.ak, info, joinSignedHeaders(signedHeaderKeys), cert)}
	return nil
}

// 获取header中除"content-type"外的键值列表
func signedHeaders(headers http.Header) []string {
	var signedHeaders []string
	for header := range headers {
		if strings.HasPrefix(strings.ToLower(header), strings.ToLower(util.HeaderContentType)) {
			continue
		}
		signedHeaders = append(signedHeaders, header)
	}
	sort.Strings(signedHeaders)
	return signedHeaders
}

// 对header值的内容以分号分隔
func joinSignedHeaders(signedHeaders []string) string {
	return strings.ToLower(strings.Join(signedHeaders, util.Semicolon))
}

// 获取request method/url/query/header/body的规范化信息
func canonicalRequest(req *http.Request, signedHeaders []string) (string, error) {
	var canonicalBodyStr string
	var err error

	if contentValue := req.Header.Get(util.HeaderContentSha256); contentValue != util.NullString {
		canonicalBodyStr = contentValue
	} else {
		canonicalBodyStr, err = canonicalBody(req)
		if err != nil {
			return util.NullString, err
		}
	}

	return fmt.Sprintf("%s\n%s\n%s\n%s\n%s\n%s",
		req.Method,
		canonicalURL(req.URL.Path),
		req.URL.RawQuery,
		canonicalHeaders(req, signedHeaders),
		joinSignedHeaders(signedHeaders), canonicalBodyStr), nil
}

// 获取规范化request header字符串信息
func canonicalHeaders(req *http.Request, signerHeaders []string) string {
	var headerList []string
	for _, signerHeader := range signerHeaders {
		if strings.EqualFold(signerHeader, util.HeaderHost) {
			req.Header[signerHeader] = []string{req.URL.Host}
		}
		value := req.Header[signerHeader]
		sort.Strings(value)
		for _, v := range value {
			headerList = append(headerList, strings.ToLower(signerHeader)+util.Colon+strings.TrimSpace(v))
		}
	}
	return fmt.Sprintf("%s\n", strings.Join(headerList, util.NewlineSeparator))
}

// Body体hash转换编码
func canonicalBody(req *http.Request) (string, error) {
	bodyBytes, err := RequestPayload(req)
	if err != nil {
		return util.NullString, err
	}
	hash := sha256.New()
	if bodyBytes == nil {
		bodyBytes = []byte(util.NullString)
	}
	_, err = hash.Write(bodyBytes)
	return fmt.Sprintf("%x", hash.Sum(nil)), err
}

func RequestPayload(req *http.Request) ([]byte, error) {
	if req.Body == nil {
		return []byte(""), nil
	}
	bodyBytes, err := io.ReadAll(req.Body)
	if err != nil {
		return []byte(""), err
	}
	// body 已读取完成，关闭失败通常意味着底层请求体流异常；继续签名并发送可能得到
	// 不一致的请求结果，因此这里显式关闭并返回错误。
	if closeErr := req.Body.Close(); closeErr != nil {
		return nil, util.CliTagError(util.GetMessageWithOneParam(util.MSG_CLOSE_REQUEST_BODY_FAILED, closeErr.Error()))
	}
	// 空 body 必须设为 http.NoBody 并显式设置 ContentLength=0，
	// 否则 Go 会因 req.Body != nil 且 ContentLength=0 改用 Transfer-Encoding: chunked，
	// 导致部分服务端等待 body 结束而超时；非空 body 重新包装并显式设置 ContentLength。
	if len(bodyBytes) == 0 {
		req.Body = http.NoBody
		req.ContentLength = 0
	} else {
		req.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))
		req.ContentLength = int64(len(bodyBytes))
	}
	return bodyBytes, nil
}

// request标准信息hash转换编码
func stringToSignDerived(canonicalRequest string, info string, t time.Time) (string, error) {
	hash := sha256.New()
	if _, err := hash.Write([]byte(canonicalRequest)); err != nil {
		return util.NullString, err
	}
	return fmt.Sprintf("%s\n%s\n%s\n%x",
		util.DerivationAlgorithm, t.UTC().Format(util.DerivedBasicDateFormat), info, hash.Sum(nil)), nil
}

func setBasicDateForHeader(req *http.Request) time.Time {
	// 若已设置时间，直接返回即可
	if date, ok := req.Header[HeaderXDate]; ok && len(date) > 0 {
		t, err := time.Parse(util.DerivedBasicDateFormat, date[0])
		if err == nil {
			return t
		}
	}
	t := time.Now()
	req.Header[HeaderXDate] = []string{t.UTC().Format(util.DerivedBasicDateFormat)}
	return t
}

// 获取标准化URI信息
func canonicalURL(path string) string {
	var uri []string
	for _, v := range strings.Split(path, util.RefSeparator) {
		uri = append(uri, util.EscapeQueryParam(v))
	}

	urlPath := strings.Join(uri, util.RefSeparator)
	if len(urlPath) == 0 || urlPath[len(urlPath)-1] != '/' {
		urlPath = urlPath + util.RefSeparator
	}
	return urlPath
}

// Create the HWS Signature.
func signDerived(stringToSign string, signingKey []byte) (string, error) {
	hm, err := hmacsha256(signingKey, stringToSign)
	return fmt.Sprintf("%x", hm), err
}

func hmacsha256(signingKey []byte, data string) ([]byte, error) {
	h := hmac.New(sha256.New, signingKey)
	if _, err := h.Write([]byte(data)); err != nil {
		return nil, err
	}
	return h.Sum(nil), nil
}

func getDerivationKey(ak []byte, sk []byte, info string) ([]byte, error) {
	derivationKeyReader := hkdf.New(sha256.New, sk, ak, []byte(info))
	derivationKey := make([]byte, 32)
	_, err := io.ReadFull(derivationKeyReader, derivationKey)
	return []byte(hex.EncodeToString(derivationKey)), err
}
