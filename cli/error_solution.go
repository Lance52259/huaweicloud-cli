// Package cli
// Copyright (c) Huawei Technologies Co., Ltd. 2023-2026. All rights reserved.
package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"hwcloudcli/model"
	"hwcloudcli/resource"
	"hwcloudcli/util"
	"net/http"
	"strings"
	"time"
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
	if err, query := warnSolutionsFromErrCenter(errCode, cliCtx.Command.Service); err != nil {
		util.Warnln(util.GetMessageWithTwoParam(util.MSG_API_ERROR_CENTER_LINK_TIPS, consoleUrl, query))
	}
}

// 判断是否需要在请求参数中添加服务名
func needAddProductParamInRequest(serviceName, errCode string) bool {
	return serviceName != util.NullString && (errCodeBelongsToCurrentService(errCode, serviceName) || !errCodeDeclaredService(errCode))
}

// 从名称上判断当前error code是否归属于当前服务
func errCodeBelongsToCurrentService(serviceName, errCode string) bool {
	return len(serviceName) <= len(errCode) && strings.EqualFold(serviceName, errCode[:len(serviceName)])
}

// 如果error code不包含“.”，则其未声明自己所属的服务
func errCodeDeclaredService(errCode string) bool {
	return strings.Contains(errCode, util.Separator)
}

func buildErrCenterServiceQuery(service string) string {
	return util.RefSeparator + service
}

func buildErrCenterKeywordQuery(query string) string {
	return strings.ReplaceAll(query, "&product=", "&productshort=")
}

// 从Error Center获取解决方案并向用户提示
func warnSolutionsFromErrCenter(errCode, serviceName string) (error, string) {
	// 获取error solution相关信息时，不展示期间的debug信息
	util.DebugMode = false
	if errCode == util.NullString {
		return errors.New("error code is empty"), buildErrCenterServiceQuery(serviceName)
	}
	reqQuery := fmt.Sprintf("?keyword=%s", util.EscapeQueryParam(errCode))
	if needAddProductParamInRequest(serviceName, errCode) {
		reqQuery += fmt.Sprintf("&product=%s", util.EscapeQueryParam(serviceName))
	}
	es, err := getSolutionsFromErrCenter(reqQuery, serviceName)
	if err != nil {
		return err, buildErrCenterKeywordQuery(reqQuery)
	}
	if len(es.filteredSolutions) == 0 {
		if es.totalSolutionLen > 0 {
			// 有解决方案，但其不属于当前服务时，提示当前错误码的错误中心链接
			return fmt.Errorf("no solution available for current service in %s response", es.source), buildErrCenterKeywordQuery(reqQuery)
		} else {
			// 获取不到解决方案时，只提示当前服务的错误中心链接
			return fmt.Errorf("no solution available in %s response", es.source), buildErrCenterServiceQuery(serviceName)
		}
	}
	tableLines, err := util.GetTableLines(getOutputInfoForErrorSolution(es.productShortName), es.filteredSolutions)
	if err == nil {
		util.Warnln(util.GetMessage(util.MSG_REQUEST_DIAGNOSIS_TIPS))
		util.WarnWithOutLineWrap(tableLines)
	}
	return err, buildErrCenterKeywordQuery(reqQuery)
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

// 从Error Center获取解决方案列表
func getSolutionsFromErrCenter(reqQuery, serviceName string) (*errorSolutions, error) {
	es := &errorSolutions{source: "Error Center", solutionName: "error_list", productShortName: "product_short_name", totalSolutionLen: 0, filteredSolutions: make([]interface{}, 0)}
	respBodyBytes, err := getSolsFromErrCenterRemote(reqQuery)
	if err != nil {
		return es, err
	}
	var bodyValue interface{}
	if err = json.Unmarshal(respBodyBytes, &bodyValue); err != nil {
		return es, err
	}
	parseErrorSolutions(es, bodyValue, serviceName)
	return es, nil
}

// 远程调用Error Center获取解决方案列表
func getSolsFromErrCenterRemote(reqQuery string) ([]byte, error) {
	request, err := http.NewRequest(util.GetMethod, resource.ErrCenterSolUrl+reqQuery+"&offset=0&limit=10", bytes.NewBuffer([]byte(util.NullString)))
	if err != nil {
		return []byte{}, err
	}
	util.CliLogError(request.URL.String())
	response, err := model.SendSimpleRequest(request, 2*time.Second, 2*time.Second)
	if err != nil {
		return []byte{}, err
	}
	return util.GetResponseBody(response, false)
}

// 从返回体中获取解决方案列表: 只取与当前服务名一致的解决方案
func parseErrorSolutions(es *errorSolutions, bodyValue interface{}, serviceName string) {
	solMap, ok := bodyValue.(map[string]interface{})
	if !ok {
		util.CliLogError(fmt.Sprintf("Failed to obtain solutions from %s. Cause: Response body is not a map.", es.source))
		return
	}
	errListValue, ok := solMap[es.solutionName]
	if !ok {
		util.CliLogError(fmt.Sprintf("Failed to obtain solutions from %s. Cause: Response body does not contain '%s' field.", es.source, es.solutionName))
		return
	}
	errSolutions, ok := errListValue.([]interface{})
	if !ok || len(errSolutions) == 0 {
		util.CliLogError(fmt.Sprintf("Failed to obtain solutions from %s. Cause: No solutions in response body.", es.source))
		return
	}
	var solutionMap map[string]interface{}
	var prodName interface{}
	var prodStr string
	es.totalSolutionLen = len(errSolutions)
	for _, solution := range errSolutions {
		solutionMap, ok = solution.(map[string]interface{})
		if !ok {
			continue
		}
		prodName, ok = solutionMap[es.productShortName]
		if !ok {
			continue
		}
		prodStr, ok = prodName.(string)
		if !ok {
			continue
		}
		if strings.EqualFold(prodStr, serviceName) {
			es.filteredSolutions = append(es.filteredSolutions, solution)
		}
	}
}
