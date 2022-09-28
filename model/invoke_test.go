// Copyright (c) Huawei Technologies Co., Ltd. 2022-2022. All rights reserved.
package model

import (
	"bytes"
	"fmt"
	"github.com/stretchr/testify/assert"
	"hwcloudcli/config"
	"hwcloudcli/meta"
	"hwcloudcli/util"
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
	util.Environment = util.ECloudEnv
	userAgent := getUserAgentValue()
	assert.Equal(t, "ECloud-CLI/0.1", userAgent)
	util.Environment = util.G42Env
	userAgent = getUserAgentValue()
	assert.Equal(t, "G42Cloud-CLI/0.1", userAgent)
	util.Environment = util.BetaEnv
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

func TestSendSimpleRequest(t *testing.T) {
	request, err := http.NewRequest(util.GetMethod, util.NullString, bytes.NewBuffer([]byte(util.NullString)))
	assert.Nil(t, err)
	if err != nil {
		return
	}
	bodyMap, err := SendSimpleRequest(request, config.TimeoutMap[config.ReadTimeout], config.TimeoutMap[config.ConnectTimeout])
	assert.Nil(t, bodyMap)
	if err != nil {
		assert.Contains(t, err.Error(), "unsupported protocol scheme")
	}
	OriginRepoUrl = os.Getenv("originRepoUrl")
	servicesUrl := fmt.Sprintf("%slatest/%s/%s", OriginRepoUrl, meta.OfflineMetaRepo, meta.ServiceListOriginCnFile)
	request, err = http.NewRequest(util.GetMethod, servicesUrl+ShaSuffix, bytes.NewBuffer([]byte(util.NullString)))
	assert.Nil(t, err)
	if err != nil {
		return
	}

	request.Header.Add(util.HeaderContentType, TagApplicationJson)
	bodyMap, err = SendSimpleRequest(request, config.TimeoutMap[config.ReadTimeout], config.TimeoutMap[config.ConnectTimeout])
	assert.Nil(t, err)
	assert.NotNil(t, bodyMap.Body)
}

func TestIsAllowReqScheme(t *testing.T) {
	assert.True(t, isAllowReqScheme(TagHttps))
	assert.True(t, isAllowReqScheme("http"))
	assert.False(t, isAllowReqScheme("test"))
}

func TestSendRequest(t *testing.T) {
	request, err := http.NewRequest("GET", "testUrl", bytes.NewBuffer([]byte(util.NullString)))
	assert.Nil(t, err)
	_, err = SendRequest(request, 2)
	util.EqualError(t, err, fmt.Sprint(util.CliError, util.GetMessageWithOneParam(util.MSG_INVALID_REQUEST_PROTOCOL_ERROR, util.NullString)))
	config.ServicesUrl = os.Getenv("Api_Url") + "/v4/products?online_cli=true"
	request, err = http.NewRequest("GET", config.ServicesUrl, bytes.NewBuffer([]byte(util.NullString)))
	assert.Nil(t, err)
	_, err = SendRequest(request, -1)
	assert.Nil(t, err)
}
