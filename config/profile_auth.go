// Package config
// Copyright (c) Huawei Technologies Co., Ltd. 2023-2024. All rights reserved.
package config

import (
	"bytes"

	"hwcloudcli/crypto/v2"
	"hwcloudcli/util"
)

// encryptData 统一加密入口，使用 V2 路径
func (p *Profile) encryptData(plaintext []byte) (string, error) {
	return p.encryptV2(plaintext)
}

// decryptData 统一解密入口，使用 V2 路径
func (p *Profile) decryptData(data string) ([]byte, error) {
	return p.decryptV2(data)
}

func (p *Profile) encryptV2(plaintext []byte) (string, error) {
	keyCopy := make([]byte, len(p.config.v2CryptKey))
	copy(keyCopy, p.config.v2CryptKey)
	defer util.ClearByteMemory(keyCopy)
	encryptor, err := v2.NewV2Encryptor(keyCopy, p.config.v2Algorithm)
	if err != nil {
		return "", err
	}
	defer encryptor.Destroy()
	ciphertext, err := encryptor.Encrypt(plaintext)
	if err != nil {
		return "", err
	}
	return base64Encode(ciphertext), nil
}

func (p *Profile) decryptV2(data string) ([]byte, error) {
	dataBytes, err := base64Decode(data)
	if err != nil {
		return nil, err
	}
	keyCopy := make([]byte, len(p.config.v2CryptKey))
	copy(keyCopy, p.config.v2CryptKey)
	defer util.ClearByteMemory(keyCopy)
	decryptor, err := v2.NewV2Decryptor(keyCopy, p.config.v2Algorithm)
	if err != nil {
		return nil, util.UseTagError(util.GetMessageWithOneParam(util.MSG_V2_DECRYPT_FAILED, err.Error()))
	}
	defer decryptor.Destroy()
	plaintext, err := decryptor.Decrypt(dataBytes)
	if err != nil {
		return nil, util.UseTagError(util.GetMessageWithOneParam(util.MSG_V2_DECRYPT_FAILED, err.Error()))
	}
	return plaintext, nil
}

// GetToken 获取解密后token
func (p *Profile) GetToken() ([]byte, error) {
	if len(p.XAuthToken) == 0 {
		return nil, nil
	}
	if p.config.AuthEncrypt == util.FalseStr {
		return copyBytes(p.XAuthToken), nil
	}
	return p.decryptData(string(p.XAuthToken))
}

// SetToken 设置profile的token
func (p *Profile) SetToken(name string, xAuthTokenValue []byte) error {
	if len(xAuthTokenValue) == 0 {
		return nil
	}
	if p.config.AuthEncrypt == util.FalseStr {
		p.XAuthToken = SecureBytes(copyBytes(xAuthTokenValue))
		return nil
	}
	cryptData, err := p.encryptData(xAuthTokenValue)
	if err != nil {
		util.DebugAndLog("Failed to encrypt token. Cause: " + err.Error())
		return util.CliTagError(util.GetMessageWithOneParam(util.MSG_SET_CONFIGURE_CONTENT_PARAM_ERROR, name))
	}
	p.XAuthToken = SecureBytes(cryptData)
	return nil
}

// SetAkAndSk 设置profile的AK、SK
func (p *Profile) SetAkAndSk(akName, skName string, akValue, skValue []byte) error {
	if err := p.setAK(akName, akValue); err != nil {
		return err
	}
	return p.setSK(skName, skValue)
}

// 设置profile的AK
func (p *Profile) setAK(akName string, akValue []byte) error {
	if len(akValue) == 0 {
		return nil
	}
	if p.config.AuthEncrypt == util.FalseStr {
		p.AccessKeyId = SecureBytes(copyBytes(akValue))
		return nil
	}
	cryptAk, err := p.encryptData(akValue)
	if err != nil {
		util.DebugAndLog("Failed to encrypt AK. Cause: " + err.Error())
		return util.CliTagError(util.GetMessageWithOneParam(util.MSG_SET_CONFIGURE_CONTENT_PARAM_ERROR, akName))
	}
	p.AccessKeyId = SecureBytes(cryptAk)
	return nil
}

// 设置profile的SK
func (p *Profile) setSK(skName string, skValue []byte) error {
	if len(skValue) == 0 {
		return nil
	}
	if p.config.AuthEncrypt == util.FalseStr {
		p.SecretAccessKey = SecureBytes(copyBytes(skValue))
		return nil
	}
	cryptSk, err := p.encryptData(skValue)
	if err != nil {
		util.DebugAndLog("Failed to encrypt SK. Cause: " + err.Error())
		return util.CliTagError(util.GetMessageWithOneParam(util.MSG_SET_CONFIGURE_CONTENT_PARAM_ERROR, skName))
	}
	p.SecretAccessKey = SecureBytes(cryptSk)
	return nil
}

// SetSecToken 设置profile的临时Token
func (p *Profile) SetSecToken(stName string, stValue []byte) error {
	if len(stValue) == 0 {
		p.SecurityToken = nil
		return nil
	}
	if p.config.AuthEncrypt == util.FalseStr {
		p.SecurityToken = SecureBytes(copyBytes(stValue))
		return nil
	}
	cryptData, err := p.encryptData(stValue)
	if err != nil {
		util.CliLogInfoAndDebug("Failed to encrypt security token. Cause: " + err.Error())
		return util.CliTagError(util.GetMessageWithOneParam(util.MSG_SET_CONFIGURE_CONTENT_PARAM_ERROR, stName))
	}
	p.SecurityToken = SecureBytes(cryptData)
	return nil
}

// GetAKSKSecToken 获取解密后的AKSK相关参数
func (p *Profile) GetAKSKSecToken() (ak, sk, st []byte, err error) {
	ak, err = p.getAK()
	if err != nil {
		err = util.UseTagError(util.GetMessageWithTwoParam(util.MSG_INVALID_PROFILE_VALUE_ERROR, AccessKeyParam, err.Error()))
		return
	}
	sk, err = p.getSK()
	if err != nil {
		err = util.UseTagError(util.GetMessageWithTwoParam(util.MSG_INVALID_PROFILE_VALUE_ERROR, SecretKeyParam, err.Error()))
		return
	}
	st, err = p.getSecToken()
	if err != nil {
		err = util.UseTagError(util.GetMessageWithTwoParam(util.MSG_INVALID_PROFILE_VALUE_ERROR, SecurityTokenParam, err.Error()))
	}
	return
}

// 获取解密后的AK
func (p *Profile) getAK() ([]byte, error) {
	if len(p.AccessKeyId) == 0 {
		return nil, nil
	}
	if p.config.AuthEncrypt == util.FalseStr {
		return copyBytes(p.AccessKeyId), nil
	}
	return p.decryptData(string(p.AccessKeyId))
}

// 获取解密后的SK
func (p *Profile) getSK() ([]byte, error) {
	if len(p.SecretAccessKey) == 0 {
		return nil, nil
	}
	if p.config.AuthEncrypt == util.FalseStr {
		return copyBytes(p.SecretAccessKey), nil
	}
	return p.decryptData(string(p.SecretAccessKey))
}

// 获取解密后的临时Token
func (p *Profile) getSecToken() ([]byte, error) {
	if len(p.SecurityToken) == 0 {
		return nil, nil
	}
	if p.config.AuthEncrypt == util.FalseStr {
		return copyBytes(p.SecurityToken), nil
	}
	return p.decryptData(string(p.SecurityToken))
}

// 如果要修改AK/SK,需要校验之前的AK/SK参数
func (p *Profile) checkOldAkSk(akValue, skValue []byte) error {
	if len(p.AccessKeyId) == 0 {
		return nil
	}
	ak, sk, _, err := p.GetAKSKSecToken()
	if err != nil {
		return err
	}
	if bytes.Equal(ak, akValue) && bytes.Equal(sk, skValue) {
		return nil
	}

	anonymizeAK := util.AnonymizePartial(ak)
	util.ClearByteMemory(ak, sk)
	util.Warnln(util.GetMessageWithOneParam(util.MSG_AKSK_OVERWRITE_TIPS, anonymizeAK))
	return nil
}
