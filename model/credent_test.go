// Copyright (c) 2026 Huawei Technologies Co., Ltd.
package model

import (
	"bytes"
	"fmt"
	"github.com/stretchr/testify/assert"
	"hwcloudcli/common"
	"hwcloudcli/config"
	"hwcloudcli/util"
	"net/http"
	"testing"
)

func TestGetCred(t *testing.T) {
	request, err := http.NewRequest(util.GetMethod, "test", bytes.NewBuffer([]byte(util.NullString)))
	assert.Nil(t, err)
	if err != nil {
		return
	}
	conf := &config.Conf{}
	conf.CreateConfiguration()
	assert.Nil(t, conf.GetErr)
	if conf.GetErr != nil {
		return
	}
	p := config.Profile{ProfileName: config.DefaultStr}
	p.SetConfiguration(conf.Configuration)
	err = GetCred(request, &p, common.XAuthToken)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_PROFILE_AUTH_MODE_PARAM_EMPTY_ERROR,
		string(common.XAuthToken), config.XAuthTokenParam)))

	p.XAuthToken = "tk"
	err = GetCred(request, &p, common.XAuthToken)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_INVALID_PROFILE_VALUE_ERROR,
		config.XAuthTokenParam, util.GetMessageWithOneParam(util.MSG_CONFIG_READ_FILE_ERROR,
			util.GetMessageWithOneParam(util.MSG_CONFIG_TAMPER_ERROR, util.CliShortName)))))

	err = p.SetToken(config.XAuthTokenOldParam, []byte("tk"))
	assert.Nil(t, err)
	if err != nil {
		return
	}
	err = GetCred(request, &p, common.XAuthToken)
	assert.Nil(t, err)

	p.AccessKeyId = "ak"
	err = GetCred(request, &p, common.AkSk)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_INVALID_PROFILE_VALUE_ERROR,
		config.AccessKeyParam, util.GetMessageWithOneParam(util.MSG_CONFIG_READ_FILE_ERROR,
			util.GetMessageWithOneParam(util.MSG_CONFIG_TAMPER_ERROR, util.CliShortName)))))

	err = p.SetAkAndSk(config.AccessKeyOldParam, config.SecretKeyOldParam, []byte("ak"), []byte("sk"))
	assert.Nil(t, err)
	if err != nil {
		return
	}

	err = GetCred(request, &p, common.AkSk)
	assert.Nil(t, err)

	err = GetCred(request, &p, util.NullString)
	assert.Nil(t, err)

	err = GetCred(request, &p, common.DerivedAkSk)
	assert.Nil(t, err)
}

func TestGetCred_SSO_DerivedSignAuthType(t *testing.T) {
	r, err := http.NewRequest(util.GetMethod, "test", bytes.NewBuffer([]byte(util.NullString)))
	assert.Nil(t, err)
	if err != nil {
		return
	}
	conf := &config.Conf{}
	conf.CreateConfiguration()
	assert.Nil(t, conf.GetErr)
	if conf.GetErr != nil {
		return
	}
	p := config.Profile{ProfileName: config.DefaultStr}
	p.AuthType = DerivedSignAuthType
	p.SetConfiguration(conf.Configuration)
	ssoAuth := &config.SsoAuth{StsToken: &config.StsToken{AccessKeyId: "ak", SecretAccessKey: "sk", SecurityToken: "st"}}
	p.SsoAuth = ssoAuth
	err = GetCred(r, &p, common.Sso)
	assert.Nil(t, err)
	assert.Contains(t, r.Header.Get(util.HeaderAuth), "V11-HMAC-SHA256 Credential=ak/")
	assert.Contains(t, r.Header.Get(util.HeaderAuth), "//iotdm, SignedHeaders=x-sdk-date;x-security-token, Signature=")
}

func TestGetCred_SSO_no_DerivedSignAuthType(t *testing.T) {
	r, err := http.NewRequest(util.GetMethod, "testsso", bytes.NewBuffer([]byte(util.NullString)))
	assert.Nil(t, err)
	if err != nil {
		return
	}
	conf := &config.Conf{}
	conf.CreateConfiguration()
	assert.Nil(t, conf.GetErr)
	if conf.GetErr != nil {
		return
	}
	p := config.Profile{ProfileName: config.DefaultStr}
	p.SetConfiguration(conf.Configuration)
	ssoAuth := &config.SsoAuth{StsToken: &config.StsToken{AccessKeyId: "ak", SecretAccessKey: "sk", SecurityToken: "st"}}
	p.SsoAuth = ssoAuth
	p.AuthType = ""
	err = GetCred(r, &p, common.Sso)
	assert.Nil(t, err)
	assert.Contains(t, r.Header.Get(util.HeaderAuth), "SDK-HMAC-SHA256 Access=ak, SignedHeaders=x-sdk-date;x-security-token, Signature=")
}

func TestGetCred_SSO_no_DerivedSignAuthType_error(t *testing.T) {
	conf := &config.Conf{}
	conf.CreateConfiguration()
	assert.Nil(t, conf.GetErr)
	if conf.GetErr != nil {
		return
	}
	p := config.Profile{ProfileName: config.DefaultStr}
	p.SetConfiguration(conf.Configuration)
	p.SsoAuth = &config.SsoAuth{StsToken: &config.StsToken{AccessKeyId: "ak"}}
	p.AuthType = ""
	r, err := http.NewRequest(util.GetMethod, "testsso", bytes.NewBuffer([]byte(util.NullString)))
	assert.Nil(t, err)
	if err != nil {
		return
	}
	err = GetCred(r, &p, common.Sso)
	assert.NotNil(t, err)
	assert.Equal(t, "", r.Header.Get(util.HeaderAuth))
}

func TestGetCredAKSK(t *testing.T) {
	request, err := http.NewRequest("GET", "requestUrl", nil)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	err = credAKSK(request, []byte("test"), []byte(util.NullString), []byte(util.NullString))
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_PROFILE_AUTH_MODE_PARAM_EMPTY_ERROR,
		aKSKAuthMode, config.AccessKeyParam+util.Comma+config.SecretKeyParam)))
	err = credAKSK(request, []byte(util.NullString), []byte("test"), []byte(util.NullString))
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_PROFILE_AUTH_MODE_PARAM_EMPTY_ERROR,
		aKSKAuthMode, config.AccessKeyParam+util.Comma+config.SecretKeyParam)))
	err = credAKSK(request, []byte("test"), []byte("test"), []byte(util.NullString))
	assert.Nil(t, err)
	assert.Len(t, request.Header, 2)
	err = credAKSK(request, []byte("test"), []byte("test"), []byte("test"))
	assert.Nil(t, err)
	assert.Len(t, request.Header, 3)
}

// TestGetCred_LegacyEncrypted 验证旧版本V1加密配置下业务调用被拦截并提示重新初始化
func TestGetCred_LegacyEncrypted(t *testing.T) {
	request, err := http.NewRequest(util.GetMethod, "test", bytes.NewBuffer([]byte(util.NullString)))
	assert.Nil(t, err)
	if err != nil {
		return
	}
	conf := &config.Conf{}
	conf.CreateConfiguration()
	assert.Nil(t, conf.GetErr)
	if conf.GetErr != nil {
		return
	}
	conf.Configuration.LegacyEncrypted = true

	p := config.Profile{ProfileName: config.DefaultStr}
	p.SetConfiguration(conf.Configuration)
	err = p.SetAkAndSk(config.AccessKeyOldParam, config.SecretKeyOldParam, []byte("testAK"), []byte("testSK"))
	assert.Nil(t, err)

	err = GetCred(request, &p, common.AkSk)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_CONFIG_LEGACY_ENCRYPTED_CALL_ERROR,
		util.CliShortName, util.CliShortName)))

	reqNormal, errNormal := http.NewRequest(util.GetMethod, "test", bytes.NewBuffer([]byte(util.NullString)))
	assert.Nil(t, errNormal)
	if errNormal != nil {
		return
	}
	normalConf := &config.Conf{}
	normalConf.CreateConfiguration()
	p.SetConfiguration(normalConf.Configuration)
	err = GetCred(reqNormal, &p, common.AkSk)
	assert.Nil(t, err)
}
