// Package config
// Copyright (c) 2026 Huawei Technologies Co., Ltd.
package config

import (
	"bytes"

	"hwcloudcli/util"
)

// GetToken 获取明文 token
func (p *Profile) GetToken() ([]byte, error) {
	if len(p.XAuthToken) == 0 {
		return nil, nil
	}
	return []byte(p.XAuthToken), nil
}

// SetToken 设置 profile 的 token（明文存储）
func (p *Profile) SetToken(name string, xAuthTokenValue []byte) error {
	if len(xAuthTokenValue) == 0 {
		return nil
	}
	p.XAuthToken = string(xAuthTokenValue)
	return nil
}

// SetAkAndSk 设置profile的AK、SK（明文存储）
func (p *Profile) SetAkAndSk(akName, skName string, akValue, skValue []byte) error {
	if err := p.setAK(akName, akValue); err != nil {
		return err
	}
	return p.setSK(skName, skValue)
}

// 设置profile的AK（明文存储）
func (p *Profile) setAK(akName string, akValue []byte) error {
	if len(akValue) == 0 {
		return nil
	}
	p.AccessKeyId = string(akValue)
	return nil
}

// 设置profile的SK（明文存储）
func (p *Profile) setSK(skName string, skValue []byte) error {
	if len(skValue) == 0 {
		return nil
	}
	p.SecretAccessKey = string(skValue)
	return nil
}

// SetSecToken 设置profile的临时Token（明文存储）。
// 约定: 传入空值表示清除已有临时Token（区别于 SetToken/setAK/setSK 的空值忽略策略, 便于使失效票据失效）。
func (p *Profile) SetSecToken(stName string, stValue []byte) error {
	if len(stValue) == 0 {
		p.SecurityToken = ""
		return nil
	}
	p.SecurityToken = string(stValue)
	return nil
}

// GetAKSKSecToken 获取明文的AKSK相关参数
func (p *Profile) GetAKSKSecToken() (ak, sk, st []byte, err error) {
	ak = p.getAK()
	sk = p.getSK()
	st = p.getSecToken()
	return
}

// 获取明文AK
func (p *Profile) getAK() []byte {
	if len(p.AccessKeyId) == 0 {
		return nil
	}
	return []byte(p.AccessKeyId)
}

// 获取明文SK
func (p *Profile) getSK() []byte {
	if len(p.SecretAccessKey) == 0 {
		return nil
	}
	return []byte(p.SecretAccessKey)
}

// 获取明文临时Token
func (p *Profile) getSecToken() []byte {
	if len(p.SecurityToken) == 0 {
		return nil
	}
	return []byte(p.SecurityToken)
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
