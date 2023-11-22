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
	inputMap := common.InputParams{JsonFilterParam: &common.InputParam{Value: "testKey1", HasParsed: true},
		JsonFilterOldParam: &common.InputParam{Value: "aa.cc", HasParsed: true},
		OutputColsOldParam: &common.InputParam{Value: "testKey2", HasParsed: true},
		OutputNumOldParam:  &common.InputParam{Value: util.FalseStr, HasParsed: true}}
	testMap := map[string]string{"testKey1": "testValue1", "testKey2": "testValue2", "testKey3": "testValue3", "testKey4": "testValue4"}
	jsonStr, err := util.ConvertMapToJsonStr(testMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	configCmdOutput(inputMap, write, jsonStr)
	assert.Equal(t, util.NullString, write.String())

	inputMap = common.InputParams{JsonFilterParam: &common.InputParam{Value: "testKey2", HasParsed: true},
		JsonFilterOldParam: &common.InputParam{Value: "aa.cc", HasParsed: true}}
	write.Reset()
	configCmdOutput(inputMap, write, string(jsonStr))
	assert.Equal(t, "\"testValue2\"\n", write.String())
	write.Reset()
}

func TestCheckOutputFormatParams(t *testing.T) {
	opi := BuildInitOutputInfo()
	outputValues := map[string]string{
		OutputParam: "aa",
	}
	err := CheckOutputFormatParams(outputValues, opi)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_CONFIG_ENUM_UNSUPPORT_ERROR,
		OutputParam, util.BracketJoined(GetOutputFormatList()))))

	outputValues[OutputParam] = util.JsonFormat
	outputValues[OutputRowsOldParam] = "vpcs"
	err = CheckOutputFormatParams(outputValues, opi)
	assert.Nil(t, err)

	outputValues[OutputRowsOldParam] = util.NullString
	outputValues[OutputColsOldParam] = "id"
	outputValues[JsonFilterOldParam] = "vpcs[1]"
	outputValues[OutputNumOldParam] = util.FalseStr
	err = CheckOutputFormatParams(outputValues, opi)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessage(util.MSG_NUM_ONLY_IN_TABLE_ERROR)))

	outputValues[OutputColsOldParam] = util.NullString
	outputValues[OutputParam] = util.TableFormat
	err = CheckOutputFormatParams(outputValues, opi)
	assert.Nil(t, err)

	outputValues[OutputNumOldParam] = "aa"
	err = CheckOutputFormatParams(outputValues, opi)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_CONFIG_ENUM_UNSUPPORT_ERROR,
		opi.TableNumKey, util.BracketJoined(BoolValueList))))

	outputValues[OutputParam] = util.TsvFormat
	err = CheckOutputFormatParams(outputValues, opi)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessage(util.MSG_NUM_ONLY_IN_TABLE_ERROR)))

	outputValues[OutputNumOldParam] = util.TrueStr
	err = CheckOutputFormatParams(outputValues, opi)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessage(util.MSG_NUM_ONLY_IN_TABLE_ERROR)))
}

func TestGetColAndRowValues(t *testing.T) {
	tableParam := map[string]string{OutputRowsOldParam: "vpcs[0:2"}
	cols, rows := GetColAndRowValues(tableParam)
	assert.Len(t, cols, 1)
	assert.Equal(t, "vpcs[0:2", rows)

	tableParam[OutputRowsOldParam] = "vpcs[0].routes"
	tableParam[OutputColsOldParam] = "destination,nexthop"
	cols, rows = GetColAndRowValues(tableParam)
	assert.Len(t, cols, 3)
	assert.Equal(t, "vpcs[0].routes", rows)

	tableParam[OutputRowsOldParam] = util.NullString
	tableParam[OutputColsOldParam] = "name,mode,projectId"
	cols, rows = GetColAndRowValues(tableParam)
	assert.Len(t, cols, 4)
	assert.Equal(t, util.NullString, rows)

	tableParam[OutputNumOldParam] = util.FalseStr
	cols, _ = GetColAndRowValues(tableParam)
	assert.Len(t, cols, 3)
}

func TestCheckAndSetOutputParams(t *testing.T) {
	params := common.InputParams{}
	opi := BuildInitOutputInfo()
	assert.Nil(t, CheckAndSetOutputParams(opi, params))

	params[RegionOldParam] = &common.InputParam{Value: "br-iaas-odin1", HasParsed: true}
	opi = BuildInitOutputInfo()
	assert.Nil(t, CheckAndSetOutputParams(opi, params))

	params[OutputColsParam] = &common.InputParam{Value: util.NullString, HasParsed: true}
	params[OutputRowsParam] = &common.InputParam{Value: "ListAllMyBucketsResult.Buckets.Bucket[0]", HasParsed: true}
	opi = BuildInitOutputInfo()
	util.EqualError(t, CheckAndSetOutputParams(opi, params), fmt.Sprint(util.UseError, util.GetMessageWithOneParam(
		util.MSG_PARAM_INVALID_ERROR, OutputColsParam)))

	params[OutputColsParam].Value = "Name,CreationDate"
	opi = BuildInitOutputInfo()
	assert.Nil(t, CheckAndSetOutputParams(opi, params))

	params[OutputNumOldParam] = &common.InputParam{Value: "test", HasParsed: true}
	opi = BuildInitOutputInfo()
	util.EqualError(t, CheckAndSetOutputParams(opi, params), fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(
		util.MSG_CONFIG_ENUM_UNSUPPORT_ERROR, opi.TableNumKey, util.BracketJoined(BoolValueList))))

	params[OutputNumOldParam].Value = util.TrueStr
	opi = BuildInitOutputInfo()
	assert.Nil(t, CheckAndSetOutputParams(opi, params))
	assert.Equal(t, util.TableFormat, opi.OutputFormat)
	assert.Equal(t, params[OutputRowsParam].Value, opi.FilterExpression)
	assert.Equal(t, []string{util.TableNum, "Name", "CreationDate"}, opi.Fields)

	params[JsonFilterOldParam] = &common.InputParam{Value: "vpcs[0].id", HasParsed: true}
	opi = BuildInitOutputInfo()
	util.EqualError(t, CheckAndSetOutputParams(opi, params), fmt.Sprint(util.UseError, util.GetMessage(util.MSG_OUTPUT_FORMAT_DUPLICATE_ERROR)))

	delete(params, OutputColsParam)
	delete(params, OutputRowsParam)
	delete(params, OutputNumOldParam)
	opi = BuildInitOutputInfo()
	assert.Nil(t, CheckAndSetOutputParams(opi, params))
	assert.Equal(t, util.RawFormat, opi.OutputFormat)
	assert.Equal(t, params[JsonFilterOldParam].Value, opi.FilterExpression)

	params[util.QueryParam] = &common.InputParam{Value: "vpcs[]", HasParsed: true}
	opi = BuildInitOutputInfo()
	assert.Nil(t, CheckAndSetOutputParams(opi, params))
	assert.Equal(t, util.JsonFormat, opi.QueryOutput.Format)
	assert.Equal(t, params[util.QueryParam].Value, opi.QueryOutput.Query)

	params[OutputParam] = &common.InputParam{Value: "test", HasParsed: true}
	params[OutputColsParam] = &common.InputParam{Value: "vpcs[0].name", HasParsed: true}
	opi = BuildInitOutputInfo()
	util.EqualError(t, CheckAndSetOutputParams(opi, params), fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(
		util.MSG_CONFIG_ENUM_UNSUPPORT_ERROR, OutputParam, util.BracketJoined(GetOutputFormatList()))))
}
