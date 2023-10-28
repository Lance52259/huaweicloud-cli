// Copyright (c) Huawei Technologies Co., Ltd. 2022-2023. All rights reserved.
package config

import (
	"fmt"
	"github.com/stretchr/testify/assert"
	"hwcloudcli/common"
	"hwcloudcli/util"
	"testing"
)

func TestConfigCmdOutput(t *testing.T) {
	inputMap := common.InputParams{JsonFilterWithCli: &common.InputParam{Value: "testKey1", HasParsed: true},
		JsonFilter: &common.InputParam{Value: "aa.cc", HasParsed: true},
		OutputCols: &common.InputParam{Value: "testKey2", HasParsed: true},
		OutputNum:  &common.InputParam{Value: util.FalseStr, HasParsed: true}}
	testMap := map[string]string{"testKey1": "testValue1", "testKey2": "testValue2", "testKey3": "testValue3", "testKey4": "testValue4"}
	jsonStr, err := util.ConvertMapToJsonStr(testMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	configCmdOutput(inputMap, write, jsonStr)
	assert.Equal(t, util.NullString, write.String())

	inputMap = common.InputParams{JsonFilterWithCli: &common.InputParam{Value: "testKey2", HasParsed: true},
		JsonFilter: &common.InputParam{Value: "aa.cc", HasParsed: true}}
	write.Reset()
	configCmdOutput(inputMap, write, string(jsonStr))
	assert.Equal(t, "\"testValue2\"\n", write.String())
	write.Reset()
}

func TestCheckOutputFormatParams(t *testing.T) {
	opi := BuildInitOutputInfo()
	outputValues := map[string]string{
		Output: "aa",
	}
	err := CheckOutputFormatParams(outputValues, opi)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_CONFIG_ENUM_UNSUPPORT_ERROR,
		Output, util.BracketJoined(GetOutputFormatList()))))

	outputValues[Output] = util.JsonFormat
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
	outputValues[Output] = util.TableFormat
	err = CheckOutputFormatParams(outputValues, opi)
	assert.Nil(t, err)

	outputValues[OutputNum] = "aa"
	err = CheckOutputFormatParams(outputValues, opi)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_CONFIG_ENUM_UNSUPPORT_ERROR,
		opi.TableNumKey, util.BracketJoined(BoolValueList))))

	outputValues[Output] = util.TsvFormat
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
	assert.Equal(t, util.NullString, rows)

	tableParam[OutputNum] = util.FalseStr
	cols, _ = GetColAndRowValues(tableParam)
	assert.Len(t, cols, 3)
}

func TestCheckAndSetOutputParams(t *testing.T) {
	params := common.InputParams{}
	opi := BuildInitOutputInfo()
	assert.Nil(t, CheckAndSetOutputParams(opi, params))

	params[Region] = &common.InputParam{Value: "br-iaas-odin1", HasParsed: true}
	opi = BuildInitOutputInfo()
	assert.Nil(t, CheckAndSetOutputParams(opi, params))

	params[OutputColsWithCli] = &common.InputParam{Value: util.NullString, HasParsed: true}
	params[OutputRowsWithCli] = &common.InputParam{Value: "ListAllMyBucketsResult.Buckets.Bucket[0]", HasParsed: true}
	opi = BuildInitOutputInfo()
	util.EqualError(t, CheckAndSetOutputParams(opi, params), fmt.Sprint(util.UseError, util.GetMessageWithOneParam(
		util.MSG_PARAM_INVALID_ERROR, OutputColsWithCli)))

	params[OutputColsWithCli].Value = "Name,CreationDate"
	opi = BuildInitOutputInfo()
	assert.Nil(t, CheckAndSetOutputParams(opi, params))

	params[OutputNum] = &common.InputParam{Value: "test", HasParsed: true}
	opi = BuildInitOutputInfo()
	util.EqualError(t, CheckAndSetOutputParams(opi, params), fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(
		util.MSG_CONFIG_ENUM_UNSUPPORT_ERROR, opi.TableNumKey, util.BracketJoined(BoolValueList))))

	params[OutputNum].Value = util.TrueStr
	opi = BuildInitOutputInfo()
	assert.Nil(t, CheckAndSetOutputParams(opi, params))
	assert.Equal(t, util.TableFormat, opi.OutputFormat)
	assert.Equal(t, params[OutputRowsWithCli].Value, opi.FilterExpression)
	assert.Equal(t, []string{util.TableNum, "Name", "CreationDate"}, opi.Fields)

	params[JsonFilter] = &common.InputParam{Value: "vpcs[0].id", HasParsed: true}
	opi = BuildInitOutputInfo()
	util.EqualError(t, CheckAndSetOutputParams(opi, params), fmt.Sprint(util.UseError, util.GetMessage(util.MSG_OUTPUT_FORMAT_DUPLICATE_ERROR)))

	delete(params, OutputColsWithCli)
	delete(params, OutputRowsWithCli)
	delete(params, OutputNum)
	opi = BuildInitOutputInfo()
	assert.Nil(t, CheckAndSetOutputParams(opi, params))
	assert.Equal(t, util.RawFormat, opi.OutputFormat)
	assert.Equal(t, params[JsonFilter].Value, opi.FilterExpression)

	params[util.Query] = &common.InputParam{Value: "vpcs[]", HasParsed: true}
	opi = BuildInitOutputInfo()
	assert.Nil(t, CheckAndSetOutputParams(opi, params))
	assert.Equal(t, util.JsonFormat, opi.QueryOutput.Format)
	assert.Equal(t, params[util.Query].Value, opi.QueryOutput.Query)

	params[Output] = &common.InputParam{Value: "test", HasParsed: true}
	params[OutputColsWithCli] = &common.InputParam{Value: "vpcs[0].name", HasParsed: true}
	opi = BuildInitOutputInfo()
	util.EqualError(t, CheckAndSetOutputParams(opi, params), fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(
		util.MSG_CONFIG_ENUM_UNSUPPORT_ERROR, Output, util.BracketJoined(GetOutputFormatList()))))
}
