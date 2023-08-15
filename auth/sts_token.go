// Copyright (c) Huawei Technologies Co., Ltd. 2023-2023. All rights reserved.
package auth

import (
	"bytes"
	"hwcloudcli/meta"
	"hwcloudcli/model"
	"hwcloudcli/util"
	"net/http"
	"strconv"
)

type StsToken struct {
	AccessKeyId     string
	SecretAccessKey string
	SessionToken    string
	ExpiresAt       string
}

// 为获取sts token列表构造cliRequest
func prepareForStsToken(ai, au string) *meta.CLIRequest {
	return &meta.CLIRequest{
		Scheme:           model.TagHttps,
		Path:             "/v1/credentials",
		Method:           "GET",
		XApiExplorerAuth: false,
		HostList:         []string{identityCenterPortalUrl},
		Query:            "?target_account_id=" + ai + "&agency_urn=" + au,
	}
}

// 远程获取sts token列表
func sendRequestForStsToken(at, ai, au string) (StsToken, error) {
	stsToken := StsToken{}
	cliRequestForStsToken := prepareForStsToken(ai, au)
	var stsTokenUrl string
	var err error
	var request *http.Request
	for _, host := range cliRequestForStsToken.HostList {
		stsTokenUrl = model.ConstructUrl(cliRequestForStsToken.Scheme, host, cliRequestForStsToken.Path, cliRequestForStsToken.Query)
		if request, err = http.NewRequest(cliRequestForStsToken.Method, stsTokenUrl, bytes.NewBuffer([]byte(util.NullString))); err != nil {
			util.CLIDebug(util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, err.Error()))
			err = util.CliTagError(util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, err.Error()))
			continue
		}
		request.Header.Add(util.HeaderContentType, model.TagApplicationJson)
		request.Header.Add("access-token", at)
		util.CLIDebug("RequestUrl: " + stsTokenUrl)
		if stsToken, err = obtainStsToken(request); err != nil {
			util.CLIDebug(err.Error())
			err = util.OpenApiTagError(err)
			continue
		}
	}
	return stsToken, err
}

// 发送request请求并从Response中解析sts token列表信息
func obtainStsToken(request *http.Request) (StsToken, error) {
	rsp, err := model.SendRequest(request, 0, false)
	if err != nil {
		return StsToken{}, err
	}
	return obtainStsTokenFromRsp(rsp)
}

// 从Response中解析sts token列表
func obtainStsTokenFromRsp(rsp *http.Response) (StsToken, error) {
	stsToken := StsToken{}
	bodyMap, err := model.GetResponseBodyMap(rsp)
	if err != nil {
		return stsToken, util.OpenApiTagError(util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, err.Error()))
	}
	accountIdMsg, ok := bodyMap["agency_credentials"]
	if !ok {
		return stsToken, util.OpenApiTagError(util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR,
			"response body has no agency credential message."))
	}
	accountIdMap, ok := accountIdMsg.(map[string]interface{})
	if !ok {
		return stsToken, util.OpenApiTagError(util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR,
			"agency credential message not map type."))
	}
	if aki, ok := accountIdMap["access_key_id"].(string); ok && aki != util.NullString {
		stsToken.AccessKeyId = aki
	}
	if sa, ok := accountIdMap["secret_access_key"].(string); ok && sa != util.NullString {
		stsToken.SecretAccessKey = sa
	}
	if st, ok := accountIdMap["session_token"].(string); ok && st != util.NullString {
		stsToken.SessionToken = st
	}
	if et, ok := accountIdMap["expiration"].(float64); ok && et != 0 {
		stsToken.ExpiresAt = strconv.FormatInt(int64(et), 10)
	}
	if stsToken.AccessKeyId == util.NullString || stsToken.SecretAccessKey == util.NullString ||
		stsToken.SessionToken == util.NullString || stsToken.ExpiresAt == util.NullString {
		return stsToken, util.OpenApiTagError(util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR,
			"get agency credential message is empty."))
	}
	return stsToken, nil
}
