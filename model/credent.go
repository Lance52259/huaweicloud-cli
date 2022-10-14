// Copyright (c) Huawei Technologies Co., Ltd. 2022-2022. All rights reserved.
package model

import (
	"fmt"
	sign "gitlab.huawei.com/go/apigw/v2/core"
	"hwcloudcli/config"
	"hwcloudcli/meta"
	"hwcloudcli/util"
	"net/http"
)

func GetCred(request *http.Request, currentProfile *config.Profile, certMode meta.AuthMode, debugReqHost string) (err error) {
	switch certMode {
	case meta.XAuthToken:
		token, err := currentProfile.GetEncryptToken()
		if err != nil {
			return util.UseTagError(util.GetMessageWithTwoParam(util.MSG_INVALID_PROFILE_VALUE_ERROR, config.XAuthTokenWithCli, err.Error()))
		}
		if token == nil {
			return util.UseTagError(util.GetMessageWithTwoParam(util.MSG_PROFILE_AUTH_MODE_PARAM_EMPTY_ERROR, string(meta.XAuthToken), config.XAuthTokenWithCli))
		}
		request.Header.Add(config.XAuthToken, string(token))
		util.ClearByteMemory(token)
	case meta.ObsAkSk:
		ak, sk, st, obsAkSkErr := currentProfile.GetProfileEncryptAKSKSecToken()
		if obsAkSkErr != nil {
			return util.UseTagError(obsAkSkErr)
		}
		err = util.GetCredOBSAkSk(request, ak, sk, st, debugReqHost)
		util.ClearByteMemory(ak, sk, st)
	case meta.DerivedAkSk:
		ak, sk, st, akSkErr := currentProfile.GetProfileEncryptAKSKSecToken()
		if akSkErr != nil {
			return util.UseTagError(akSkErr)
		}
		// 目前仅iotda服务使用此种Auth模式
		err = signDerivedAKSK(request, derivedAKSKAuth{ak: ak, sk: sk, st: st, derivedAuthServiceName: "iotdm", regionId: currentProfile.Region})
		util.ClearByteMemory(ak, sk, st)
	case meta.AkSk:
		fallthrough
	default:
		ak, sk, st, akSkErr := currentProfile.GetProfileEncryptAKSKSecToken()
		if akSkErr != nil {
			return util.UseTagError(akSkErr)
		}
		err = credAKSK(request, ak, sk, st)
		util.ClearByteMemory(ak, sk, st)
	}
	return err
}

// 生成AKSK模式下凭证
func credAKSK(req *http.Request, ak, sk, st []byte) error {
	if len(ak) == 0 || len(sk) == 0 {
		return util.UseTagError(util.GetMessageWithTwoParam(util.MSG_PROFILE_AUTH_MODE_PARAM_EMPTY_ERROR, string(meta.AkSk), config.AccessKeyWithCli+util.Comma+config.SecretKeyWithCli))
	}
	if len(st) > 0 {
		// 添加临时token：临时token必须和临时AKSK同时使用
		req.Header.Add(util.SecurityTokenHeader, string(st))
	}
	xDateHeader := req.Header.Get(sign.HeaderXDate)
	certHeader := req.Header.Get(sign.HeaderAuthorization)
	if xDateHeader == util.NullString && certHeader == util.NullString {
		signer := sign.Signer{Key: string(ak), Secret: string(sk)}
		err := signer.Sign(req)
		if err != nil {
			return util.CliTagError(fmt.Errorf(util.GetMessage(util.MSG_INVALID_AKSK_ERROR)))
		}
		return nil
	}
	if xDateHeader != util.NullString {
		req.Header.Set(sign.HeaderXDate, xDateHeader)
	}
	if certHeader != util.NullString {
		req.Header.Set(sign.HeaderAuthorization, certHeader)
	}
	return nil
}
