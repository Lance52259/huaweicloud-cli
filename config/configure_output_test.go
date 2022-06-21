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
    paramMap := meta.UserParams{
        OutputCols:        &meta.UserParamValue{Value: "aa", HasParsed: true},
        OutputRowsWithCli: &meta.UserParamValue{Value: "bb", HasParsed: true},
        OutputRows:        &meta.UserParamValue{Value: "bbb", HasParsed: true},
        OutputNum:         &meta.UserParamValue{Value: "false", HasParsed: true},
        "aa":              &meta.UserParamValue{Value: "false", HasParsed: true},
        JsonFilter:        &meta.UserParamValue{Value: "what", HasParsed: true},
        JsonFilterWithCli: &meta.UserParamValue{Value: "test", HasParsed: true},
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
    inputMap := meta.UserParams{
        JsonFilterWithCli: &meta.UserParamValue{Value: "mode", HasParsed: true},
        JsonFilter:        &meta.UserParamValue{Value: "aa.cc", HasParsed: true},
        OutputCols:        &meta.UserParamValue{Value: "accessKeyId", HasParsed: true},
        OutputNum:         &meta.UserParamValue{Value: "false", HasParsed: true},
    }
    testProfile := Profile{
        ProfileName:     "test",
        AuthMode:        "modeTest",
        AccessKeyId:     "akTest",
        SecretAccessKey: "skTest",
    }
    jsonStr, err := getJsonByte(testProfile)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    printResultByOutPutParams(inputMap, jsonStr, write)
    assert.Equal(t, util.NullString, write.String())

    write.Reset()
    inputMap = meta.UserParams{
        JsonFilterWithCli: &meta.UserParamValue{Value: "mode", HasParsed: true},
        JsonFilter:        &meta.UserParamValue{Value: "aa.cc", HasParsed: true},
    }
    printResultByOutPutParams(inputMap, jsonStr, write)
    assert.Equal(t, "\"modeTest\"\n", write.String())
}

func TestCheckOutputFormatParams(t *testing.T) {
    outputInfo := BuildInitOutputInfo()
    outputValues := map[string]string{
        OutputWithCli: "aa",
    }
    err := CheckOutputFormatParams(outputValues, outputInfo)
    util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_CONFIG_ENUM_UNSUPPORT_ERROR, util.OutputWithCli, BracketSliceToString(OutputFormatList))))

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
    util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_CONFIG_ENUM_UNSUPPORT_ERROR, outputInfo.TableNumKey, BracketSliceToString(BoolValueList))))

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
    inputStr := `{"cli-json-filter":"mode","json-filter":"aa.cc","outputCols":"accessKeyId","output-num":"false"}`
    JMESPathAndPrintln([]byte(inputStr), outputInfo, write)
    except := `{
  "cli-json-filter": "mode",
  "json-filter": "aa.cc",
  "outputCols": "accessKeyId",
  "output-num": "false"
}
`
    assert.Equal(t, except, write.String())

    write.Reset()
    outputInfo.FilterExpression = "outputCols"
    JMESPathAndPrintln([]byte(inputStr), outputInfo, write)
    assert.Equal(t, "\"accessKeyId\"\n", write.String())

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
        OutputCols: "interface",
        OutputRows: "response_body.token.catalog[0].endpoints[0]",
    }
    bodyStr := `{
    "response_body": {
        "token": {
            "expires_at": "2021-08-07T02:44:04.178000Z",
            "methods": [
                "password"
            ],
            "catalog": [
                {
                    "endpoints": [
                        {
                            "id": "5522ec63xxxxxxxxxxxx8ac297d",
                            "interface": "public",
                            "region": "br-iaas-odin1",
                            "region_id": "br-iaas-odin1",
                            "url": "https://test.endpoint/v1/5522ec63xxxxxxxxxxxx8ac297d"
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
