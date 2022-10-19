// Copyright (c) Huawei Technologies Co., Ltd. 2022-2022. All rights reserved.
package model

import (
	"bytes"
	"fmt"
	"github.com/stretchr/testify/assert"
	"hwcloudcli/config"
	"hwcloudcli/meta"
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
	configure, err := config.CreateConfiguration()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	profile := config.Profile{ProfileName: config.DefaultProfile}
	profile.SetConfiguration(configure)
	err = GetCred(request, &profile, meta.XAuthToken, "debugRequestHost")
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_PROFILE_AUTH_MODE_PARAM_EMPTY_ERROR, string(meta.XAuthToken), config.XAuthTokenWithCli)))

	profile.XAuthToken = "tk"
	err = GetCred(request, &profile, meta.XAuthToken, "debugRequestHost")
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_INVALID_PROFILE_VALUE_ERROR, config.XAuthTokenWithCli, util.GetMessageWithOneParam(util.MSG_READ_CONFIG_CONFIGURATION_TAMPER_ERROR, util.CliShortName))))

	err = profile.SetEncryptToken(config.XAuthToken, []byte("tk"))
	assert.Nil(t, err)
	if err != nil {
		return
	}
	err = GetCred(request, &profile, meta.XAuthToken, "debugRequestHost")
	assert.Nil(t, err)

	profile.AccessKeyId = "tk"
	err = GetCred(request, &profile, meta.ObsAkSk, "debugRequestHost")
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_INVALID_PROFILE_VALUE_ERROR, config.AccessKeyWithCli, util.GetMessageWithOneParam(util.MSG_READ_CONFIG_CONFIGURATION_TAMPER_ERROR, util.CliShortName))))

	err = GetCred(request, &profile, meta.AkSk, "debugRequestHost")
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_INVALID_PROFILE_VALUE_ERROR, config.AccessKeyWithCli, util.GetMessageWithOneParam(util.MSG_READ_CONFIG_CONFIGURATION_TAMPER_ERROR, util.CliShortName))))

	err = profile.SetEncryptAkAndSk(config.AccessKey, config.SecretKey, []byte("ak"), []byte("sk"))
	assert.Nil(t, err)
	if err != nil {
		return
	}
	err = GetCred(request, &profile, meta.ObsAkSk, "debugRequestHost")
	assert.Nil(t, err)

	err = GetCred(request, &profile, meta.AkSk, "debugRequestHost")
	assert.Nil(t, err)

	err = GetCred(request, &profile, util.NullString, "debugRequestHost")
	assert.Nil(t, err)

	err = GetCred(request, &profile, meta.DerivedAkSk, "debugRequestHost")
	assert.Nil(t, err)
}

func TestGetCredAKSK(t *testing.T) {
	request, err := http.NewRequest("GET", "requestUrl", nil)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	err = credAKSK(request, []byte("test"), []byte(util.NullString), []byte(util.NullString))
	assert.NotNil(t, err)
	err = credAKSK(request, []byte(util.NullString), []byte("test"), []byte(util.NullString))
	assert.NotNil(t, err)
	err = credAKSK(request, []byte("test"), []byte("test"), []byte(util.NullString))
	assert.Nil(t, err)
	assert.Len(t, request.Header, 2)
	err = credAKSK(request, []byte("test"), []byte("test"), []byte("test"))
	assert.Nil(t, err)
	assert.Len(t, request.Header, 3)
}

