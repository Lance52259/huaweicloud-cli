// Copyright (c) Huawei Technologies Co., Ltd. 2023-2023. All rights reserved.
package config

import (
	"hwcloudcli/meta"
	"hwcloudcli/util"
)

// 将用户传入的dea值转为util.Dea类型
func getInputLocalDea(paramMap meta.InputParams) (util.Dea, error) {
	localDeaKey, localDeaValue := GetReservedParamValue(paramMap, LocalDea)
	if localDeaKey == util.NullString {
		return util.IntlDea, nil
	}
	localDea, err := util.ParseDea(localDeaValue.Value)
	if err != nil {
		return localDea, util.UseTagError(util.GetMessageWithTwoParam(util.MSG_CONFIG_ENUM_UNSUPPORT_ERROR, LocalDea, util.BracketJoined(GetCliModeList())))
	}
	delete(paramMap, localDeaKey)
	return localDea, nil
}

func (c *configuration) changeDea(deaValue string) error {
	dea, err := util.ParseDea(deaValue)
	if err != nil {
		return util.UseTagError(util.GetMessageWithTwoParam(util.MSG_CONFIG_ENUM_UNSUPPORT_ERROR, LocalDea, util.BracketJoined(GetCliModeList())))
	}
	if dea == c.LocalDea {
		return nil
	}
	return c.rebuildByDea(dea)
}

// 修改configure的加密方式，包含configure中的profiles中认证参数和custom参数的加解密
func (c *configuration) rebuildByDea(localDea util.Dea) error {
	err := c.decryptProfiles()
	if err != nil {
		return err
	}
	err = c.changeKeyAndNonceByDea(localDea)
	if err != nil {
		return err
	}
	return c.reEncryptProfiles()
}

// 修改Configuration对象的Nonce和Crypter
func (c *configuration) changeKeyAndNonceByDea(localDea util.Dea) error {
	cryptStr, nonceStr, err := util.CreateKeyAndNonceByDea(localDea)
	if err != nil {
		util.CLIDebug("Failed to generate key and nonce when changing configuration local dea.")
		return util.CliTagError(err)
	}
	c.LocalDea = localDea
	c.Crypter = cryptStr
	c.Nonce = nonceStr
	return nil
}

// 对于无配置使用方式，命令执行过程中根据localDea值构建临时Configuration
func (p *Profile) SetKeyAndNonceByDea(localDea util.Dea) error {
	cryptStr, nonceStr, err := util.CreateKeyAndNonceByDea(localDea)
	if err != nil {
		util.CLIDebug("Failed to generate key and nonce when creating template configuration.")
		return util.CliTagError(err)
	}
	p.SetConfiguration(&configuration{LocalDea: localDea, Crypter: cryptStr, Nonce: nonceStr})
	return nil
}
