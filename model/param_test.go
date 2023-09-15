// Copyright (c) Huawei Technologies Co., Ltd. 2022-2023. All rights reserved.
package model

import (
	"fmt"
	"github.com/stretchr/testify/assert"
	"hwcloudcli/config"
	"hwcloudcli/meta"
	"hwcloudcli/util"
	"math"
	"os"
	"path/filepath"
	"sort"
	"testing"
)

func TestCheckHasCliReservedParam(t *testing.T) {
	cliRegionValue := &meta.InputParam{Value: "testA", HasParsed: true}
	regionValue := &meta.InputParam{Value: "testA", HasParsed: true}
	testParams := meta.InputParams{
		config.RegionWithCli: cliRegionValue,
		config.Region:        regionValue,
	}
	checkHasCliReservedParam(testParams, config.Region, regionValue)
	assert.Equal(t, meta.ApiPosParam, regionValue.ParamPosition)

	testProjectValue := &meta.InputParam{Value: "testA", HasParsed: true}
	testParams = meta.InputParams{
		ApiParamProjectId: testProjectValue,
	}
	checkHasCliReservedParam(testParams, ApiParamProjectId, testProjectValue)
	assert.Equal(t, util.NullString, testProjectValue.ParamPosition)
}

func TestCheckIsReservedParam(t *testing.T) {
	cliReservedParam, nonCliReservedParam := CheckIsReservedParam("aa")
	assert.False(t, cliReservedParam)
	assert.False(t, nonCliReservedParam)
	cliReservedParam, nonCliReservedParam = CheckIsReservedParam(config.UserNameWithCli)
	assert.True(t, cliReservedParam)
	assert.False(t, nonCliReservedParam)
	cliReservedParam, nonCliReservedParam = CheckIsReservedParam(config.UserName)
	assert.False(t, cliReservedParam)
	assert.True(t, nonCliReservedParam)
}

func TestTransformParam_TotalMatch(t *testing.T) {
	paramValue := &meta.InputParam{Value: "test1", HasParsed: true}
	ctx := InitializeNewCLIContext()
	err := ctx.transformParam(config.UserNameWithCli, paramValue, true)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Len(t, ctx.AuthParams, 1)
	assert.Equal(t, "test1", ctx.AuthParams[config.UserNameWithCli].Value)

	ctx.Command.Definition = &meta.ApiDefinition{Params: []meta.InnerParam{{ParamName: "test", Required: true, Position: ParamPositionBody, ParamType: string(StringType)}}}
	err = ctx.transformParam("test", paramValue, false)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Len(t, ctx.BodyParams, 1)
	assert.Equal(t, "test1", ctx.BodyParams["test"].Value)

	paramValue.ParamPosition = meta.SysAndApiPosParam
	ctx.Command.Definition.Params = []meta.InnerParam{{ParamName: config.UserName, Required: true, Position: ParamPositionHeader, ParamType: string(StringType)},
		{ParamName: config.XAuthToken, Required: false, Position: ParamPositionHeader, ParamType: string(StringType)},
		{ParamName: config.Mode, Required: false, Position: ParamPositionHeader, ParamType: string(StringType)}}
	err = ctx.transformParam(config.UserName, paramValue, true)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Len(t, ctx.HeaderParams, 1)
	assert.Len(t, ctx.AuthParams, 2)
	assert.Equal(t, "test1", ctx.HeaderParams[config.UserName].Value)

	paramValue.ParamPosition = meta.ApiPosParam
	err = ctx.transformParam(config.XAuthToken, paramValue, true)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Len(t, ctx.HeaderParams, 1)
	assert.Len(t, ctx.AuthParams, 3)
	assert.Equal(t, "test1", ctx.AuthParams[config.XAuthToken].Value)

	paramValue.ParamPosition = util.NullString
	err = ctx.transformParam(config.Mode, paramValue, true)
	util.EqualError(t, err, fmt.Sprint(util.UseError, "EOF"))
	ctx.Command.IsAutoComplete = true
	err = ctx.transformParam(config.Mode, paramValue, true)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Len(t, ctx.Options, 1)
	assert.Equal(t, "test1", ctx.Options[config.Mode].Value)
}

func TestTransformParam_PartialMatch(t *testing.T) {
	paramValue := &meta.InputParam{Value: "test1", HasParsed: true}
	ctx := InitializeNewCLIContext()
	ctx.Command.Definition = &meta.ApiDefinition{Params: []meta.InnerParam{
		{ParamName: "a." + util.ParamObject + ".b", Required: true, Position: ParamPositionBody, ParamType: string(StringType)},
		{ParamName: "a." + util.ParamArray + ".b", Required: true, Position: ParamPositionBody, ParamType: string(StringType)},
		{ParamName: "b." + util.ParamArray + ".b", Required: true, Position: ParamPositionBody, ParamType: string(StringType)},
	}}
	err := ctx.transformParam("a", paramValue, false)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_BODY_PARTIAL_PARAM_VALUE_INVALID_ERROR, "a")))
	paramValue = &meta.InputParam{Value: util.EmptyMap, HasParsed: true}
	err = ctx.transformParam("a", paramValue, false)
	assert.Nil(t, err)
	ctx.BodyParams = meta.InputParams{}
	paramValue = &meta.InputParam{Value: util.EmptyMap, HasParsed: true}
	err = ctx.transformParam("a.1", paramValue, false)
	assert.Nil(t, err)
	paramValue = &meta.InputParam{Value: util.EmptyMap, HasParsed: true}
	err = ctx.transformParam("a.1.b", paramValue, false)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_BODY_PARAM_CONFLICT_ERROR, "a.1.b", "a.1")))
	ctx.BodyParams = meta.InputParams{}
	paramValue = &meta.InputParam{Value: util.EmptyMap, HasParsed: true}
	err = ctx.transformParam("a.1.b", paramValue, false)
	assert.Nil(t, err)
	ctx.BodyParams = meta.InputParams{}
	paramValue = &meta.InputParam{Value: util.EmptyMap, HasParsed: true}
	err = ctx.transformParam("b.[N].b", paramValue, false)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_PARAM_INVALID_ERROR, "b.[N].b")))
	ctx.BodyParams = meta.InputParams{}
	paramValue = &meta.InputParam{Value: util.EmptyMap, HasParsed: true}
	err = ctx.transformParam("c", paramValue, false)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_PARAM_INVALID_ERROR, "c")))
}

func TestTransArrayQueryParam(t *testing.T) {
	innerParam := meta.InnerParam{
		ParamName: "a.b." + util.ParamArray,
		Position:  ParamPositionQuery,
		ParamType: "array<string>",
		MinItems:  0,
		MaxItems:  3,
		Minimum:   math.MinInt64,
		Maximum:   math.MaxInt64,
	}
	err := transArrayQueryParam("a.b.2", "Java", &innerParam)
	assert.Nil(t, err)
	err = transArrayQueryParam("a.b.4", "Java", &innerParam)
	util.EqualError(t, err, util.GetMessageWithThreeParam(util.MSG_PARAM_ITEMS_OUTOFRANGE_ERROR, "a.b.4", "0", "3"))

	innerParam.ParamName = "a.b." + util.ParamArray
	innerParam.ParamType = "array<number>"
	err = transArrayQueryParam("a.b.2", "10.9", &innerParam)
	assert.Nil(t, err)
	err = transArrayQueryParam("a.b.4", "10.9", &innerParam)
	util.EqualError(t, err, util.GetMessageWithThreeParam(util.MSG_PARAM_ITEMS_OUTOFRANGE_ERROR, "a.b.4", "0", "3"))

	innerParam.ParamName = "a." + util.ParamArray
	innerParam.ParamType = "array<integer>"
	err = transArrayQueryParam("a.2", "100", &innerParam)
	assert.Nil(t, err)
	err = transArrayQueryParam("a.2", "test", &innerParam)
	util.EqualError(t, err, util.GetMessageWithTwoParam(util.MSG_PARAM_INVALID_TYPE_VALUE_ERROR, innerParam.ParamType, "a.2"))
	err = transArrayQueryParam("a.4", "100", &innerParam)
	util.EqualError(t, err, util.GetMessageWithThreeParam(util.MSG_PARAM_ITEMS_OUTOFRANGE_ERROR, "a.4", "0", "3"))
}

func TestCheckAndAddSysPlusApiParamToCtx(t *testing.T) {
	ctx := InitializeNewCLIContext()
	param := meta.InnerParam{ParamName: config.UserName, Required: true, ParamType: string(StringType), Position: ParamPositionQuery, Format: meta.PasswordFormat}
	paramValue := &meta.InputParam{Value: "test", HasParsed: true}
	err := ctx.checkAndAddSysPlusApiParamToCtx(config.UserName, paramValue, param)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Len(t, ctx.AuthParams, 1)
	assert.Len(t, ctx.QueryParams, 1)
	assert.True(t, paramValue.IsEncrypt)

	param = meta.InnerParam{ParamName: "param." + util.ParamObject + ".bb", Required: true, ParamType: string(StringType), Position: ParamPositionHeader, EnumValue: []interface{}{"ww", "yy"}}
	paramValue = &meta.InputParam{Value: "test", HasParsed: true}
	err = ctx.checkAndAddSysPlusApiParamToCtx("param.test1.test2", paramValue, param)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_PARAM_INVALID_ENUM_ERROR, "param.test1.test2", "[ww|yy]")))

	param.ParamName = "ww"
	paramValue = &meta.InputParam{Value: "ww", HasParsed: true}
	err = ctx.checkAndAddSysPlusApiParamToCtx("param.test1.test2", paramValue, param)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Len(t, ctx.HeaderParams, 1)
	assert.Len(t, ctx.Options, 1)
}

func TestPutParamToCtxByPosition(t *testing.T) {
	ctx := InitializeNewCLIContext()
	paramKey := "status"
	paramValue := meta.InputParam{Value: "test", HasParsed: true}
	err := ctx.putParamToCtxByPosition(Body, paramKey, &meta.InputParam{Value: util.NullString, HasParsed: true})
	assert.Nil(t, err)
	assert.Equal(t, util.NullString, ctx.BodyParams[paramKey].Value)

	err = ctx.putParamToCtxByPosition(Query, paramKey, &meta.InputParam{Value: util.NullString, HasParsed: true})
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_PARAM_VALUE_IS_EMPTY_ERROR, paramKey)))

	err = ctx.putParamToCtxByPosition(Query, paramKey, &paramValue)
	assert.Nil(t, err)
	assert.Len(t, ctx.QueryParams, 1)
	assert.Equal(t, paramValue.Value, ctx.QueryParams[paramKey].Value)

	err = ctx.putParamToCtxByPosition(option, config.UserName, &paramValue)
	assert.Nil(t, err)
	assert.Len(t, ctx.AuthParams, 1)
	assert.Equal(t, paramValue.Value, ctx.AuthParams[config.UserName].Value)

	err = ctx.putParamToCtxByPosition(option, config.Region, &paramValue)
	assert.Nil(t, err)
	assert.Len(t, ctx.Options, 1)
	assert.Equal(t, paramValue.Value, ctx.Options[config.Region].Value)

	err = ctx.putParamToCtxByPosition(Path, ApiParamProjectId, &paramValue)
	assert.Nil(t, err)
	assert.Len(t, ctx.AuthParams, 2)
	assert.Equal(t, paramValue.Value, ctx.AuthParams[ApiParamProjectId].Value)
	assert.Equal(t, paramValue.Value, ctx.PathParams[ApiParamProjectId].Value)

	err = ctx.putParamToCtxByPosition(Path, paramKey, &paramValue)
	assert.Nil(t, err)
	assert.Len(t, ctx.PathParams, 2)
	assert.Equal(t, paramValue.Value, ctx.PathParams[paramKey].Value)

	err = ctx.putParamToCtxByPosition(Header, config.Lang, &paramValue)
	assert.Nil(t, err)
	assert.Len(t, ctx.HeaderParams, 1)
	assert.Equal(t, paramValue.Value, ctx.HeaderParams[config.Lang].Value)

	err = ctx.putParamToCtxByPosition(cookie, paramKey, &paramValue)
	assert.Nil(t, err)
	assert.Len(t, ctx.CookieParams, 1)
	assert.Equal(t, paramValue.Value, ctx.CookieParams[paramKey].Value)

	err = ctx.putParamToCtxByPosition(formData, paramKey, &paramValue)
	assert.Nil(t, err)
	assert.Len(t, ctx.FormData, 1)
	assert.Equal(t, paramValue.Value, ctx.FormData[paramKey].Value)

	err = ctx.putParamToCtxByPosition("test", paramKey, &paramValue)
	util.EqualError(t, err, fmt.Sprint(util.CliError, util.GetMessageWithTwoParam(util.MSG_PARAM_INVALID_POSITION_ERROR, paramKey, "test")))
}

func TestIsAuthParamWithCli(t *testing.T) {
	sysParam := isAuthParamWithCli("aa")
	assert.False(t, sysParam)
	sysParam = isAuthParamWithCli(config.UserName)
	assert.True(t, sysParam)
	sysParam = isAuthParamWithCli(config.UserNameWithCli)
	assert.True(t, sysParam)
	sysParam = isAuthParamWithCli(config.Mode)
	assert.False(t, sysParam)
}

func TestCheckSingleAuthParamGroup(t *testing.T) {
	ctx := &Context{}
	assert.Nil(t, ctx.checkSingleAuthParamGroup())

	ctx.AuthParams = meta.InputParams{config.XAuthTokenWithCli: &meta.InputParam{Value: "token", HasParsed: true}}
	assert.Nil(t, ctx.checkSingleAuthParamGroup())

	ctx.AuthParams = meta.InputParams{
		config.XAuthToken: &meta.InputParam{Value: "testToken", HasParsed: true},
		config.UserName:   &meta.InputParam{Value: "testName", HasParsed: true},
		config.Password:   &meta.InputParam{Value: "testPassword", HasParsed: true},
		config.Domain:     &meta.InputParam{Value: "testDomain", HasParsed: true},
		config.AccessKey:  &meta.InputParam{Value: "testAK", HasParsed: true},
	}
	err := ctx.checkSingleAuthParamGroup()
	util.EqualError(t, err, util.GetMessageWithOneParam(util.MSG_MORE_THAN_ONE_AUTH_TYPE_ERROR,
		aKSKAuthMode+util.VerticalLine+accountAuthMode+util.VerticalLine+tokenAuthMode))

	ctx.AuthParams = meta.InputParams{
		config.XAuthToken:        &meta.InputParam{Value: "testToken", HasParsed: true},
		config.XAuthTokenWithCli: &meta.InputParam{Value: "testTokenWithCli", HasParsed: true},
		config.AccessKey:         &meta.InputParam{Value: "testAK", HasParsed: true},
		config.SecretKeyWithCli:  &meta.InputParam{Value: "testSK", HasParsed: true},
	}
	err = ctx.checkSingleAuthParamGroup()
	util.EqualError(t, err, util.GetMessageWithOneParam(util.MSG_MORE_THAN_ONE_AUTH_TYPE_ERROR, aKSKAuthMode+util.VerticalLine+tokenAuthMode))
}

func TestGetInputJsonFile(t *testing.T) {
	ctx := InitializeNewCLIContext()
	err := ctx.getInputJsonFile()
	assert.Nil(t, err)

	ctx.Command.JsonInputInfo = &JsonInputInfo{JsonKey: config.JsonInputWithCli, JsonValue: "test.txt", JsonContent: &JsonInputMap{}}
	err = ctx.getInputJsonFile()
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_INCORRECT_FILE_TYPE_ERROR, ctx.Command.JsonInputInfo.JsonKey, meta.JsonSuffix)))

	filePath := filepath.Join(meta.RootPath, "test.json")
	ctx.Command.JsonInputInfo.JsonValue = filePath
	err = ctx.getInputJsonFile()
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_READ_PARAM_FILE_ERROR, config.JsonInputWithCli, util.GetMessage(util.MSG_PARAM_FILE_CANNOT_FIND_ERROR))))

	err = os.MkdirAll(filePath, 0600)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	err = ctx.getInputJsonFile()
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_READ_PARAM_FILE_ERROR, config.JsonInputWithCli, util.GetMessage(util.MSG_PARAM_FILE_CANNOT_FIND_ERROR))))
	util.RemovePath(filePath)

	err = os.WriteFile(filePath, []byte("test"), 0600)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	defer util.RemovePath(filePath)
	err = ctx.getInputJsonFile()
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_JSONINPUT_FILE_PARSE_ERROR, ctx.Command.JsonInputInfo.JsonKey)))

	err = os.WriteFile(filePath, []byte(util.EmptyMap), 0600)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	err = ctx.getInputJsonFile()
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_PARAM_JSONINPUT_FORMAT_ERROR, ctx.Command.JsonInputInfo.JsonKey, util.GetSupportUrl(util.JsonInputSupport))))

	content := `{"formData":{"image_file":"images(1).jpg","attributes":"0,1,2,3"}}`
	err = os.WriteFile(filePath, []byte(content), 0600)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	err = ctx.getInputJsonFile()
	assert.Nil(t, err)
}

func TestTransformInputParams(t *testing.T) {
	ctx, err := prepareContextTest(&config.Profile{})
	assert.Nil(t, err)
	if err != nil {
		return
	}
	ctx.InputParams = meta.InputParams{util.ParamPrefix + util.Debug: &meta.InputParam{Value: util.NullString, HasParsed: true},
		config.ModeWithCli: &meta.InputParam{Value: aKSKAuthMode, HasParsed: true}}
	err = ctx.TransformInputParams()
	assert.Nil(t, err)
	ctx.InputParams[config.ModeWithCli] = &meta.InputParam{Value: "custom.aa", HasParsed: true}
	err = ctx.TransformInputParams()
	assert.Nil(t, err)
	ctx.InputParams["test"] = &meta.InputParam{Value: aKSKAuthMode, HasParsed: true}
	err = ctx.TransformInputParams()
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_PARAM_INVALID_ERROR, "test")))
}

func TestIsParamMatch_Partial(t *testing.T) {
	apiParam := meta.InnerParam{ParamName: "aa", Position: ParamPositionBody}
	matchType := GetMatchType(apiParam, "bb")
	assert.Equal(t, meta.NotMatched, matchType)
	apiParam.ParamName = "bb.cc"
	matchType = GetMatchType(apiParam, "bb")
	assert.Equal(t, meta.PartialMatched, matchType)
	apiParam.Position = ParamPositionHeader
	matchType = GetMatchType(apiParam, "bb")
	assert.Equal(t, meta.NotMatched, matchType)
}

func TestIsParamMatch_Total(t *testing.T) {
	apiParam := meta.InnerParam{ParamName: util.ParamObject, Position: ParamPositionBody}
	matchType := GetMatchType(apiParam, "bb")
	assert.Equal(t, meta.TotalMatched, matchType)
	apiParam.ParamName = "aa." + util.ParamArray + util.Separator + util.ParamObject + ".bb"
	matchType = GetMatchType(apiParam, "aa.1.aa.bb")
	assert.Equal(t, meta.TotalMatched, matchType)
	apiParam.ParamName = "aa." + util.ParamArray + ".aa.bb"
	matchType = GetMatchType(apiParam, "aa."+util.ParamArray+".cc.bb")
	assert.Equal(t, meta.NotMatched, matchType)

	apiParam.ParamName = "paths." + util.ParamObject + util.Separator + util.ParamObject + ".operationId"
	matchType = GetMatchType(apiParam, "paths.test1.test2.operationId")
	assert.Equal(t, meta.TotalMatched, matchType)
	matchType = GetMatchType(apiParam, "paths.test1.operationId")
	assert.Equal(t, meta.PartialMatched, matchType)
	apiParam.ParamName = "paths." + util.ParamObject + ".operationId." + util.ParamObject
	matchType = GetMatchType(apiParam, "paths.test1.test2.operationId")
	assert.Equal(t, meta.NotMatched, matchType)
	apiParam.ParamName = "paths." + util.ParamObject + util.Separator + util.ParamObject + ".operationId." + util.ParamArray
	matchType = GetMatchType(apiParam, "paths.test1.name.operationId.1")
	assert.Equal(t, meta.TotalMatched, matchType)
}

func TestIsConflict(t *testing.T) {
	assert.True(t, isConflict("test1", "test1.test2"))
	assert.False(t, isConflict("test1", "test1test2"))
	assert.False(t, isConflict("test1test2", "test1"))
	assert.True(t, isConflict("test1", "test1"))
}

func TestGetMinValue(t *testing.T) {
	result := getMinValue(1, 2)
	assert.Equal(t, 1, result)

	result = getMinValue(2, 1)
	assert.Equal(t, 1, result)

	result = getMinValue(2, 2)
	assert.Equal(t, 2, result)
}

func TestUserParamSliceLess(t *testing.T) {
	testParamCmd := ParamNames{
		"--mapping.rules.1.local.1.param.name",
		"--mapping.rules.1.local.2.param.name",
		"--mapping.rules.1.remote.1.type",
		"--test.rules.1.local.3.param.name",
		"--21.rules.1.local.5.param.name",
		"--21.rules.1.local.5.param.name",
		"--22.rules.1.local1.4.param.name",
		"--mapping1.rules.1.local.7.param.name",
		"--mapping.rules.1.remote.8.param.name",
		"--mapping.rules.2.local.6.param.name",
		"--mapping.rules.1.local.14.param.name",
		"--mapping.rules.3.local.12.param.1",
		"--mapping.rules.3.local.12.param.1.1",
		"--mapping.rules.3.local.12.param.22"}

	expected := ParamNames{
		"--21.rules.1.local.5.param.name",
		"--21.rules.1.local.5.param.name",
		"--22.rules.1.local1.4.param.name",
		"--mapping.rules.1.local.1.param.name",
		"--mapping.rules.1.local.2.param.name",
		"--mapping.rules.1.local.14.param.name",
		"--mapping.rules.1.remote.1.type",
		"--mapping.rules.1.remote.8.param.name",
		"--mapping.rules.2.local.6.param.name",
		"--mapping.rules.3.local.12.param.1",
		"--mapping.rules.3.local.12.param.1.1",
		"--mapping.rules.3.local.12.param.22",
		"--mapping1.rules.1.local.7.param.name",
		"--test.rules.1.local.3.param.name"}
	result := testParamCmd.Len()
	assert.Equal(t, 14, result)
	flag := testParamCmd.Less(2, 3)
	assert.True(t, flag)
	sort.Sort(testParamCmd)
	assert.Equal(t, expected, testParamCmd)
}

func TestGetLastParamName(t *testing.T) {
	last := GetLastParam("a.2.b", "a.3")
	assert.Equal(t, "a.3", last)
	last = GetLastParam("a.2.b", util.NullString)
	assert.Equal(t, "a.2.b", last)
	last = GetLastParam(util.NullString, util.NullString)
	assert.Equal(t, util.NullString, last)
}

func TestIsBlankValue(t *testing.T) {
	assert.False(t, isBlankValue(util.NullString))
	assert.True(t, isBlankValue(util.EmptyMap))
}
