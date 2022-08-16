// Copyright (c) Huawei Technologies Co., Ltd. 2022-2022. All rights reserved.
package model

import (
	"github.com/stretchr/testify/assert"
	"hwcloudcli/meta"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
)

func TestConstructUrl(t *testing.T) {
	result := ConstructUrl("https", "test.endpoint", "/v3/auth/tokens", "")
	assert.Equal(t, "https://test.endpoint/v3/auth/tokens", result)
}

func TestGetMaskingIpData(t *testing.T) {
	message := `Get "https://test.endpoint/cli/latest/version.txt": dial tcp 127.0.0.1:443: i/o timeout`
	data := getMaskingIpData(message)
	assert.Equal(t, `Get "https://test.endpoint/cli/latest/version.txt": dial tcp *.*.*.*:443: i/o timeout`, data)

	message = `Get "https://test.endpoint/cli/latest/version.txt": dial tcp 127.0.1:443: i/o timeout`
	data = getMaskingIpData(message)
	assert.Equal(t, `Get "https://test.endpoint/cli/latest/version.txt": dial tcp 127.0.1:443: i/o timeout`, data)

	message = `Get "https://test.endpoint/cli/latest/version.txt": dial tcp 127.0.0.1: i/o timeout`
	data = getMaskingIpData(message)
	assert.Equal(t, `Get "https://test.endpoint/cli/latest/version.txt": dial tcp *.*.*.*: i/o timeout`, data)

	message = `Get "https://test.endpoint/v4/products?online_cli=true": Proxy Authentication Required`
	data = getMaskingIpData(message)
	assert.Equal(t, `Get "https://test.endpoint/v4/products?online_cli=true": Proxy Authentication Required`, data)

	message = `Get "https://test.endpoint/cli/latest/version.txt": dial tcp 0:0:0:0:0:0:0:1:443: i/o timeout`
	data = getMaskingIpData(message)
	assert.Equal(t, `Get "https://test.endpoint/cli/latest/version.txt": dial tcp *:*:*:*:*:*:*:*:443: i/o timeout`, data)
}

func TestGetUserAgentValue(t *testing.T) {
	meta.Environment = meta.G42GammaEnvironment
	userAgent := getUserAgentValue()
	assert.Equal(t, "G42Cloud-CLI/0.1", userAgent)
	meta.Environment = meta.BetaEnvironment
	err := os.Setenv("STACK", "cloudshell")
	assert.Nil(t, err)
	if err == nil {
		userAgent = getUserAgentValue()
		assert.Equal(t, "CloudShell-CLI/0.1", userAgent)
		err = os.Unsetenv("STACK")
		assert.Nil(t, err)
	}
	userAgent = getUserAgentValue()
	assert.Equal(t, "HCloud-CLI/0.1", userAgent)
}

func TestGetResponseBodyMap(t *testing.T) {
	response := &http.Response{Body: io.NopCloser(strings.NewReader("test")), StatusCode: 200}
	bodyMap, err := GetResponseBodyMap(response)
	assert.Nil(t, bodyMap)
	if err != nil {
		assert.Contains(t, err.Error(), "invalid character")
	}
	response.Body = io.NopCloser(strings.NewReader("{\"ss\":\"bb\"}"))
	bodyMap, err = GetResponseBodyMap(response)
	assert.Equal(t, map[string]interface{}{"ss": "bb"}, bodyMap)
	assert.Nil(t, err)
}
