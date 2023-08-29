// Copyright (c) Huawei Technologies Co., Ltd. 2023-2023. All rights reserved.
package config

import (
	"hwcloudcli/util"
)

// 获取解密后token
func (p Profile) GetEncryptToken() ([]byte, error) {
	if p.XAuthToken == util.NullString {
		return nil, nil
	}
	return p.decryptData(p.XAuthToken)
}

// 设置profile的token
func (p *Profile) SetEncryptToken(name string, xAuthTokenValue []byte) error {
	if len(xAuthTokenValue) != 0 {
		cryptData, err := util.GetDeaEncryptor(p.config.LocalDea).Encrypt(xAuthTokenValue, []byte(p.config.Crypter), []byte(p.config.Nonce))
		if err != nil {
			util.DebugAndLog("Failed to encrypt token. Cause: " + err.Error())
			return util.CliTagError(util.GetMessageWithOneParam(util.MSG_SET_CONFIGURE_CONTENT_PARAM_ERROR, name))
		}
		p.XAuthToken = base64Encode(cryptData)
	}
	return nil
}

// 设置profile的AK、SK、校验并加密AK和SK
func (p *Profile) SetEncryptAkAndSk(akName, skName string, akValue, skValue []byte) error {
	if len(akValue) != 0 {
		cryptAk, err := util.GetDeaEncryptor(p.config.LocalDea).Encrypt(akValue, []byte(p.config.Crypter), []byte(p.config.Nonce))
		if err != nil {
			util.DebugAndLog("Failed to encrypt AK. Cause: " + err.Error())
			return util.CliTagError(util.GetMessageWithOneParam(util.MSG_SET_CONFIGURE_CONTENT_PARAM_ERROR, akName))
		}
		p.AccessKeyId = base64Encode(cryptAk)
	}
	if len(skValue) != 0 {
		cryptSk, err := util.GetDeaEncryptor(p.config.LocalDea).Encrypt(skValue, []byte(p.config.Crypter), []byte(p.config.Nonce))
		if err != nil {
			util.DebugAndLog("Failed to encrypt SK. Cause: " + err.Error())
			return util.CliTagError(util.GetMessageWithOneParam(util.MSG_SET_CONFIGURE_CONTENT_PARAM_ERROR, skName))
		}
		p.SecretAccessKey = base64Encode(cryptSk)
	}
	return nil
}

// 获取解密后的AKSK相关参数
func (p Profile) GetEncryptAKSKSecToken() (ak, sk, st []byte, err error) {
	ak, err = p.GetEncryptAccessKeyId()
	if err != nil {
		err = util.UseTagError(util.GetMessageWithTwoParam(util.MSG_INVALID_PROFILE_VALUE_ERROR, AccessKeyWithCli, err.Error()))
		return
	}
	sk, err = p.GetEncryptSecretAccessKey()
	if err != nil {
		err = util.UseTagError(util.GetMessageWithTwoParam(util.MSG_INVALID_PROFILE_VALUE_ERROR, SecretKeyWithCli, err.Error()))
		return
	}
	st, err = p.GetEncryptSecurityToken()
	if err != nil {
		err = util.UseTagError(util.GetMessageWithTwoParam(util.MSG_INVALID_PROFILE_VALUE_ERROR, SecurityTokenWithCli, err.Error()))
	}
	return
}

// 获取解密后的AK
func (p Profile) GetEncryptAccessKeyId() ([]byte, error) {
	if p.AccessKeyId == util.NullString {
		return nil, nil
	}
	return p.decryptData(p.AccessKeyId)
}

// 获取解密后的SK
func (p *Profile) GetEncryptSecretAccessKey() ([]byte, error) {
	if p.SecretAccessKey == util.NullString {
		return nil, nil
	}
	return p.decryptData(p.SecretAccessKey)
}

// 设置profile的临时Token
func (p *Profile) SetEncryptSecurityToken(stName string, stValue []byte) error {
	if len(stValue) == 0 {
		p.SecurityToken = util.NullString
	} else {
		cryptData, err := util.GetDeaEncryptor(p.config.LocalDea).Encrypt(stValue, []byte(p.config.Crypter), []byte(p.config.Nonce))
		if err != nil {
			util.CliLogInfoAndDebug("Failed to encrypt security token. Cause: " + err.Error())
			return util.CliTagError(util.GetMessageWithOneParam(util.MSG_SET_CONFIGURE_CONTENT_PARAM_ERROR, stName))
		}
		p.SecurityToken = base64Encode(cryptData)
	}
	return nil
}

// 获取解密后的临时Token
func (p Profile) GetEncryptSecurityToken() ([]byte, error) {
	if p.SecurityToken == util.NullString {
		return nil, nil
	}
	return p.decryptData(p.SecurityToken)
}

// 解密数据
func (p Profile) decryptData(data string) ([]byte, error) {
	bytes, err := base64Decode(data)
	if err != nil {
		return nil, err
	}
	return util.GetDeaEncryptor(p.config.LocalDea).Decrypt(bytes, []byte(p.config.Crypter), []byte(p.config.Nonce))
}
