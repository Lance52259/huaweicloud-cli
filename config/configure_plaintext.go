// Package config
// Copyright (c) Huawei Technologies Co., Ltd. 2024-2024. All rights reserved.
package config

import "hwcloudcli/util"

func (c *configuration) checkAuthEncrypt(configureFlag bool) error {
	if configureFlag || util.IsElemInSlice(c.AuthEncrypt, BoolValueList) {
		return nil
	}
	return util.UseTagError(util.GetMessageWithFourParam(util.MSG_CONFIG_PROPERTY_VALUE_UNSUPPORT_ERROR,
		"authEncrypt", util.BracketJoined(BoolValueList), util.CliShortName, AuthEncrypt))
}

func (c *configuration) changeAuthEncrypt(authEncryptValue string) error {
	if c.isV2Active() {
		util.CLIDebug("AuthEncrypt change is not supported in V2 encryption mode.")
		return util.UseTagError(util.GetMessageWithOneParam(util.MSG_PARAM_INVALID_ERROR, AuthEncrypt))
	}
	if c.AuthEncrypt == authEncryptValue {
		return nil
	}
	return c.rebuildByAuthEncrypt(authEncryptValue)
}

// 修改configure的加密方式,包含configure中的profiles中认证参数的加解密
func (c *configuration) rebuildByAuthEncrypt(authEncryptValue string) error {
	var err error
	if c.AuthEncrypt == util.FalseStr && authEncryptValue == util.TrueStr {
		c.setAuthEncrypt(authEncryptValue)
		for i := range c.Profiles {
			c.Profiles[i].SetConfiguration(c)
			if err = c.Profiles[i].reEncryptAuthParams(); err != nil {
				return util.CliTagError(err)
			}
		}
	} else if c.AuthEncrypt == util.TrueStr && authEncryptValue == util.FalseStr {
		for i := range c.Profiles {
			c.Profiles[i].SetConfiguration(c)
			if err = c.Profiles[i].decryptAuthParams(); err != nil {
				return err
			}
		}
		c.setAuthEncrypt(authEncryptValue)
	} else {
		c.setAuthEncrypt(authEncryptValue)
	}
	return nil
}
