// Package resource
// Copyright (c) Huawei Technologies Co., Ltd. 2023-2024. All rights reserved.
package resource

import (
	"bytes"
	"fmt"
	"hwcloudcli/common"
	"hwcloudcli/model"
	"hwcloudcli/system"
	"hwcloudcli/util"
	"net/http"
	"strings"
	"time"
)

func IsOffline(cmd *model.Command) bool {
	return cmd.Conf != nil && cmd.Conf.Configuration != nil && cmd.Conf.Configuration.Offline == util.TrueStr
}

func sendRequestAndParseForMetaData(requestUrl string) ([]byte, error) {
	request, err := http.NewRequest(util.GetMethod, requestUrl, bytes.NewBuffer([]byte(util.NullString)))
	if err != nil {
		return nil, util.CliTagError(err.Error())
	}
	request.Header.Add(util.HeaderXLanguage, util.RequestHeaderLang)
	response, err := model.SendRequest(request, 0, false)
	if err != nil {
		return nil, err
	}
	if response.StatusCode == flowControlErrorStatusCode {
		// APIExplorer服务设置了流控，触发流控时，等待5s后再次尝试调用
		util.CLIDebug(fmt.Sprintf("API response status code is %v. Please wait a few seconds…", response.StatusCode))
		time.Sleep(5 * time.Second)
		if response, err = model.SendRequest(request, 0, false); err != nil {
			return nil, err
		}
	}
	return util.GetResponseBody(response, false)
}

// SetDependencyRequestUrl 赋值APIExplorer服务以及OBS相关请求地址
func SetDependencyRequestUrl() error {
	if !isAllowReqUrl(ApiExplorerDomain) {
		return util.CliTagError(util.GetMessageWithOneParam(util.MSG_INVALID_REQUEST_HOST_ERROR, ApiExplorerDomain))
	}
	servicesUrl = ApiExplorerDomain + "/v4/products?online_cli=true"
	versionListUrl = ApiExplorerDomain + "/v2/versions"
	apiListUrl = ApiExplorerDomain + "/v3/apis"
	if util.IsElemInSlice(util.Station, util.SupportV2GroupsStation) {
		endPointsUrl = ApiExplorerDomain + "/v2/groups"
	} else {
		endPointsUrl = ApiExplorerDomain + "/v1/groups"
	}

	apiUrl = ApiExplorerDomain + "/v4/apis/detail"
	ErrCenterSolUrl = ApiExplorerDomain + "/v2/errors"
	ApiDiagnosisSolUrl = NemoDomain + "/v1/raw-solutions"
	ReportUrl = NemoDomain + "/v1/api-debug-histories"
	// beta环境的OBS地址特殊，暂不校验
	if !util.IsBetaEnvironment() && !isAllowReqUrl(system.DepositoryUrl) {
		return util.CliTagError(util.GetMessageWithOneParam(util.MSG_INVALID_REQUEST_HOST_ERROR, system.DepositoryUrl))
	}
	system.CliToolUrl = system.DepositoryUrl + "/cli/"
	system.OriginRepoUrl = system.DepositoryUrl + "/openapi-metadata/"
	return nil
}

func isAllowReqUrl(reqUrl string) bool {
	// 伙伴云暂不校验
	if !util.IsElemInSlice(util.Station, util.NeedCheckUrlStation) {
		return true
	}
	// 校验请求协议与地址
	return strings.HasPrefix(reqUrl, model.HttpsScheme) &&
		(strings.HasSuffix(reqUrl, "huaweicloud.com") || strings.HasSuffix(reqUrl, "huawei.com"))
}

type ParamSlice []common.InnerParam

// Len 返回长度值
func (p ParamSlice) Len() int {
	return len(p)
}

// Swap 重写交换方法
func (p ParamSlice) Swap(i, j int) {
	p[i], p[j] = p[j], p[i]
}

// Less 重写排序方法
func (p ParamSlice) Less(i, j int) bool {
	if p[i].Required && p[j].Required {
		return p[i].GetParamName() < p[j].GetParamName()
	}

	if p[i].Required {
		return true
	}

	if p[j].Required {
		return false
	}

	return p[i].GetParamName() < p[j].GetParamName()
}
