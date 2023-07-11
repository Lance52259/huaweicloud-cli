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
		return localDea, util.UseTagError(util.GetMessageWithTwoParam(util.MSG_CONFIG_ENUM_UNSUPPORT_ERROR, LocalDea, util.Bracket(GetCliModeList())))
	}
	delete(paramMap, localDeaKey)
	return localDea, nil
}

func changeDea(c *configuration, deaValue string) error {
	dea, err := util.ParseDea(deaValue)
	if err != nil {
		return util.UseTagError(util.GetMessageWithTwoParam(util.MSG_CONFIG_ENUM_UNSUPPORT_ERROR, LocalDea, util.Bracket(GetCliModeList())))
	}
	if dea == c.LocalDea {
		return nil
	}
	return changeConfigureDea(c, dea)
}

// 修改configure的加密方式，包含configure中的profiles中敏感信息的加解密
func changeConfigureDea(c *configuration, dea util.Dea) error {
	originProfiles, err := decryptProfiles(c)
	if err != nil {
		return util.UseTagError(err)
	}
	err = changeKeyAndNonce(c, dea)
	if err != nil {
		return err
	}
	err = reEncryptProfiles(c, originProfiles)
	if err != nil {
		return util.CliTagError(err)
	}
	return nil
}

// 修改Configuration对象的Nonce和Crypter
func changeKeyAndNonce(c *configuration, localDea util.Dea) error {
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
func SetConfigKeyAndNonce(tempProfile *Profile, localDea util.Dea) error {
	cryptStr, nonceStr, err := util.CreateKeyAndNonceByDea(localDea)
	if err != nil {
		util.CLIDebug("Failed to generate key and nonce when creating template configuration.")
		return util.CliTagError(err)
	}
	tempProfile.SetConfiguration(&configuration{LocalDea: localDea, Crypter: cryptStr, Nonce: nonceStr})
	return nil
}
