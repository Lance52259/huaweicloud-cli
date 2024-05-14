// Copyright (c) Huawei Technologies Co., Ltd. 2024-2024. All rights reserved.
package config

import (
	"fmt"
	"github.com/stretchr/testify/assert"
	"hwcloudcli/util"
	"testing"
)

func TestCheckAuthEncrypt_Configure_Flag_True(t *testing.T) {
	c, err := createConfigurationByDea(util.IntlDea)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	c.AuthEncrypt = "test"
	err = c.checkAuthEncrypt(true)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, "test", c.AuthEncrypt)
}

func TestCheckAuthEncrypt_Configure_Flag_False(t *testing.T) {
	c, err := createConfigurationByDea(util.IntlDea)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	c.AuthEncrypt = "test"
	err = c.checkAuthEncrypt(false)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithFourParam(util.MSG_CONFIG_PROPERTY_VALUE_UNSUPPORT_ERROR,
		"authEncrypt", util.BracketJoined(BoolValueList), util.CliShortName, AuthEncrypt)))
}

func TestCheckAuthEncrypt_Success(t *testing.T) {
	c, err := createConfigurationByDea(util.IntlDea)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	err = c.checkAuthEncrypt(false)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, util.TrueStr, c.AuthEncrypt)
}

func TestChangeAuthEncrypt_Value_Same(t *testing.T) {
	c, err := createConfigurationByDea(util.IntlDea)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	err = c.changeAuthEncrypt(util.TrueStr)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, util.TrueStr, c.AuthEncrypt)
}

func TestChangeAuthEncrypt_Value_Different(t *testing.T) {
	c, err := createConfigurationByDea(util.IntlDea)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	err = c.changeAuthEncrypt("test")
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, "test", c.AuthEncrypt)
}

func TestRebuildByAuthEncrypt_True_To_False(t *testing.T) {
	c, err := createConfigurationByDea(util.IntlDea)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	err = ModifyProfile(c, "encrypt", profileParam)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	err = c.rebuildByAuthEncrypt(util.FalseStr)
	assert.Nil(t, err)
	if err == nil {
		assert.Len(t, c.Profiles, 1)
		if len(c.Profiles) == 1 {
			assert.Equal(t, "TestAK", c.Profiles[0].AccessKeyId)
			assert.Equal(t, "TestToken", c.Profiles[0].XAuthToken)
			assert.Equal(t, "TestSK", c.Profiles[0].SecretAccessKey)
		}
		assert.Equal(t, util.FalseStr, c.AuthEncrypt)
	}
}

func TestRebuildByAuthEncrypt_False_To_True(t *testing.T) {
	c, err := createConfigurationByDea(util.IntlDea)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	c.AuthEncrypt = util.FalseStr
	err = ModifyProfile(c, "test", profileParam)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Len(t, c.Profiles, 1)
	if len(c.Profiles) == 1 {
		assert.Equal(t, "TestAK", c.Profiles[0].AccessKeyId)
		assert.Equal(t, "TestSK", c.Profiles[0].SecretAccessKey)
		assert.Equal(t, "TestToken", c.Profiles[0].XAuthToken)
	}
	err = c.rebuildByAuthEncrypt(util.TrueStr)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Len(t, c.Profiles, 1)
	if len(c.Profiles) == 1 {
		ak, sk, _, err := c.Profiles[0].GetAKSKSecToken()
		assert.Nil(t, err)
		if err != nil {
			return
		}
		assert.Equal(t, "TestAK", string(ak))
		assert.Equal(t, "TestSK", string(sk))
		tk, err := c.Profiles[0].GetToken()
		assert.Nil(t, err)
		if err != nil {
			return
		}
		assert.Equal(t, "TestToken", string(tk))
	}
	assert.Equal(t, util.TrueStr, c.AuthEncrypt)
}
