// Copyright (c) Huawei Technologies Co., Ltd. 2022-2022. All rights reserved.
package model

import (
	"hwcloudcli/config"
	"hwcloudcli/meta"
	"hwcloudcli/util"
	"net/http"
)

func GetCredential(request *http.Request, currentProfile *config.Profile, authMode meta.AuthMode, debugRequestHost string) (err error) {
	switch authMode {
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
		accessKeyId, secretAccessKey, securityToken, obsAkSkErr := currentProfile.GetProfileEncryptAKSKSecToken()
		if obsAkSkErr != nil {
			return util.UseTagError(obsAkSkErr)
		}
		err = util.GetCredentialOBSAKSK(request, accessKeyId, secretAccessKey, securityToken, debugRequestHost)
		util.ClearByteMemory(accessKeyId, secretAccessKey, securityToken)
	case meta.DerivedAkSk:
		accessKeyId, secretAccessKey, securityToken, akSkErr := currentProfile.GetProfileEncryptAKSKSecToken()
		if akSkErr != nil {
			return util.UseTagError(akSkErr)
		}
		// 目前仅iotda服务使用此种认证模式
		err = util.SignDerivedAKSK(request, util.DerivedAKSKAuth{accessKeyId, secretAccessKey, securityToken, "iotdm", currentProfile.Region})
		util.ClearByteMemory(accessKeyId, secretAccessKey, securityToken)
	case meta.AkSk:
		fallthrough
	default:
		accessKeyId, secretAccessKey, securityToken, akSkErr := currentProfile.GetProfileEncryptAKSKSecToken()
		if akSkErr != nil {
			return util.UseTagError(akSkErr)
		}
		err = util.GetCredentialAKSK(request, accessKeyId, secretAccessKey, securityToken)
		util.ClearByteMemory(accessKeyId, secretAccessKey, securityToken)
	}
	return err
}
