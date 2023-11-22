// Package config
// Copyright (c) Huawei Technologies Co., Ltd. 2022-2023. All rights reserved.
package config

import (
	"hwcloudcli/common"
	"hwcloudcli/util"
	"io"
	"strings"
)

// BuildInitOutputInfo 构造初始的outputInfo对象
func BuildInitOutputInfo() *util.OutputInfo {
	return &util.OutputInfo{OutputFormat: util.RawFormat, TableColsKey: OutputColsParam, TableRowsKey: OutputRowsParam, JsonFilterKey: JsonFilterParam}
}

func setOutputParamKey(opi *util.OutputInfo, paramKey string) {
	if paramKey == OutputColsParam || paramKey == OutputColsOldParam {
		opi.TableColsKey = paramKey
	} else if paramKey == OutputRowsParam || paramKey == OutputRowsOldParam {
		opi.TableRowsKey = paramKey
	} else if paramKey == util.OutputNumParam || paramKey == OutputNumOldParam {
		opi.TableNumKey = paramKey
	} else if paramKey == JsonFilterParam || paramKey == JsonFilterOldParam {
		opi.JsonFilterKey = paramKey
	}
}

func CheckOutputFormatParams(outputValues map[string]string, opi *util.OutputInfo) error {
	if len(outputValues[OutputRowsOldParam]) != 0 || len(outputValues[OutputColsOldParam]) != 0 {
		if len(outputValues[JsonFilterOldParam]) == 0 {
			util.Warnln(util.GetMessageWithOneParam(util.MSG_CLI_OUTPUT_FIRST_TIPS, opi.TableRowsKey+util.RefSeparator+opi.TableColsKey))
		} else {
			util.Warnln(util.GetMessageWithOneParam(util.MSG_CLI_OUTPUT_FIRST_TIPS, opi.JsonFilterKey+util.RefSeparator+opi.TableRowsKey+util.RefSeparator+opi.TableColsKey))
		}
	} else {
		if len(outputValues[JsonFilterOldParam]) != 0 {
			util.Warnln(util.GetMessageWithOneParam(util.MSG_CLI_OUTPUT_FIRST_TIPS, opi.JsonFilterKey))
		}
	}
	outputFormatList := GetOutputFormatList()
	if !util.IsElemInSlice(outputValues[OutputParam], outputFormatList) {
		return util.UseTagError(util.GetMessageWithTwoParam(util.MSG_CONFIG_ENUM_UNSUPPORT_ERROR, OutputParam, util.BracketJoined(outputFormatList)))
	}
	if len(outputValues[OutputNumOldParam]) != 0 {
		if outputValues[OutputParam] != util.TableFormat {
			return util.UseTagError(util.GetMessage(util.MSG_NUM_ONLY_IN_TABLE_ERROR))
		}
		if !util.IsElemInSlice(outputValues[OutputNumOldParam], BoolValueList) {
			return util.UseTagError(util.GetMessageWithTwoParam(util.MSG_CONFIG_ENUM_UNSUPPORT_ERROR, opi.TableNumKey, util.BracketJoined(BoolValueList)))
		}
	}
	return nil
}

// GetColAndRowValues 从入参中获取表格打印的字段和层级数据
func GetColAndRowValues(tableParam map[string]string) ([]string, string) {
	var cols []string
	if !strings.EqualFold(tableParam[OutputNumOldParam], util.FalseStr) {
		cols = append(cols, util.TableNum)
	}
	if len(tableParam[OutputColsOldParam]) > 0 {
		colParamSlice := strings.Split(tableParam[OutputColsOldParam], util.Comma)
		cols = append(cols, colParamSlice...)
	}
	var rows string
	if len(tableParam[OutputRowsOldParam]) > 0 {
		rows = strings.ReplaceAll(tableParam[OutputRowsOldParam], util.OneSpaceStr, util.NullString)
	}
	return cols, rows
}

// config命令格式化输出
func configCmdOutput(params common.InputParams, write io.Writer, originStr string) {
	opi := BuildInitOutputInfo()
	err := CheckAndSetOutputParams(opi, params)
	if err != nil {
		util.Errorln(err)
		return
	}
	util.ProcessOutput(originStr, opi, write)
}

// CheckAndSetOutputParams 校验输入的output参数
func CheckAndSetOutputParams(opi *util.OutputInfo, optionParams common.InputParams) error {
	if len(optionParams) == 0 {
		return nil
	}
	outputValues := make(map[string]string)
	for _, outputFormatParam := range OutputFormatParams {
		paramKey, paramValue := GetReservedParamValue(optionParams, outputFormatParam)
		if paramKey != util.NullString {
			if strings.TrimSpace(paramValue.Value) == util.NullString {
				return util.UseTagError(util.GetMessageWithOneParam(util.MSG_PARAM_INVALID_ERROR, paramKey))
			}
			outputValues[outputFormatParam] = paramValue.Value
			setOutputParamKey(opi, paramKey)
		}
	}
	if outputValues[util.QueryParam] != util.NullString && outputValues[OutputParam] == util.NullString {
		outputValues[OutputParam] = util.JsonFormat
	}
	if outputValues[OutputParam] != util.NullString {
		if err := CheckOutputFormatParams(outputValues, opi); err != nil {
			return err
		}
		opi.QueryOutput = &util.Output{
			Format:    outputValues[OutputParam],
			Query:     outputValues[util.QueryParam],
			RowNumber: outputValues[OutputNumOldParam]}
	} else {
		if outputValues[JsonFilterOldParam] != util.NullString {
			if outputValues[OutputRowsOldParam] == util.NullString &&
				outputValues[OutputColsOldParam] == util.NullString &&
				outputValues[OutputNumOldParam] == util.NullString {
				opi.FilterExpression = outputValues[JsonFilterOldParam]
				return nil
			}
			return util.UseTagError(util.GetMessage(util.MSG_OUTPUT_FORMAT_DUPLICATE_ERROR))
		}
		if outputValues[OutputRowsOldParam] == util.NullString && outputValues[OutputColsOldParam] == util.NullString {
			return nil
		}
		if outputValues[OutputNumOldParam] != util.NullString && !util.IsElemInSlice(outputValues[OutputNumOldParam], BoolValueList) {
			return util.UseTagError(util.GetMessageWithTwoParam(util.MSG_CONFIG_ENUM_UNSUPPORT_ERROR, opi.TableNumKey, util.BracketJoined(BoolValueList)))
		}
		opi.OutputFormat = util.TableFormat
		opi.Fields, opi.FilterExpression = GetColAndRowValues(outputValues)
	}
	return nil
}
