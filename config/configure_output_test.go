// Copyright (c) Huawei Technologies Co., Ltd. 2022-2022. All rights reserved.
package config

import (
	"fmt"
	"github.com/stretchr/testify/assert"
	"hwcloudcli/meta"
	"hwcloudcli/util"
	"testing"
)

func TestGetOutPutParamsFromMap(t *testing.T) {
	paramMap := meta.InputParams{
		OutputCols:        &meta.InputParamValue{Value: "aa", HasParsed: true},
		OutputRowsWithCli: &meta.InputParamValue{Value: "bb", HasParsed: true},
		OutputRows:        &meta.InputParamValue{Value: "bbb", HasParsed: true},
		OutputNum:         &meta.InputParamValue{Value: "false", HasParsed: true},
		"aa":              &meta.InputParamValue{Value: "false", HasParsed: true},
		JsonFilter:        &meta.InputParamValue{Value: "what", HasParsed: true},
		JsonFilterWithCli: &meta.InputParamValue{Value: "test", HasParsed: true},
	}
	outputInfo := BuildInitOutputInfo()
	targetValue := GetOutPutParamsFromMap(outputInfo, paramMap)
	assert.Equal(t, "bb", targetValue[OutputRows])
	assert.Equal(t, "aa", targetValue[OutputCols])
	assert.Equal(t, "false", targetValue[OutputNum])
	assert.Equal(t, "test", targetValue[JsonFilter])
	assert.Equal(t, OutputRowsWithCli, outputInfo.TableRowsKey)
	assert.Equal(t, OutputCols, outputInfo.TableColsKey)
	assert.Equal(t, JsonFilterWithCli, outputInfo.JsonFilterKey)
}

func TestPrintResultAccordingToFormat(t *testing.T) {
	write.Reset()
	inputMap := meta.InputParams{
		JsonFilterWithCli: &meta.InputParamValue{Value: "testKey1", HasParsed: true},
		JsonFilter:        &meta.InputParamValue{Value: "aa.cc", HasParsed: true},
		OutputCols:        &meta.InputParamValue{Value: "testKey2", HasParsed: true},
		OutputNum:         &meta.InputParamValue{Value: "false", HasParsed: true},
	}
	testMap := map[string]string{
		"testKey1": "testValue1",
		"testKey2": "testValue2",
		"testKey3": "testValue3",
		"testKey4": "testValue4",
	}
	jsonStr, err := getJsonByte(testMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	printResultByOutPutParams(inputMap, jsonStr, write)
	assert.Equal(t, util.NullString, write.String())

	write.Reset()
	inputMap = meta.InputParams{
		JsonFilterWithCli: &meta.InputParamValue{Value: "testKey2", HasParsed: true},
		JsonFilter:        &meta.InputParamValue{Value: "aa.cc", HasParsed: true},
	}
	printResultByOutPutParams(inputMap, jsonStr, write)
	assert.Equal(t, "\"testValue2\"\n", write.String())
}

func TestCheckOutputFormatParams(t *testing.T) {
	outputInfo := BuildInitOutputInfo()
	outputValues := map[string]string{
		OutputWithCli: "aa",
	}
	err := CheckOutputFormatParams(outputValues, outputInfo)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_CONFIG_ENUM_UNSUPPORT_ERROR, util.OutputWithCli, util.BracketSliceToString(OutputFormatList))))

	outputValues[OutputWithCli] = util.JsonFormat
	outputValues[OutputRows] = "vpcs"
	err = CheckOutputFormatParams(outputValues, outputInfo)
	assert.Nil(t, err)

	outputValues[OutputRows] = util.NullString
	outputValues[OutputCols] = "id"
	outputValues[JsonFilter] = "vpcs[1]"
	outputValues[OutputNum] = util.FalseStr
	err = CheckOutputFormatParams(outputValues, outputInfo)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessage(util.MSG_NUM_ONLY_IN_TABLE_ERROR)))

	outputValues[OutputCols] = util.NullString
	outputValues[OutputWithCli] = util.TableFormat
	err = CheckOutputFormatParams(outputValues, outputInfo)
	assert.Nil(t, err)

	outputValues[OutputNum] = "aa"
	err = CheckOutputFormatParams(outputValues, outputInfo)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_CONFIG_ENUM_UNSUPPORT_ERROR, outputInfo.TableNumKey, util.BracketSliceToString(BoolValueList))))

	outputValues[OutputWithCli] = util.TsvFormat
	err = CheckOutputFormatParams(outputValues, outputInfo)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessage(util.MSG_NUM_ONLY_IN_TABLE_ERROR)))

	outputValues[OutputNum] = util.TrueStr
	err = CheckOutputFormatParams(outputValues, outputInfo)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessage(util.MSG_NUM_ONLY_IN_TABLE_ERROR)))
}

func TestJMESPathAndPrintln(t *testing.T) {
	write.Reset()
	outputInfo := BuildInitOutputInfo()
	outputInfo.FilterExpression = "cliJsonFilter"
	inputStr := `{"cli-json-filter":"mode","json-filter":"aa.cc","outputCols":"test","output-num":"false"}`
	JMESPathAndPrintln([]byte(inputStr), outputInfo, write)
	except := `{
  "cli-json-filter": "mode",
  "json-filter": "aa.cc",
  "outputCols": "test",
  "output-num": "false"
}
`
	assert.Equal(t, except, write.String())

	write.Reset()
	outputInfo.FilterExpression = "outputCols"
	JMESPathAndPrintln([]byte(inputStr), outputInfo, write)
	assert.Equal(t, "\"test\"\n", write.String())

	write.Reset()
	outputInfo.FilterExpression = util.NullString
	JMESPathAndPrintln([]byte(inputStr), outputInfo, write)
	assert.Equal(t, except, write.String())

	write.Reset()
	outputInfo.FilterExpression = JsonFilterWithCli
	JMESPathAndPrintln([]byte(inputStr), outputInfo, write)
	assert.Equal(t, "\"mode\"\n", write.String())
}

func TestBuildTableParamAndOutput(t *testing.T) {
	outputInfo := &util.OutputInfo{OutputFormat: util.TableFormat, TableRowsKey: OutputRows, TableColsKey: OutputCols}
	outputValues := map[string]string{
		OutputNum:  "true",
		OutputCols: "interface,region,region_id,url",
		OutputRows: "response_body.token.catalog[0].endpoints[0]",
	}
	bodyStr := `{
    "response_body": {
        "token": {
            "expires_at": "2021-08-07T02:44:04.178000Z",
            "methods": [
                "test"
            ],
            "catalog": [
                {
                    "endpoints": [
                        {
                            "id": "testId",
                            "interface": "public",
                            "region": "br-iaas-odin1",
                            "region_id": "br-iaas-odin1",
                            "url": "requestSchema://test.endpoint/v1/testId"
                        }
                    ],
                    "name": "dss",
                    "type": "dss"
                }
            ]
        }
    }
}`
	buildTableParamAndOutput(outputInfo, outputValues, bodyStr)
	assert.True(t, true)
}

func TestGetColAndRowValues(t *testing.T) {
	tableParam := map[string]string{OutputRows: "vpcs[0:2"}
	cols, rows := GetColAndRowValues(tableParam)
	assert.Len(t, cols, 1)
	assert.Equal(t, "vpcs[0:2", rows)

	tableParam[OutputRows] = "vpcs[0].routes"
	tableParam[OutputCols] = "destination,nexthop"
	cols, rows = GetColAndRowValues(tableParam)
	assert.Len(t, cols, 3)
	assert.Equal(t, "vpcs[0].routes", rows)

	tableParam[OutputRows] = util.NullString
	tableParam[OutputCols] = "name,mode,projectId"
	cols, rows = GetColAndRowValues(tableParam)
	assert.Len(t, cols, 4)
	assert.Equal(t, util.NullString, rows)

	tableParam[OutputNum] = util.FalseStr
	cols, _ = GetColAndRowValues(tableParam)
	assert.Len(t, cols, 3)
}
