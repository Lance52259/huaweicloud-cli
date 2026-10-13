// Package cli
// Copyright (c) Huawei Technologies Co., Ltd. 2023-2026. All rights reserved.
package cli

import (
	"strings"

	"hwcloudcli/model"
	"hwcloudcli/resource"
	"hwcloudcli/util"
)

type errorSolutions struct {
	source            string
	solutionName      string
	productShortName  string
	totalSolutionLen  int
	filteredSolutions []interface{}
}

// 把参数中的中文unicode编码转为中文显示,对结果进行JMESPath过滤,同时根据返回的errorCode构造提示信息
func processFailedRespBodyAndErrInfo(cliCtx *model.Context, originBody string) {
	result, err := util.GetOutputStr(cliCtx.Command.Output, originBody)
	if err != nil {
		// 在提示时，为避免提示内容看上去像错误信息，故只打印err的值，即err.Error()，不打印错误的分类标签
		util.Warnln(err.Error())
	}
	util.CliLogErrorAndPrintln(cliCtx.Write, result)
	if !util.IsWarn() {
		return
	}
	errCode, _ := util.GetErrInfo(originBody)
	tipSolutionForServiceErrorCode(errCode, cliCtx.Command.Service)
}

// 查找并提示云服务错误码对应的解决方案
func tipSolutionForServiceErrorCode(errCode, serviceName string) {
	// 获取error solution相关信息时，不展示期间的debug信息
	util.DebugMode = false
	if errCode == util.NullString {
		return
	}
	es, err := findSolutionForServiceErrorCode(errCode, serviceName)
	if err != nil || len(es.filteredSolutions) == 0 {
		// 内置元数据中无该服务错误码数据或未匹配到对应解决方案时，降级提示错误码及帮助中心链接
		util.Warnln(util.GetMessageWithTwoParam(util.MSG_ERROR_SOLUTION_NOT_FOUND_TIPS, errCode, util.SupportBaseUrl))
		return
	}
	tableLines, err := util.GetTableLines(getOutputInfoForErrorSolution(es.productShortName), es.filteredSolutions)
	if err == nil {
		util.Warnln(util.GetMessage(util.MSG_REQUEST_DIAGNOSIS_TIPS))
		util.WarnWithOutLineWrap(tableLines)
	}
}

// 获取错误码对应的解决方案列表
func findSolutionForServiceErrorCode(errCode, serviceName string) (*errorSolutions, error) {
	es := &errorSolutions{source: "Errors Metadata", solutionName: "error_list", productShortName: "product_short_name", totalSolutionLen: 0, filteredSolutions: make([]interface{}, 0)}
	// 数据由内置元数据源（resource/innermeta）提供
	errSolutions, err := resource.GetMetaReader().GetServiceErrors(serviceName)
	if err != nil {
		return es, err
	}
	parseErrorSolutions(es, errSolutions, errCode, serviceName)
	return es, nil
}

// 从元数据中解析解决方案列表: 只取与错误码一致的解决方案,并转换为Error Center返回的字段结构
func parseErrorSolutions(es *errorSolutions, errSolutions []interface{}, errCode, serviceName string) {
	es.totalSolutionLen = len(errSolutions)
	for _, solution := range errSolutions {
		solutionMap, ok := solution.(map[string]interface{})
		if !ok {
			continue
		}
		codeValue, ok := solutionMap["error_code"]
		if !ok {
			continue
		}
		codeStr, ok := codeValue.(string)
		if !ok || !strings.EqualFold(codeStr, errCode) {
			continue
		}
		es.filteredSolutions = append(es.filteredSolutions, convertErrorSolution(solutionMap, serviceName))
	}
}

// 将元数据中的错误码记录转换为与Error Center一致的字段结构(补全product_short_name,按当前语言选取error_description/error_solution)
func convertErrorSolution(solutionMap map[string]interface{}, serviceName string) map[string]interface{} {
	converted := make(map[string]interface{}, len(solutionMap)+3)
	for k, v := range solutionMap {
		converted[k] = v
	}
	converted["product_short_name"] = serviceName
	converted["error_description"] = getLocalizedErrorField(solutionMap, "error_description")
	converted["error_solution"] = getLocalizedErrorField(solutionMap, "solution")
	return converted
}

// 按当前语言从元数据记录中选取zh/en对应的字段值,缺失时回退到另一语言
func getLocalizedErrorField(solutionMap map[string]interface{}, fieldPrefix string) interface{} {
	langSuffix := "zh"
	if util.RequestHeaderLang == util.RequestHeaderEn {
		langSuffix = "en"
	}
	if value, ok := solutionMap[fieldPrefix+"_"+langSuffix]; ok {
		return value
	}
	otherSuffix := "en"
	if langSuffix == "en" {
		otherSuffix = "zh"
	}
	if value, ok := solutionMap[fieldPrefix+"_"+otherSuffix]; ok {
		return value
	}
	return util.NullString
}

// 创建用于表格化输出error solution的结构体
func getOutputInfoForErrorSolution(psn string) *util.OutputInfo {
	productName := util.GetMessage(util.MSG_ERROR_CENTER_TABLE_PRODUCT_NAME_TIPS)
	code := util.GetMessage(util.MSG_ERROR_CENTER_TABLE_ERROR_CODE_TIPS)
	msg := util.GetMessage(util.MSG_ERROR_CENTER_TABLE_ERROR_MESSAGE_TIPS)
	desc := util.GetMessage(util.MSG_ERROR_CENTER_TABLE_ERROR_DESCRIPTION_TIPS)
	action := util.GetMessage(util.MSG_ERROR_CENTER_TABLE_ERROR_ACTION_TIPS)
	return &util.OutputInfo{
		OutputFormat: util.TableFormat,
		FilterExpression: `[].{"` + productName + `":` + psn + `,"` + code + `":error_code,"` + msg +
			`":error_message,"` + desc + `":error_description,"` + action + `":error_solution}`,
		Fields: []string{util.TableNum, productName, code, msg, desc, action},
	}
}
