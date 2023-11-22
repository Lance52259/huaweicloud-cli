// Package cli
// Copyright (c) Huawei Technologies Co., Ltd. 2020-2023. All rights reserved.
package cli

import (
	"bytes"
	"errors"
	"fmt"
	"github.com/c-bata/go-prompt"
	"golang.org/x/term"
	"hwcloudcli/common"
	"hwcloudcli/config"
	"hwcloudcli/model"
	"hwcloudcli/resource"
	"hwcloudcli/util"
	"io"
	"net/http"
	"os"
	"sort"
	"strings"
	"sync"
	"time"
)

func printServiceUsage(service string, write io.Writer) {
	util.WritePrint(write, "%s:\n  %s %s%s\n\n", config.Usage, util.CliShortName, service, " <operation> --param1=value1 --param2=value2 ...")
}

func printServiceInfo(service string, write io.Writer) {
	util.WritePrint(write, "%s\n  %s\n\n", "Service:", service)
}

func printServiceOperations(cmd *model.Command, write io.Writer) {
	operations, err := resource.GetServiceOperations(cmd)
	if err != nil {
		fmt.Println()
		util.Errorln(err)
		return
	}
	operationList := getParamMessage(operations)
	util.WritePrint(write, "%s\n", "Available Operations:")
	if err = sliceColumnPrint(operationList); err != nil {
		for _, operation := range operationList {
			util.NoteWrite(write, util.SpaceStr+operation)
		}
	}
	util.InfoWrite(write, util.NewlineSeparator+util.GetMessageWithTwoParam(util.MSG_OPERATION_HELP_TIPS, util.CliShortName, cmd.Service))
}

func getParamMessage(operations *resource.OperationList) []string {
	var version string
	var operationList []string
	if !operations.IsMultiple {
		for _, opeDef := range operations.ApiList {
			operationList = append(operationList, opeDef.Name)
		}
	} else {
		for _, opeDef := range operations.ApiList {
			if len(opeDef.Versions) <= 1 {
				operationList = append(operationList, opeDef.Name)
				continue
			}
			for _, version = range opeDef.Versions {
				operationList = append(operationList, combApiAndVersion(opeDef.Name, version))
			}
		}
	}
	sort.Strings(operationList)
	return operationList
}

func getParamSuggests(operations *resource.OperationList) []prompt.Suggest {
	var version string
	var operationList []prompt.Suggest
	if !operations.IsMultiple {
		for _, opeDef := range operations.ApiList {
			operationList = append(operationList, prompt.Suggest{Text: opeDef.Name, Description: getParamDescription(opeDef)})
		}
		sortPromptSuggest(operationList)
		return operationList
	}
	for _, opeDef := range operations.ApiList {
		if len(opeDef.Versions) <= 1 {
			operationList = append(operationList, prompt.Suggest{Text: opeDef.Name, Description: getParamDescription(opeDef)})
			continue
		}
		for _, version = range opeDef.Versions {
			name := combApiAndVersion(opeDef.Name, version)
			if desc, ok := opeDef.Suggests[version]; ok {
				operationList = append(operationList, prompt.Suggest{Text: name, Description: desc})
			} else {
				operationList = append(operationList, prompt.Suggest{Text: name, Description: name})
			}

		}
	}
	sortPromptSuggest(operationList)
	return operationList
}

func getParamDescription(definition resource.OperationDefinition) string {
	if len(definition.Versions) == 0 {
		return definition.Name
	}
	if desc, ok := definition.Suggests[definition.Versions[0]]; ok {
		return desc
	}
	return definition.Name
}

func printOperationDescription(description string, write io.Writer) {
	util.WritePrint(write, "%s%s\n", config.Description, util.Colon)
	description = strings.Trim(description, util.OneSpaceStr)
	description = strings.Trim(description, util.NewlineSeparator)
	descriptionArr := strings.Split(description, util.NewlineSeparator)
	for _, description := range descriptionArr {
		util.WritePrint(write, "%s%s\n", util.SpaceStr, description)
	}
	fmt.Println()
}

func printOperationMethod(method string, write io.Writer) {
	util.WritePrint(write, "%s%s\n", config.Method, util.Colon)
	method = strings.Trim(method, util.OneSpaceStr)
	method = strings.Trim(method, util.NewlineSeparator)
	util.WritePrint(write, "%s%s\n\n", util.SpaceStr, method)
}

func printOperationParams(cmd *model.Command, write io.Writer) {
	var params []string
	paramInfo := "--cli-region\n    required\tstring\t" + getRegionOrProjectUsage(config.RegionParam)
	params = append(params, paramInfo)
	paramsLib := cmd.Params
	sort.Sort(resource.ParamSlice(paramsLib))
	var paramType string
	symbol := "。"
	if cmd.Conf.Configuration.Language == util.LangEn {
		symbol = util.Separator
	}

	for _, param := range paramsLib {
		// 若为非必须用户输入的参数，则help命令不显示该参数
		if model.IsHiddenParams(param, cmd.Service) {
			continue
		}
		if strings.Contains(param.ParamType, util.ParamTypeNonFlag) {
			paramType = strings.ReplaceAll(param.ParamType, util.ParamTypeNonFlag, util.GetMessage(util.MSG_PARAM_TYPE_NOT_DECLARED_TIPS))
		} else {
			paramType = param.ParamType
		}
		paramInfo = fmt.Sprintf("--%s\n    %s\t%s\t%s\t%s", param.GetParamName(),
			getRequired(&param), paramType, param.Position, getUsage(param, cmd.ServiceCategory, symbol))
		params = append(params, paramInfo)
	}

	if len(params) != 0 {
		util.WritePrint(write, "%s%s\n", config.Params, util.Colon)
	}
	for _, param := range params {
		util.WritePrint(write, "%s%s\n", util.SpaceStr, param)
	}
}

func execute(ctx *model.Context, regionValue *common.InputParam) {
	cliRequest, err := constructCLIRequest(ctx, regionValue)
	if err != nil {
		util.Errorln(err)
		return
	}
	response, err := restInvoke(&cliRequest, &(ctx.DebugRequest), ctx.Command.Profile, ctx.Write)
	if err != nil {
		util.Errorln(err)
		return
	}
	if isDryRun() {
		return
	}
	if response == nil {
		util.Errorln(util.OpenApiTagError(util.GetMessageWithOneParam(util.MSG_READ_RESPONSE_FAILED, util.GetMessage(util.MSG_RESPONSE_EMPTY_ERROR))))
		return
	}
	if ctx.Command.Wait != nil && util.IsSuccess(response.StatusCode) {
		waitExecute(ctx, response, cliRequest)
		return
	}
	processResponse(response, ctx)
}

func waitExecute(ctx *model.Context, response *http.Response, cliRequest model.CLIRequest) {
	finishTime := time.Now().Unix() + int64(ctx.Command.Wait.Timeout)
	wg := &sync.WaitGroup{}
	wg.Add(1)
	// 用来通知协程结束
	sig := make(chan struct{})
	defer close(sig)
	firstWait := true
	tempDebugMode := util.DebugMode
	var isNeedWait, waitSuccess bool
	var err error
	for {
		isNeedWait, waitSuccess, err = parseRspForWait(response, ctx.Command.Wait, finishTime)
		if !isNeedWait {
			break
		}
		if firstWait {
			go func() {
				util.SpinnerDuringBusy(sig, util.GetMessage(util.MSG_WAITER_WAITING_TIPS))
				wg.Done()
			}()
			// 避免for循环过程中打印过多debug信息，设置DebugMode为false
			util.DebugMode = false
			firstWait = false
		}
		time.Sleep(time.Duration(ctx.Command.Wait.Interval) * time.Second)
		response, err = restInvoke(&cliRequest, &(ctx.DebugRequest), ctx.Command.Profile, ctx.Write)
		if err != nil {
			util.Errorln(err)
			break
		}
	}
	if !firstWait {
		// 向通道发送数据，通知spinner停止，并删除等待打印痕迹
		sig <- struct{}{}
		wg.Wait()
	}
	if err != nil {
		util.Errorln(err)
	}
	if waitSuccess {
		util.Infoln(util.GetMessageWithTwoParam(util.MSG_WAITER_WAITING_SUCCESS, ctx.Command.Wait.Expr, ctx.Command.Wait.To))
	} else {
		util.Warnln(util.GetMessage(util.MSG_WAITER_EXPR_ERROR))
	}
	util.DebugMode = tempDebugMode
	processResponse(response, ctx)
}

func parseRspForWait(response *http.Response, waiter *model.WaitInfo, finishTime int64) (isNeedWait bool, waitSuccess bool, err error) {
	originBody, err := util.GetResponseBody(response, true)
	if err != nil {
		return false, false, err
	}
	defer func() {
		// 把response的body内容重新写入，供后续读取
		response.Body = io.NopCloser(bytes.NewBuffer(originBody))
	}()
	result, err := util.FormatOutput(&util.Output{Query: waiter.Expr, Format: util.JsonFormat}, string(originBody))
	if err != nil {
		return false, false, util.UseTagError(util.GetMessageWithTwoParam(util.MSG_PARAM_WAITER_ERROR, "expr",
			reBuildError(err.Error())))
	}

	if result == waiter.To {
		return false, true, nil
	}
	if time.Now().Unix() > finishTime {
		return false, false, util.OpenApiTagError(util.GetMessageWithThreeParam(util.MSG_WAITER_TIMEOUT_ERROR,
			waiter.Expr, result, waiter.To))
	}
	return true, false, nil
}

// 重新构造JMESPath查询时的报错信息
func reBuildError(errMsg string) string {
	newErrMsg := strings.TrimPrefix(errMsg, util.GetMessageWithOneParam(util.MSG_JSON_JMESPATH_QUERY_PRINT_ERROR, util.NullString))
	return strings.ReplaceAll(newErrMsg, util.QueryParam, "expr")
}

func sliceColumnPrint(services []string) error {
	maxElemLen := getSliceElemMaxLen(services) + 2
	row, cols := getPrintRowAndCol(len(services), maxElemLen)
	if row == -1 && cols == -1 {
		return errors.New("failed to obtain terminal width, or the terminal width is too small")
	}

	result := make([][]string, row)
	for i := range result {
		result[i] = make([]string, cols)
	}
	k := 0
	for i := 0; i < cols; i++ {
		for j := 0; j < row; j++ {
			if k >= len(services) {
				break
			}
			result[j][i] = appendStrip(services[k], maxElemLen-len(services[k]))
			k++
		}
	}

	for i := 0; i < row; i++ {
		var rowString string
		for j := 0; j < cols; j++ {
			rowString += result[i][j]
		}
		util.Noteln(rowString)
	}
	return nil
}

func getPrintRowAndCol(paramLen, maxElemLen int) (int, int) {
	if maxElemLen == 0 {
		return -1, -1
	}
	wide, _, err := term.GetSize(int(os.Stdout.Fd()))
	if err != nil {
		return -1, -1
	}
	cols := wide / maxElemLen
	if cols == 0 {
		return -1, -1
	}
	row := paramLen / cols
	if paramLen%cols != 0 {
		row++
	}
	return row, cols
}

func appendStrip(v string, i int) string {
	v = util.SpaceStr + v
	for k := 0; k < i-2; k++ {
		v += util.OneSpaceStr
	}
	return v
}

func getSliceElemMaxLen(services []string) (maxLen int) {
	for _, service := range services {
		if len(service) > maxLen {
			maxLen = len(service)
		}
	}
	return
}

func removeDupService(params []resource.ServiceDefinition) (result []string) {
	paramMap := map[string]struct{}{}
	for _, param := range params {
		if param.Service.Text == util.NullString {
			continue
		}
		if _, ok := paramMap[param.Service.Text]; !ok {
			paramMap[param.Service.Text] = struct{}{}
			result = append(result, param.Service.Text)
		}
	}
	return result
}

func removeDupServiceSuggest(params []resource.ServiceDefinition) (result []prompt.Suggest) {
	paramMap := map[string]struct{}{}
	for _, param := range params {
		if param.Service.Text == util.NullString {
			continue
		}
		if _, ok := paramMap[param.Service.Text]; !ok {
			paramMap[param.Service.Text] = struct{}{}
			result = append(result, param.Service)
		}
	}
	return result
}
