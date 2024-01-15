// Package cli
// Copyright (c) Huawei Technologies Co., Ltd. 2023-2024. All rights reserved.
package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"hwcloudcli/config"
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
func processFailedRespBodyAndErrInfo(cliCtx *model.Context, originBody, requestId string) {
	result, err := util.GetOutputStr(cliCtx.Command.Output, originBody)
	if err != nil {
		// 在提示时，为避免提示内容看上去像错误信息，故只打印err的值，即err.Error()，不打印错误的分类标签
		util.Warnln(err.Error())
	}
	util.CliLogErrorAndPrintln(cliCtx.Write, result)
	if !util.IsWarn() {
		return
	}
	errCode, errMsg := util.GetErrInfo(originBody)
	if !util.IsElemInSlice(util.Station, util.SupportAPIDiagnosisStation) {
		if err, query := warnSolutionsFromErrCenter(errCode, cliCtx.Command.Service); err != nil {
			util.Warnln(util.GetMessageWithTwoParam(util.MSG_API_ERROR_CENTER_LINK_TIPS, consoleUrl, query))
		}
		return
	}
	// 仅华为云中国站、国际站支持通过API诊断服务获取解决方案
	apiDiagnosisLink := getAPIDiagnosisLink(requestId, errCode, errMsg)
	if warnSolutionsFromAPIDiagnosis(cliCtx, errCode, errMsg) != nil {
		if err, query := warnSolutionsFromErrCenter(errCode, cliCtx.Command.Service); err != nil {
			util.Warnln(util.GetMessageWithTwoParam(util.MSG_API_ERROR_CENTER_LINK_TIPS, consoleUrl, query))
		}
	}
	if apiDiagnosisLink != util.NullString {
		util.Warnln(util.GetMessageWithTwoParam(util.MSG_API_DIAGNOSIS_MORE_INFO_LINK_TIPS, consoleUrl, apiDiagnosisLink))
	}
}

// 获取API诊断的提示链接
func getAPIDiagnosisLink(requestId, errCode, errMsg string) string {
	if requestId == util.NullString && errCode == util.NullString && errMsg == util.NullString {
		return util.NullString
	}
	// %q: 会打印原始（即反引号围绕的）字符串；返回双引号围绕的字符串，由Go语法安全地转义。当errMsg中有转义符号如换行符时，可以保持原样输出，不换行
	return fmt.Sprintf(`{"request_id":"%s","error_code":"%s","error_message":%q}`, requestId, errCode, errMsg)
}

// 从API诊断获取解决方案并向用户提示
func warnSolutionsFromAPIDiagnosis(cliCtx *model.Context, errCode, errMsg string) error {
	// 获取和打印error solution相关信息时，不展示期间的debug信息
	util.DebugMode = false
	bodyMap := map[string]interface{}{"limit": 10, "offset": 0}
	if errCode != util.NullString {
		bodyMap["error_code"] = errCode
	}
	if errMsg != util.NullString {
		bodyMap["error_message"] = errMsg
	}
	if needAddProductParamInRequest(cliCtx.Command.Service, errCode) {
		bodyMap["product_short"] = cliCtx.Command.Service
	}
	bodyStr, err := util.ConvertMapToJsonStr(bodyMap)
	if err != nil {
		return err
	}
	es, err := getSolutionsFromAPIDiagnosis(cliCtx.Command.Profile, bodyStr, cliCtx.Command.Service)
	if err != nil {
		return err
	}
	if len(es.filteredSolutions) == 0 {
		return fmt.Errorf("no solution available in %s response", es.source)
	}
	tableLines, err := util.GetTableLines(getOutputInfoForErrorSolution(es.productShortName), formatErrSolutions(es))
	if err == nil {
		util.Warnln(util.GetMessage(util.MSG_REQUEST_DIAGNOSIS_TIPS))
		util.WarnWithOutLineWrap(tableLines)
	}
	return err
}

// 删除API诊断返回的解决方案中的格式符号
func formatErrSolutions(es *errorSolutions) []interface{} {
	for _, sol := range es.filteredSolutions {
		solMap, ok := sol.(map[string]interface{})
		if !ok {
			continue
		}
		solField, ok := solMap["error_solution"]
		if !ok {
			continue
		}
		solStr, ok := solField.(string)
		if ok {
			solMap["error_solution"] = simplifySolField(solStr)
		}
	}
	return es.filteredSolutions
}

type htmlSimplifier struct {
	textBuf           bytes.Buffer
	htmlBuf           bytes.Buffer
	htmlSymbolStarted bool
	aLink             string
	pSymbolCount      int
	aSymbolCount      int
	divSymbolCount    int
	spanSymbolCount   int
	strongSymbolCount int
	ulSymbolCount     int
	liSymbolCount     int
}

// 简化API诊断服务返回的error_solution字段的html内容，提取其中的文字内容
func simplifySolField(sol string) string {
	var hs htmlSimplifier
	for _, v := range []rune(sol) {
		switch v {
		case '<':
			if hs.htmlSymbolStarted {
				// 说明之前已经有以"<"开头的内容了，把它们作为文字内容写入到返回值
				hs.textBuf.WriteString(hs.htmlBuf.String())
				hs.htmlBuf.Reset()
			} else {
				hs.htmlSymbolStarted = true
			}
			hs.htmlBuf.WriteRune(v)
		case '>':
			if hs.htmlSymbolStarted {
				hs.htmlBuf.WriteRune(v)
				hs.htmlSymbolStarted = false
				hs.dealWithHtmlSymbol()
			} else {
				// 说明之前没有开始标识"<"，不是html标签，把这个">"作为文字内容写入到返回值
				hs.textBuf.WriteRune(v)
			}
		default:
			if hs.htmlSymbolStarted {
				hs.htmlBuf.WriteRune(v)
			} else {
				hs.textBuf.WriteRune(v)
			}
		}
	}
	if hs.htmlSymbolStarted {
		// 最后把有"<"头，无">"尾的内容添加到返回值中
		hs.textBuf.WriteString(hs.htmlBuf.String())
	}
	if hs.simplifiedCorrect() {
		return hs.removeEmptyLine()
	}
	return sol
}

// 当前html标签结束时，根据实际情况处理内容
func (hs *htmlSimplifier) dealWithHtmlSymbol() {
	s := hs.htmlBuf.String()
	hs.htmlBuf.Reset()
	if s == "<p>" {
		hs.pSymbolCount++
	} else if s == "</p>" {
		hs.pSymbolCount--
	} else if s == "<div>" {
		hs.divSymbolCount++
	} else if s == "</div>" {
		hs.divSymbolCount--
	} else if s == "<span>" {
		hs.spanSymbolCount++
	} else if s == "</span>" {
		hs.spanSymbolCount--
	} else if s == "<strong>" {
		hs.strongSymbolCount++
	} else if s == "</strong>" {
		hs.strongSymbolCount--
	} else if s == "<ul>" {
		hs.ulSymbolCount++
	} else if s == "</ul>" {
		hs.ulSymbolCount--
	} else if s == "<li>" {
		hs.liSymbolCount++
		// li的内容前加一个"*"，增加可读性
		hs.textBuf.WriteRune('*')
	} else if s == "</li>" {
		hs.liSymbolCount--
	} else if strings.HasPrefix(s, "<a href=") && strings.HasSuffix(s, ">") {
		hs.aSymbolCount++
		trimmed := strings.TrimPrefix(s, "<a href=")
		// 把a标签中的链接内容拿出来，用来添加到文字内容的后面
		hs.aLink = strings.TrimSuffix(trimmed, ">")
	} else if s == "</a>" {
		hs.aSymbolCount--
		if hs.aLink != util.NullString {
			// 链接标签保留原有的链接内容
			hs.textBuf.WriteString("(" + hs.aLink + ")")
			hs.aLink = util.NullString
		}
	} else {
		hs.textBuf.WriteString(s)
	}
}

// 判断简化过程是否正确的条件：所有的标签都被消除了
func (hs *htmlSimplifier) simplifiedCorrect() bool {
	return hs.pSymbolCount == 0 && hs.divSymbolCount == 0 && hs.ulSymbolCount == 0 && hs.liSymbolCount == 0 && hs.aSymbolCount == 0
}

// 移除简化结果中多余的空行；各行之间用空格拼接，避免表格输出结果过长
func (hs *htmlSimplifier) removeEmptyLine() string {
	splits := strings.Split(hs.textBuf.String(), util.NewlineSeparator)
	var output []string
	for _, s := range splits {
		if s != util.NullString {
			output = append(output, s)
		}
	}
	return strings.Join(output, util.OneSpaceStr)
}

// 判断是否需要在请求参数中添加服务名
func needAddProductParamInRequest(serviceName, errCode string) bool {
	return serviceName != util.NullString && (errCodeBelongsToCurrentService(errCode, serviceName) || !errCodeDeclaredService(errCode))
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

// 从API诊断获取解决方案列表
func getSolutionsFromAPIDiagnosis(curProfile *config.Profile, bodyStr, serviceName string) (*errorSolutions, error) {
	es := &errorSolutions{source: "API Diagnosis", solutionName: "solutions", productShortName: "product_short", totalSolutionLen: 0, filteredSolutions: make([]interface{}, 0)}
	respBodyBytes, err := getSolsFromAPIDiagnosisRemote(curProfile, bodyStr)
	if err != nil {
		return es, err
	}
	var solutionValue interface{}
	if err = json.Unmarshal(respBodyBytes, &solutionValue); err != nil {
		return es, err
	}
	parseErrorSolutions(es, solutionValue, serviceName)
	return es, nil
}

// 远程调用API诊断获取解决方案列表
func getSolsFromAPIDiagnosisRemote(curProfile *config.Profile, bodyStr string) ([]byte, error) {
	request, err := http.NewRequest(util.PostMethod, resource.ApiDiagnosisSolUrl, bytes.NewBuffer([]byte(bodyStr)))
	if err != nil {
		return []byte{}, err
	}
	if curProfile != nil {
		if err = model.GetCred(request, curProfile, curProfile.AuthMode); err != nil {
			return []byte{}, err
		}
	}
	util.CliLogError(request.URL.String())
	response, err := model.SendSimpleRequest(request, 2*time.Second, 2*time.Second)
	if err != nil {
		if curProfile != nil {
			return getSolsFromAPIDiagnosisRemote(nil, bodyStr)
		}
		return []byte{}, err
	}
	respBodyBytes, err := util.GetResponseBody(response, false)
	if err != nil && curProfile != nil {
		return getSolsFromAPIDiagnosisRemote(nil, bodyStr)
	}
	return respBodyBytes, err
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

// 从名称上判断当前error code是否归属于当前服务
func errCodeBelongsToCurrentService(errCode, serviceName string) bool {
	return len(serviceName) <= len(errCode) && strings.EqualFold(serviceName, errCode[:len(serviceName)])
}

// 如果error code不包含“.”，则其未声明自己所属的服务
func errCodeDeclaredService(errCode string) bool {
	return strings.Contains(errCode, util.Separator)
}
