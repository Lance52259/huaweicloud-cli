// Copyright (c) Huawei Technologies Co., Ltd. 2022-2023. All rights reserved.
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
