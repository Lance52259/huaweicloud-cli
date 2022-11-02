// Copyright (c) Huawei Technologies Co., Ltd. 2021-2022. All rights reserved.
package config

import (
	"github.com/stretchr/testify/assert"
	"hwcloudcli/meta"
	"hwcloudcli/util"
	"testing"
)

func TestCheckAKSKLen(t *testing.T) {
	err := CheckParamLen(AccessKey, AccessKey, []byte("xx"))
	assert.Nil(t, err)
	err = CheckParamLen(SecretKey, SecretKey, []byte("testSecretAccessKeyIdValueOfNormalLength"))
	assert.Nil(t, err)

	err = CheckParamLen(AccessKey, AccessKey, []byte("TESTACCESSKEYIDVALUE1"))
	assert.NotNil(t, err)
	err = CheckParamLen(SecretKey, SecretKey, []byte("testSecretAccessKeyIdValueOfNormalLength1"))
	assert.NotNil(t, err)
}

func TestCheckRetryCount(t *testing.T) {
	value, result := CheckRetryCount(RetryCountWithCli, &meta.InputParamValue{Value: "1", HasParsed: true})
	assert.Equal(t, 1, value)
	assert.Nil(t, result)
	value, result = CheckRetryCount(RetryCountWithCli, &meta.InputParamValue{Value: "6", HasParsed: true})
	assert.Equal(t, 6, value)
	assert.NotNil(t, result)
	value, result = CheckRetryCount(RetryCount, &meta.InputParamValue{Value: "-1", HasParsed: true})
	assert.Equal(t, -1, value)
	assert.NotNil(t, result)
	value, result = CheckRetryCount(RetryCountWithCli, &meta.InputParamValue{Value: "aa", HasParsed: true})
	assert.Equal(t, 0, value)
	assert.NotNil(t, result)
}

func TestCheckConfigureFormat(t *testing.T) {
	var paramMap meta.InputParams
	conf := &Conf{ConfigureErr: util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_CONFIGURATION_NOT_EXIST_ERROR, util.CliShortName))}
	CheckConfigureFormat(conf, paramMap)
	assert.True(t, true)
	configuration, err := CreateConfiguration()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	conf.ConfigureErr = nil
	conf.Configuration = configuration
	CheckConfigureFormat(conf, paramMap)
	util.RemovePath(meta.ConfigPath, meta.RootsFilePath, meta.RootKeyPath)
}
