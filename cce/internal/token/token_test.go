// Copyright (c) 2026 Huawei Technologies Co., Ltd.
package token

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestGenerateTokenSuccess(t *testing.T) {
	opts := &Options{
		AccessKey:   []byte("test-ak"),
		SecretKey:   []byte("test-sk"),
		ProjectID:   "project-123",
		ClusterID:   "cluster-456",
		Region:      "cn-north-4",
		STSEndpoint: "https://sts.cn-north-4.myhuaweicloud.com",
	}

	token, err := GenerateToken(opts)

	if err != nil {
		t.Fatal(err)
	}
	assert.True(t, strings.HasPrefix(token.Token, tokenPrefixV1), "token should have prefix %q, got %q", tokenPrefixV1, token.Token)

	now := time.Now()
	assert.True(t, token.ExpirationTimestamp.After(now.Add(12*time.Minute)), "expiration should be ~14 minutes in the future")
	assert.True(t, token.ExpirationTimestamp.Before(now.Add(16*time.Minute)), "expiration should be ~14 minutes in the future")

	_, err = base64.RawURLEncoding.DecodeString(strings.TrimPrefix(token.Token, tokenPrefixV1))
	if err != nil {
		t.Fatal(err)
	}
}

func TestGenerateTokenValidationError(t *testing.T) {
	opts := &Options{
		AccessKey: []byte("test-ak"),
		SecretKey: []byte("test-sk"),
		ProjectID: "project-123",
		ClusterID: "cluster-456",
	}

	token, err := GenerateToken(opts)

	assert.Nil(t, token)
	if err == nil {
		t.Fatal("expected error")
	}
	assert.Contains(t, err.Error(), "invalid options")
	assert.Contains(t, err.Error(), "region is required")
}

func TestGenerateTokenInvalidEndpoint(t *testing.T) {
	opts := &Options{
		AccessKey:   []byte("test-ak"),
		SecretKey:   []byte("test-sk"),
		ProjectID:   "project-123",
		ClusterID:   "cluster-456",
		Region:      "cn-north-4",
		STSEndpoint: "://invalid",
	}

	token, err := GenerateToken(opts)

	assert.Nil(t, token)
	if err == nil {
		t.Fatal("expected error")
	}
	assert.Contains(t, err.Error(), "failed to generate presigned URL")
}

func TestFormatJSONWithEmptyEnv(t *testing.T) {
	t.Setenv(execInfoEnvKey, "")

	out, err := FormatJSON(&Token{
		Token:               "cce-k8s-v1.abc",
		ExpirationTimestamp: time.Now().Add(14 * time.Minute),
	})

	if err != nil {
		t.Fatal(err)
	}
	assert.True(t, strings.Contains(out, `"apiVersion":"client.authentication.k8s.io/v1beta1"`), out)
	assert.True(t, strings.Contains(out, `"kind":"ExecCredential"`), out)
	assert.True(t, strings.Contains(out, `"token":"cce-k8s-v1.abc"`), out)
}

func TestFormatJSONWithValidExecInfoEnv(t *testing.T) {
	t.Setenv(execInfoEnvKey, `{"apiVersion":"client.authentication.k8s.io/v1","kind":"ExecCredential","spec":{}}`)

	out, err := FormatJSON(&Token{
		Token:               "cce-k8s-v1.abc",
		ExpirationTimestamp: time.Now().Add(14 * time.Minute),
	})

	if err != nil {
		t.Fatal(err)
	}
	assert.True(t, strings.Contains(out, `"apiVersion":"client.authentication.k8s.io/v1"`), out)
}

func TestFormatJSONWithInvalidExecInfoEnv(t *testing.T) {
	t.Setenv(execInfoEnvKey, "not-a-valid-json")

	out, err := FormatJSON(&Token{
		Token:               "cce-k8s-v1.abc",
		ExpirationTimestamp: time.Now().Add(14 * time.Minute),
	})

	if err != nil {
		t.Fatal(err)
	}
	assert.True(t, strings.Contains(out, `"apiVersion":"client.authentication.k8s.io/v1beta1"`), out)
}

func TestGeneratePresignedURLSuccess(t *testing.T) {
	opts := &Options{
		AccessKey:     []byte("test-ak"),
		SecretKey:     []byte("test-sk"),
		SecurityToken: []byte("test-st"),
		ProjectID:     "project-123",
		ClusterID:     "cluster-456",
		STSEndpoint:   "https://sts.cn-north-4.myhuaweicloud.com",
	}

	presignedURL, headers, err := generatePresignedURL(opts)

	if err != nil {
		t.Fatal(err)
	}
	assert.Equal(t, "https://sts.cn-north-4.myhuaweicloud.com/v5/caller-identity", presignedURL)
	assert.Equal(t, "project-123", headers.Get(headerProjectID))
	assert.Equal(t, "cluster-456", headers.Get(headerClusterID))
	assert.Equal(t, "test-st", headers.Get(headerSecurityToken))
	assert.True(t, strings.HasPrefix(headers.Get(headerAuthorization), "SDK-HMAC-SHA256 Access=test-ak, SignedHeaders="), headers.Get(headerAuthorization))
	assert.True(t, strings.Contains(headers.Get(headerAuthorization), "Signature="), headers.Get(headerAuthorization))

	dateStr := headers.Get(headerSdkDate)
	assert.NotEmpty(t, dateStr)
	assert.Regexp(t, regexp.MustCompile(`^\d{8}T\d{6}Z$`), dateStr)
}

func TestGeneratePresignedURLInvalidEndpoint(t *testing.T) {
	opts := &Options{
		AccessKey:   []byte("test-ak"),
		SecretKey:   []byte("test-sk"),
		ProjectID:   "project-123",
		ClusterID:   "cluster-456",
		STSEndpoint: "://invalid",
	}

	presignedURL, headers, err := generatePresignedURL(opts)

	assert.Empty(t, presignedURL)
	assert.Nil(t, headers)
	if err == nil {
		t.Fatal("expected error")
	}
	assert.Contains(t, err.Error(), "invalid STS endpoint URL")
}

func TestSignRequestWithSecurityToken(t *testing.T) {
	req, err := http.NewRequest(http.MethodGet, "https://sts.example.com/v5/caller-identity", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set(headerProjectID, "project-123")

	signRequest(req, []byte("ak"), []byte("sk"), []byte("st"))

	assert.Equal(t, "st", req.Header.Get(headerSecurityToken))
	dateStr := req.Header.Get(headerSdkDate)
	assert.Regexp(t, regexp.MustCompile(`^\d{8}T\d{6}Z$`), dateStr)
	auth := req.Header.Get(headerAuthorization)
	assert.True(t, strings.HasPrefix(auth, "SDK-HMAC-SHA256 Access=ak, SignedHeaders="), auth)
	assert.True(t, strings.Contains(auth, "Signature="), auth)
}

func TestSignRequestWithoutSecurityToken(t *testing.T) {
	req, err := http.NewRequest(http.MethodGet, "https://sts.example.com/v5/caller-identity", nil)
	if err != nil {
		t.Fatal(err)
	}

	signRequest(req, []byte("ak"), []byte("sk"), nil)

	assert.Equal(t, "", req.Header.Get(headerSecurityToken))
	assert.NotEmpty(t, req.Header.Get(headerAuthorization))
}

func TestGetSignedHeaders(t *testing.T) {
	req, err := http.NewRequest(http.MethodGet, "https://sts.example.com/", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("X-Beta", "1")
	req.Header.Set("X-Alpha", "2")
	req.Header.Set("X-Gamma", "3")

	headers := getSignedHeaders(req)

	assert.Equal(t, []string{"x-alpha", "x-beta", "x-gamma"}, headers)
}

func TestBuildCanonicalRequest(t *testing.T) {
	req, err := http.NewRequest(http.MethodGet, "https://sts.example.com/v5/caller-identity?a=1&b=2", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("X-Test", "value")

	canonical := buildCanonicalRequest(req, []string{"x-test"})

	lines := strings.Split(canonical, "\n")
	if len(lines) != 7 {
		t.Fatalf("expected 7 canonical lines, got %d: %q", len(lines), canonical)
	}
	assert.Equal(t, http.MethodGet, lines[0])
	assert.Equal(t, "/v5/caller-identity/", lines[1])
	assert.Equal(t, "a=1&b=2", lines[2])
	assert.Equal(t, "x-test:value", lines[3])
	assert.Equal(t, "", lines[4])
	assert.Equal(t, "x-test", lines[5])
	assert.Equal(t, fmt.Sprintf("%x", sha256.Sum256([]byte{})), lines[6])
}

func TestCanonicalURI(t *testing.T) {
	assert.Equal(t, "/", canonicalURI(""))
	assert.Equal(t, "/path/", canonicalURI("/path"))
	assert.Equal(t, "/path/", canonicalURI("/path/"))
}

func TestCanonicalQueryString(t *testing.T) {
	assert.Equal(t, "", canonicalQueryString(map[string][]string{}))
	assert.Equal(t, "a=1&b=2", canonicalQueryString(map[string][]string{
		"b": {"2"},
		"a": {"1"},
	}))
	assert.Equal(t, "a=1&a=2&b=3", canonicalQueryString(map[string][]string{
		"a": {"2", "1"},
		"b": {"3"},
	}))
}

func TestBuildCanonicalHeaders(t *testing.T) {
	req, err := http.NewRequest(http.MethodGet, "https://example.com/", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Host = "example.com"
	req.Header.Set("X-Multi", "b")
	req.Header.Add("X-Multi", "a")
	req.Header.Set("X-Single", "c")

	out := buildCanonicalHeaders(req, []string{"host", "x-multi", "x-single"})

	assert.Equal(t, "host:example.com\nx-multi:a\nx-multi:b\nx-single:c\n", out)
}

func TestBuildStringToSign(t *testing.T) {
	canonicalRequest := "GET\n/v5/caller-identity/\n\n\n\nabc123"
	dateStr := "20260101T000000Z"

	out := buildStringToSign(canonicalRequest, dateStr)

	hash := sha256.Sum256([]byte(canonicalRequest))
	expected := fmt.Sprintf("SDK-HMAC-SHA256\n%s\n%x", dateStr, hash)
	assert.Equal(t, expected, out)
}

func TestComputeSignature(t *testing.T) {
	stringToSign := "SDK-HMAC-SHA256\n20260101T000000Z\nabc123"
	key := []byte("secret-key")

	out := computeSignature(stringToSign, key)

	h := hmac.New(sha256.New, key)
	if _, err := h.Write([]byte(stringToSign)); err != nil {
		t.Fatal(err)
	}
	expected := fmt.Sprintf("%x", h.Sum(nil))
	assert.Equal(t, expected, out)
}

func TestBuildAuthHeaderValue(t *testing.T) {
	out := buildAuthHeaderValue("sig123", "ak", []string{"host", "x-test"})

	assert.Equal(t, "SDK-HMAC-SHA256 Access=ak, SignedHeaders=host;x-test, Signature=sig123", out)
}

func TestHeadersToMap(t *testing.T) {
	headers := http.Header{}
	headers.Set("X-One", "1")
	headers.Add("X-Two", "a")
	headers.Add("X-Two", "b")

	m := headersToMap(headers)

	assert.Equal(t, []string{"1"}, m["X-One"])
	assert.Equal(t, []string{"a", "b"}, m["X-Two"])
}

func TestEncodeTokenPayload(t *testing.T) {
	headers := http.Header{}
	headers.Set("X-Project-Id", "project-123")

	encoded, err := encodeTokenPayload("https://sts.example.com/v5/caller-identity", headers)

	if err != nil {
		t.Fatal(err)
	}
	raw, err := base64.RawURLEncoding.DecodeString(encoded)
	if err != nil {
		t.Fatal(err)
	}

	var payload tokenPayload
	err = json.Unmarshal(raw, &payload)
	if err != nil {
		t.Fatal(err)
	}
	assert.Equal(t, "https://sts.example.com/v5/caller-identity", payload.URL)
	assert.Equal(t, []string{"project-123"}, payload.Headers["X-Project-Id"])
}
