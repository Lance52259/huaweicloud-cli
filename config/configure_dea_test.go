// Copyright (c) Huawei Technologies Co., Ltd. 2023-2023. All rights reserved.
package config

import (
	"fmt"
	"github.com/stretchr/testify/assert"
	"hwcloudcli/common"
	"hwcloudcli/util"
	"testing"
)

var profileParam = common.InputParams{
	RegionWithCli:     &common.InputParam{Value: "cn-north-7", HasParsed: true},
	AccessKeyWithCli:  &common.InputParam{Value: "TestAK", HasParsed: true},
	SecretKeyWithCli:  &common.InputParam{Value: "TestSKTestSK", HasParsed: true},
	XAuthTokenWithCli: &common.InputParam{Value: "TestToken", HasParsed: true},
}

func TestGetInputLocalDea(t *testing.T) {
	m := common.InputParams{}
	d, err := getInputLocalDea(m)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, util.IntlDea, d)
	m = common.InputParams{LocalDea: &common.InputParam{Value: "test", HasParsed: true}}
	_, err = getInputLocalDea(m)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_CONFIG_ENUM_UNSUPPORT_ERROR, LocalDea, util.BracketJoined(util.GetDeaList()))))
	m = common.InputParams{LocalDea: &common.InputParam{Value: util.GMDea.String(), HasParsed: true}}
	d, err = getInputLocalDea(m)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, util.GMDea, d)
	assert.Empty(t, m)
}

func TestChangeDea_IntlToGm(t *testing.T) {
	c, err := createConfigurationByDea(util.IntlDea)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	err = ModifyProfile(c, "intlToGm", profileParam)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, util.IntlDea, c.LocalDea)
	assert.Equal(t, len(c.Crypter), len(c.Nonce))
	if !assert.Len(t, c.Profiles, 1) {
		return
	}
	bytes, err := base64Decode(c.Profiles[0].AccessKeyId)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	test, err := util.GetDeaEncryptor(util.IntlDea).Decrypt(bytes, []byte(c.Profiles[0].config.Crypter), []byte(c.Profiles[0].config.Nonce))
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, profileParam[AccessKeyWithCli].Value, string(test))
	err = c.changeDea(util.GMDea.String())
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, util.GMDea, c.LocalDea)
	assert.Equal(t, len(c.Nonce), len(c.Crypter)*2)
	if !assert.Len(t, c.Profiles, 1) {
		return
	}
	bytes, err = base64Decode(c.Profiles[0].AccessKeyId)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	test, err = util.GetDeaEncryptor(util.GMDea).Decrypt(bytes, []byte(c.Profiles[0].config.Crypter), []byte(c.Profiles[0].config.Nonce))
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, profileParam[AccessKeyWithCli].Value, string(test))
}

func TestChangeDea_GmToIntl(t *testing.T) {
	c, err := createConfigurationByDea(util.GMDea)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	err = ModifyProfile(c, "gmToIntl", profileParam)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, util.GMDea, c.LocalDea)
	assert.Equal(t, len(c.Nonce), len(c.Crypter)*2)
	if !assert.Len(t, c.Profiles, 1) {
		return
	}
	bytes, err := base64Decode(c.Profiles[0].SecretAccessKey)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	test, err := util.GetDeaEncryptor(util.GMDea).Decrypt(bytes, []byte(c.Profiles[0].config.Crypter), []byte(c.Profiles[0].config.Nonce))
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, profileParam[SecretKeyWithCli].Value, string(test))
	err = c.changeDea(util.IntlDea.String())
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, util.IntlDea, c.LocalDea)
	assert.Equal(t, len(c.Crypter), len(c.Nonce))
	if !assert.Len(t, c.Profiles, 1) {
		return
	}
	bytes, err = base64Decode(c.Profiles[0].SecretAccessKey)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	test, err = util.GetDeaEncryptor(util.IntlDea).Decrypt(bytes, []byte(c.Profiles[0].config.Crypter), []byte(c.Profiles[0].config.Nonce))
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, profileParam[SecretKeyWithCli].Value, string(test))
}

func TestChangeDea_IntlToIntl(t *testing.T) {
	c, err := createConfigurationByDea(util.IntlDea)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	err = ModifyProfile(c, "intlToIntl", profileParam)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	var originC *configuration
	originC = c
	assert.Equal(t, util.IntlDea, c.LocalDea)
	assert.Equal(t, len(c.Crypter), len(c.Nonce))
	if !assert.Len(t, c.Profiles, 1) {
		return
	}
	bytes, err := base64Decode(c.Profiles[0].XAuthToken)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	test, err := util.GetDeaEncryptor(util.IntlDea).Decrypt(bytes, []byte(c.Profiles[0].config.Crypter), []byte(c.Profiles[0].config.Nonce))
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, profileParam[XAuthTokenWithCli].Value, string(test))
	err = c.changeDea(util.UnknownDea.String())
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_CONFIG_ENUM_UNSUPPORT_ERROR, LocalDea, util.BracketJoined(util.GetDeaList()))))
	err = c.changeDea(util.IntlDea.String())
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, len(c.Nonce), len(c.Crypter))
	assert.Equal(t, originC, c)
}

func TestRebuildByDea(t *testing.T) {
	c, err := createConfigurationByDea(util.IntlDea)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, len(c.Crypter), len(c.Nonce))
	err = c.rebuildByDea(util.GMDea)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, len(c.Nonce), len(c.Crypter)*2)
}
