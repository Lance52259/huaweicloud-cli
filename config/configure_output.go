// Copyright (c) Huawei Technologies Co., Ltd. 2022-2022. All rights reserved.
package config

import (
	"hwcloudcli/meta"
	"hwcloudcli/util"
	"io"
	"strings"
)

// 构造初始的outputInfo对象
func BuildInitOutputInfo() *util.OutputInfo {
	return &util.OutputInfo{OutputFormat: util.RawFormat, TableColsKey: OutputColsWithCli, TableRowsKey: OutputRowsWithCli, JsonFilterKey: JsonFilterWithCli}
}

func setOutputParamKey(outputInfo *util.OutputInfo, paramKey string) {
	if paramKey == OutputColsWithCli || paramKey == OutputCols {
		outputInfo.TableColsKey = paramKey
	} else if paramKey == OutputRowsWithCli || paramKey == OutputRows {
		outputInfo.TableRowsKey = paramKey
	} else if paramKey == OutputNumWithCli || paramKey == OutputNum {
		outputInfo.TableNumKey = paramKey
	} else if paramKey == JsonFilterWithCli || paramKey == JsonFilter {
		outputInfo.JsonFilterKey = paramKey
	}
}

func CheckOutputFormatParams(outputValues map[string]string, outputInfo *util.OutputInfo) error {
	if len(outputValues[OutputRows]) != 0 || len(outputValues[OutputCols]) != 0 {
		if len(outputValues[JsonFilter]) == 0 {
			util.Warnln(util.GetMessageWithOneParam(util.MSG_CLI_OUTPUT_FIRST_TIP, outputInfo.TableRowsKey+util.RefSeparator+outputInfo.TableColsKey))
		} else {
			util.Warnln(util.GetMessageWithOneParam(util.MSG_CLI_OUTPUT_FIRST_TIP, outputInfo.JsonFilterKey+util.RefSeparator+outputInfo.TableRowsKey+util.RefSeparator+outputInfo.TableColsKey))
		}
	} else {
		if len(outputValues[JsonFilter]) != 0 {
			util.Warnln(util.GetMessageWithOneParam(util.MSG_CLI_OUTPUT_FIRST_TIP, outputInfo.JsonFilterKey))
		}
	}

	if !util.IsElemInSlice(outputValues[util.OutputWithCli], OutputFormatList) {
		return util.UseTagError(util.GetMessageWithTwoParam(util.MSG_CONFIG_ENUM_UNSUPPORT_ERROR, util.OutputWithCli, util.BracketSliceToString(OutputFormatList)))
	}
	if len(outputValues[OutputNum]) != 0 {
		if outputValues[util.OutputWithCli] != util.TableFormat {
			return util.UseTagError(util.GetMessage(util.MSG_NUM_ONLY_IN_TABLE_ERROR))
		}
		if !util.IsElemInSlice(outputValues[OutputNum], BoolValueList) {
			return util.UseTagError(util.GetMessageWithTwoParam(util.MSG_CONFIG_ENUM_UNSUPPORT_ERROR, outputInfo.TableNumKey, util.LeftBracket+strings.Join(BoolValueList, util.VerticalLine)+util.RightBracket))
		}
	}
	return nil
}

// 从入参中获取表格打印的字段和层级数据
func GetColAndRowValues(tableParam map[string]string) ([]string, string) {
	var cols []string
	if !strings.EqualFold(tableParam[OutputNum], util.FalseStr) {
		cols = append(cols, util.TableNum)
	}
	if len(tableParam[OutputCols]) > 0 {
		colParamSlice := strings.Split(tableParam[OutputCols], util.Comma)
		cols = append(cols, colParamSlice...)
	}
	var rows string
	if len(tableParam[OutputRows]) > 0 {
		rows = strings.ReplaceAll(tableParam[OutputRows], util.OneSpaceStr, util.NullString)
	}
	return cols, rows
}

// config命令格式化输出
func configCmdOutput(params meta.InputParams, write io.Writer, originStr string) {
	opi := BuildInitOutputInfo()
	err := CheckAndSetOutputParams(opi, params)
	if err != nil {
		util.Errorln(err)
		return
	}
	util.ProcessOutput(originStr, opi, write)
}

// 校验输入的output参数
func CheckAndSetOutputParams(opi *util.OutputInfo, optionParams meta.InputParams) error {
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
	if outputValues[util.QueryWithCli] != util.NullString && outputValues[util.OutputWithCli] == util.NullString {
		outputValues[util.OutputWithCli] = util.JsonFormat
	}
	if outputValues[util.OutputWithCli] != util.NullString {
		if err := CheckOutputFormatParams(outputValues, opi); err != nil {
			return err
		}
		opi.QueryOutput = &util.Output{
			Format:    outputValues[util.OutputWithCli],
			Query:     outputValues[util.QueryWithCli],
			RowNumber: outputValues[OutputNum]}
	} else {
		if outputValues[JsonFilter] != util.NullString {
			if outputValues[OutputRows] == util.NullString &&
				outputValues[OutputCols] == util.NullString &&
				outputValues[OutputNum] == util.NullString {
				opi.FilterExpression = outputValues[JsonFilter]
				return nil
			}
			return util.UseTagError(util.GetMessage(util.MSG_OUTPUT_FORMAT_DUPLICATE_ERROR))
		}
		if outputValues[OutputRows] == util.NullString && outputValues[OutputCols] == util.NullString {
			return nil
		}
		if outputValues[OutputNum] != util.NullString && !util.IsElemInSlice(outputValues[OutputNum], BoolValueList) {
			return util.UseTagError(util.GetMessageWithTwoParam(util.MSG_CONFIG_ENUM_UNSUPPORT_ERROR, opi.TableNumKey, util.BracketSliceToString(BoolValueList)))
		}
		opi.OutputFormat = util.TableFormat
		opi.Fields, opi.FilterExpression = GetColAndRowValues(outputValues)
	}
	return nil
}
