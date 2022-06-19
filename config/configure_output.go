// Copyright (c) Huawei Technologies Co., Ltd. 2022-2022. All rights reserved.
package config

import (
    "encoding/json"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "io"
    "strings"
)

// 构造初始的outputInfo对象
func BuildInitOutputInfo() *util.OutputInfo {
    return &util.OutputInfo{OutputFormat: util.RawFormat, TableColsKey: OutputColsWithCli, TableRowsKey: OutputRowsWithCli, JsonFilterKey: JsonFilterWithCli}
}

// 从map中获取目标预留的OutPut相关CLI系统参数的值，有cli-xx时取cli-xx的值，没有cli-xx时取原预留系统参数的值，两者都有时提示用户cli-xx优先识别
func GetOutPutParamsFromMap(outputInfo *util.OutputInfo, paramMap meta.UserParams) map[string]string {
    targetValue := make(map[string]string)
    if len(paramMap) == 0 {
        return targetValue
    }

    for _, outputFormatParam := range OutputFormatParams {
        paramKey, paramValue := getReservedParamAndDeleteRedundant(paramMap, outputFormatParam)
        SetOutputParamKey(outputInfo, paramKey)
        targetValue[outputFormatParam] = paramValue.Value
    }
    return targetValue
}

func SetOutputParamKey(outputInfo *util.OutputInfo, paramKey string) {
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

// 根据输出参数打印结果：表格化输出 或 对json结构体的内容进行JMESPath查询过滤
func printResultByOutPutParams(paramMap meta.UserParams, jsonStr []byte, write io.Writer) {
    outputInfo := BuildInitOutputInfo()
    outputValues := GetOutPutParamsFromMap(outputInfo, paramMap)
    OutputInFormat(outputValues, jsonStr, outputInfo, write)
}

func OutputInFormat(outputValues map[string]string, jsonStr []byte, outputInfo *util.OutputInfo, write io.Writer) {
    if outputValues[util.QueryWithCli] != util.NullString && outputValues[util.OutputWithCli] == util.NullString {
        outputValues[util.OutputWithCli] = util.JsonFormat
    }
    if outputValues[util.OutputWithCli] != util.NullString {
        if err := CheckOutputFormatParams(outputValues, outputInfo); err != nil {
            util.Errorln(err)
            return
        }
        output := &util.Output{Format: outputValues[util.OutputWithCli], Query: outputValues[util.QueryWithCli], RowNumber: outputValues[OutputNum]}
        util.FormatOutput(output, string(jsonStr), write)
    } else {
        if outputValues[OutputRows] == util.NullString && outputValues[OutputCols] == util.NullString {
            // 对json结果进行JMESPath查询过滤并输出
            outputInfo.FilterExpression = outputValues[JsonFilter]
            JMESPathAndPrintln(jsonStr, outputInfo, write)
        } else {
            if outputValues[JsonFilter] != util.NullString {
                util.Errorln(util.AddUseErrorTag(util.GetMessage(util.MSG_OUTPUT_FORMAT_DUPLICATE_ERROR)))
                return
            }
            // 表格化输出
            if outputValues[OutputNum] != util.NullString && !util.IsElemInSlice(outputValues[OutputNum], BoolValueList) {
                util.Errorln(util.AddUseErrorTag(util.GetMessageWithTwoParam(util.MSG_CONFIG_ENUM_UNSUPPORT_ERROR, outputInfo.TableNumKey, BracketSliceToString(BoolValueList))))
                return
            }
            buildTableParamAndOutput(outputInfo, outputValues, string(jsonStr))
        }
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
        return util.AddUseErrorTag(util.GetMessageWithTwoParam(util.MSG_CONFIG_ENUM_UNSUPPORT_ERROR, util.OutputWithCli, BracketSliceToString(OutputFormatList)))
    }
    if len(outputValues[OutputNum]) != 0 {
        if outputValues[util.OutputWithCli] != util.TableFormat {
            return util.AddUseErrorTag(util.GetMessage(util.MSG_NUM_ONLY_IN_TABLE_ERROR))
        }
        if !util.IsElemInSlice(outputValues[OutputNum], BoolValueList) {
            return util.AddUseErrorTag(util.GetMessageWithTwoParam(util.MSG_CONFIG_ENUM_UNSUPPORT_ERROR, outputInfo.TableNumKey, util.LeftBracket+strings.Join(BoolValueList, util.VerticalLine)+util.RightBracket))
        }
    }
    return nil
}

// 对结果进行JMESPath查询过滤
func JMESPathAndPrintln(jsonStr []byte, outputInfo *util.OutputInfo, write io.Writer) {
    if outputInfo.FilterExpression == util.NullString {
        util.FormatPrintJsonResult(string(jsonStr), write)
        return
    }
    var dateMap interface{}
    err := json.Unmarshal(jsonStr, &dateMap)
    if err != nil {
        util.Warnln(util.GetMessageWithOneParam(util.MSG_JSON_JMESPATH_QUERY_PRINT_ERROR, err.Error()))
        util.FormatPrintJsonResult(string(jsonStr), write)
        return
    }
    filteredJsonResult := util.GetFilteredJsonResult(dateMap, string(jsonStr), outputInfo)
    util.FormatPrintJsonResult(filteredJsonResult, write)
}

func buildTableParamAndOutput(outputInfo *util.OutputInfo, outputValues map[string]string, body string) {
    outputInfo.OutputFormat = util.TableFormat
    cols, rows := GetColAndRowValues(outputValues)
    outputInfo.FilterExpression = rows
    outputInfo.Fields = cols
    util.TableOutput(body, outputInfo)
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
