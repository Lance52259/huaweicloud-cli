// Package model
// Copyright (c) 2026 Huawei Technologies Co., Ltd.
package model

import (
	"hwcloudcli/common"
	"hwcloudcli/config"
	"hwcloudcli/util"
	"net/http"
)

func GetCred(req *http.Request, currentProfile *config.Profile, certMode common.AuthMode) error {
	// 旧版本(V1)加密配置中的AK/SK等认证信息为密文, 无法用于当前版本签名, 需先重新初始化
	if currentProfile != nil && currentProfile.IsLegacyEncryptedConfig() &&
		certMode != common.EcsAgency {
		return util.UseTagError(util.GetMessageWithTwoParam(util.MSG_CONFIG_LEGACY_ENCRYPTED_CALL_ERROR, util.CliShortName, util.CliShortName))
	}
	switch certMode {
	case common.XAuthToken:
		token, err := currentProfile.GetToken()
		if err != nil {
			return util.UseTagError(util.GetMessageWithTwoParam(util.MSG_INVALID_PROFILE_VALUE_ERROR, config.XAuthTokenParam, err.Error()))
		}
		if len(token) == 0 {
			return util.UseTagError(util.GetMessageWithTwoParam(util.MSG_PROFILE_AUTH_MODE_PARAM_EMPTY_ERROR, string(common.XAuthToken), config.XAuthTokenParam))
		}
		req.Header.Add(config.XAuthTokenOldParam, string(token))
		util.ClearByteMemory(token)
		return nil
	case common.DerivedAkSk:
		ak, sk, st, err := currentProfile.GetAKSKSecToken()
		if err != nil {
			return err
		}
		// 目前仅iotda服务使用此种Auth模式
		err = signDerivedAKSK(req, derivedAKSKAuth{ak: ak, sk: sk, st: st, derivedAuthServiceName: "iotdm", regionId: currentProfile.Region})
		util.ClearByteMemory(ak, sk, st)
		return err
	case common.Sso:
		ak, sk, st, err := currentProfile.GetStsToken()
		if err != nil {
			return err
		}
		if currentProfile.AuthType == DerivedSignAuthType {
			err = signDerivedAKSK(req, derivedAKSKAuth{ak: ak, sk: sk, st: st, derivedAuthServiceName: "iotdm", regionId: currentProfile.Region})
		} else {
			if err = credAKSK(req, ak, sk, st); err != nil {
				util.ClearByteMemory(ak, sk, st)
				return err
			}
		}
		util.ClearByteMemory(ak, sk, st)
		return err
	case common.AkSk:
		fallthrough
	default:
		ak, sk, st, err := currentProfile.GetAKSKSecToken()
		if err != nil {
			return err
		}
		err = credAKSK(req, ak, sk, st)
		util.ClearByteMemory(ak, sk, st)
		return err
	}
}

// 生成AKSK模式下凭证
func credAKSK(req *http.Request, ak, sk, st []byte) error {
	if len(ak) == 0 || len(sk) == 0 {
		return util.UseTagError(util.GetMessageWithTwoParam(util.MSG_PROFILE_AUTH_MODE_PARAM_EMPTY_ERROR, string(common.AkSk), config.AccessKeyParam+util.Comma+config.SecretKeyParam))
	}
	if len(st) > 0 {
		// 添加临时token：临时token必须和临时AKSK同时使用
		req.Header.Add(util.HeaderSecurityToken, string(st))
	}
	xDateHeader := req.Header.Get(HeaderXDate)
	certHeader := req.Header.Get(HeaderAuthorization)
	if xDateHeader == util.NullString && certHeader == util.NullString {
		signer := Signer{accessKey: ak, secretKey: sk}
		if signer.Sign(req) != nil {
			return util.CliTagError(util.GetMessage(util.MSG_INVALID_AKSK_ERROR))
		}
		return nil
	}
	if xDateHeader != util.NullString {
		req.Header.Set(HeaderXDate, xDateHeader)
	}
	if certHeader != util.NullString {
		req.Header.Set(HeaderAuthorization, certHeader)
	}
	return nil
}
