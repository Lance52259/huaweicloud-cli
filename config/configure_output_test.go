// Copyright (c) Huawei Technologies Co., Ltd. 2022-2022. All rights reserved.
package config

import (
	"fmt"
	"github.com/stretchr/testify/assert"
	"hwcloudcli/meta"
	"hwcloudcli/util"
	"testing"
)

func TestConfigCmdOutput(t *testing.T) {
	inputMap := meta.InputParams{JsonFilterWithCli: &meta.InputParam{Value: "testKey1", HasParsed: true},
		JsonFilter: &meta.InputParam{Value: "aa.cc", HasParsed: true},
		OutputCols: &meta.InputParam{Value: "testKey2", HasParsed: true},
		OutputNum:  &meta.InputParam{Value: util.FalseStr, HasParsed: true}}
	testMap := map[string]string{"testKey1": "testValue1", "testKey2": "testValue2", "testKey3": "testValue3", "testKey4": "testValue4"}
	jsonStr, err := getJsonByte(testMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	configCmdOutput(inputMap, write, string(jsonStr))
	assert.Empty(t, write.String())

	inputMap = meta.InputParams{JsonFilterWithCli: &meta.InputParam{Value: "testKey2", HasParsed: true},
		JsonFilter: &meta.InputParam{Value: "aa.cc", HasParsed: true}}
	write.Reset()
	configCmdOutput(inputMap, write, string(jsonStr))
	assert.Equal(t, "\"testValue2\"\n", write.String())
	write.Reset()
}

func TestCheckOutputFormatParams(t *testing.T) {
	opi := BuildInitOutputInfo()
	outputValues := map[string]string{
		OutputWithCli: "aa",
	}
	err := CheckOutputFormatParams(outputValues, opi)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_CONFIG_ENUM_UNSUPPORT_ERROR, util.OutputWithCli, util.BracketSliceToString(OutputFormatList))))

	outputValues[OutputWithCli] = util.JsonFormat
	outputValues[OutputRows] = "vpcs"
	err = CheckOutputFormatParams(outputValues, opi)
	assert.Nil(t, err)

	outputValues[OutputRows] = util.NullString
	outputValues[OutputCols] = "id"
	outputValues[JsonFilter] = "vpcs[1]"
	outputValues[OutputNum] = util.FalseStr
	err = CheckOutputFormatParams(outputValues, opi)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessage(util.MSG_NUM_ONLY_IN_TABLE_ERROR)))

	outputValues[OutputCols] = util.NullString
	outputValues[OutputWithCli] = util.TableFormat
	err = CheckOutputFormatParams(outputValues, opi)
	assert.Nil(t, err)

	outputValues[OutputNum] = "aa"
	err = CheckOutputFormatParams(outputValues, opi)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_CONFIG_ENUM_UNSUPPORT_ERROR, opi.TableNumKey, util.BracketSliceToString(BoolValueList))))

	outputValues[OutputWithCli] = util.TsvFormat
	err = CheckOutputFormatParams(outputValues, opi)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessage(util.MSG_NUM_ONLY_IN_TABLE_ERROR)))

	outputValues[OutputNum] = util.TrueStr
	err = CheckOutputFormatParams(outputValues, opi)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessage(util.MSG_NUM_ONLY_IN_TABLE_ERROR)))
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
	assert.Empty(t, rows)

	tableParam[OutputNum] = util.FalseStr
	cols, _ = GetColAndRowValues(tableParam)
	assert.Len(t, cols, 3)
}

func TestCheckAndSetOutputParams(t *testing.T) {
	params := meta.InputParams{}
	opi := BuildInitOutputInfo()
	assert.Nil(t, CheckAndSetOutputParams(opi, params))

	params[Region] = &meta.InputParam{Value: "br-iaas-odin1", HasParsed: true}
	opi = BuildInitOutputInfo()
	assert.Nil(t, CheckAndSetOutputParams(opi, params))

	params[OutputColsWithCli] = &meta.InputParam{Value: util.NullString, HasParsed: true}
	params[OutputRowsWithCli] = &meta.InputParam{Value: "ListAllMyBucketsResult.Buckets.Bucket[0]", HasParsed: true}
	opi = BuildInitOutputInfo()
	util.EqualError(t, CheckAndSetOutputParams(opi, params), fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_PARAM_INVALID_ERROR, OutputColsWithCli)))

	params[OutputColsWithCli].Value = "Name,CreationDate"
	opi = BuildInitOutputInfo()
	assert.Nil(t, CheckAndSetOutputParams(opi, params))

	params[OutputNum] = &meta.InputParam{Value: "test", HasParsed: true}
	opi = BuildInitOutputInfo()
	util.EqualError(t, CheckAndSetOutputParams(opi, params), fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_CONFIG_ENUM_UNSUPPORT_ERROR, opi.TableNumKey, util.BracketSliceToString(BoolValueList))))

	params[OutputNum].Value = util.TrueStr
	opi = BuildInitOutputInfo()
	assert.Nil(t, CheckAndSetOutputParams(opi, params))
	assert.Equal(t, util.TableFormat, opi.OutputFormat)
	assert.Equal(t, params[OutputRowsWithCli].Value, opi.FilterExpression)
	assert.Equal(t, []string{util.TableNum, "Name", "CreationDate"}, opi.Fields)

	params[JsonFilter] = &meta.InputParam{Value: "vpcs[0].id", HasParsed: true}
	opi = BuildInitOutputInfo()
	util.EqualError(t, CheckAndSetOutputParams(opi, params), fmt.Sprint(util.UseError, util.GetMessage(util.MSG_OUTPUT_FORMAT_DUPLICATE_ERROR)))

	delete(params, OutputColsWithCli)
	delete(params, OutputRowsWithCli)
	delete(params, OutputNum)
	opi = BuildInitOutputInfo()
	assert.Nil(t, CheckAndSetOutputParams(opi, params))
	assert.Equal(t, util.RawFormat, opi.OutputFormat)
	assert.Equal(t, params[JsonFilter].Value, opi.FilterExpression)

	params[QueryWithCli] = &meta.InputParam{Value: "vpcs[]", HasParsed: true}
	opi = BuildInitOutputInfo()
	assert.Nil(t, CheckAndSetOutputParams(opi, params))
	assert.Equal(t, util.JsonFormat, opi.QueryOutput.Format)
	assert.Equal(t, params[QueryWithCli].Value, opi.QueryOutput.Query)

	params[OutputWithCli] = &meta.InputParam{Value: "test", HasParsed: true}
	params[OutputColsWithCli] = &meta.InputParam{Value: "vpcs[0].name", HasParsed: true}
	opi = BuildInitOutputInfo()
	util.EqualError(t, CheckAndSetOutputParams(opi, params), fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_CONFIG_ENUM_UNSUPPORT_ERROR, util.OutputWithCli, util.BracketSliceToString(OutputFormatList))))
}
