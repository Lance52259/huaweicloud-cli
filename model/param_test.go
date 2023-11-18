// Copyright (c) Huawei Technologies Co., Ltd. 2022-2023. All rights reserved.
package model

import (
	"fmt"
	"github.com/stretchr/testify/assert"
	"hwcloudcli/common"
	"hwcloudcli/config"
	"hwcloudcli/util"
	"math"
	"sort"
	"testing"
)

func TestCheckHasCliReservedParam(t *testing.T) {
	cliRegionValue := &common.InputParam{Value: "testA", HasParsed: true}
	regionValue := &common.InputParam{Value: "testA", HasParsed: true}
	testParams := common.InputParams{
		config.RegionParam:    cliRegionValue,
		config.RegionOldParam: regionValue,
	}
	checkHasCliReservedParam(testParams, config.RegionOldParam, regionValue)
	assert.Equal(t, common.ApiPosParam, regionValue.ParamPosition)

	testProjectValue := &common.InputParam{Value: "testA", HasParsed: true}
	testParams = common.InputParams{
		ApiParamProjectId: testProjectValue,
	}
	checkHasCliReservedParam(testParams, ApiParamProjectId, testProjectValue)
	assert.Equal(t, util.NullString, testProjectValue.ParamPosition)
}

func TestCheckIsReservedParam(t *testing.T) {
	cliReservedParam, nonCliReservedParam := CheckIsReservedParam("aa")
	assert.False(t, cliReservedParam)
	assert.False(t, nonCliReservedParam)
	cliReservedParam, nonCliReservedParam = CheckIsReservedParam(config.UserNameParam)
	assert.True(t, cliReservedParam)
	assert.False(t, nonCliReservedParam)
	cliReservedParam, nonCliReservedParam = CheckIsReservedParam(config.UserNameOldParam)
	assert.False(t, cliReservedParam)
	assert.True(t, nonCliReservedParam)
}

func TestTransformParam_TotalMatch(t *testing.T) {
	paramValue := &common.InputParam{Value: "test1", HasParsed: true}
	ctx := NewContext()
	err := ctx.transformParam(config.UserNameParam, paramValue, true)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Len(t, ctx.AuthParams, 1)
	assert.Equal(t, "test1", ctx.AuthParams[config.UserNameParam].Value)

	ctx.Command.Params = []common.InnerParam{{Name: []string{"test"}, Required: true, Position: ParamPositionBody, ParamType: string(StringType)}}
	err = ctx.transformParam("test", paramValue, false)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Len(t, ctx.BodyParams, 1)
	assert.Equal(t, "test1", ctx.BodyParams["test"].Value)

	paramValue.ParamPosition = common.SysAndApiPosParam
	ctx.Command.Params = []common.InnerParam{{Name: []string{config.UserNameOldParam}, Required: true, Position: ParamPositionHeader, ParamType: string(StringType)},
		{Name: []string{config.XAuthTokenOldParam}, Required: false, Position: ParamPositionHeader, ParamType: string(StringType)},
		{Name: []string{config.ModeOldParam}, Required: false, Position: ParamPositionHeader, ParamType: string(StringType)}}
	err = ctx.transformParam(config.UserNameOldParam, paramValue, true)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Len(t, ctx.HeaderParams, 1)
	assert.Len(t, ctx.AuthParams, 2)
	assert.Equal(t, "test1", ctx.HeaderParams[config.UserNameOldParam].Value)

	paramValue.ParamPosition = common.ApiPosParam
	err = ctx.transformParam(config.XAuthTokenOldParam, paramValue, true)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Len(t, ctx.HeaderParams, 1)
	assert.Len(t, ctx.AuthParams, 3)
	assert.Equal(t, "test1", ctx.AuthParams[config.XAuthTokenOldParam].Value)

	paramValue.ParamPosition = util.NullString
	err = ctx.transformParam(config.ModeOldParam, paramValue, true)
	util.EqualError(t, err, fmt.Sprint(util.UseError, "EOF"))
	ctx.Command.SetAutoComplete(true)
	err = ctx.transformParam(config.ModeOldParam, paramValue, true)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Len(t, ctx.Options, 1)
	assert.Equal(t, "test1", ctx.Options[config.ModeOldParam].Value)
}

func TestTransformParam_PartialMatch(t *testing.T) {
	paramValue := &common.InputParam{Value: "test1", HasParsed: true}
	ctx := NewContext()
	ctx.Command.Params = []common.InnerParam{
		{Name: []string{"a", util.ParamObject, "b"}, Required: true, Position: ParamPositionBody, ParamType: string(StringType)},
		{Name: []string{"a", util.ParamArray, "b"}, Required: true, Position: ParamPositionBody, ParamType: string(StringType)},
		{Name: []string{"b", util.ParamArray, "b"}, Required: true, Position: ParamPositionBody, ParamType: string(StringType)}}
	err := ctx.transformParam("a", paramValue, false)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_BODY_PARTIAL_PARAM_VALUE_INVALID_ERROR, "a")))
	paramValue = &common.InputParam{Value: util.EmptyMap, HasParsed: true}
	err = ctx.transformParam("a", paramValue, false)
	assert.Nil(t, err)
	ctx.BodyParams = common.InputParams{}
	paramValue = &common.InputParam{Value: util.EmptyMap, HasParsed: true}
	err = ctx.transformParam("a.1", paramValue, false)
	assert.Nil(t, err)
	paramValue = &common.InputParam{Value: util.EmptyMap, HasParsed: true}
	err = ctx.transformParam("a.1.b", paramValue, false)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_BODY_PARAM_CONFLICT_ERROR, "a.1.b", "a.1")))
	ctx.BodyParams = common.InputParams{}
	paramValue = &common.InputParam{Value: util.EmptyMap, HasParsed: true}
	err = ctx.transformParam("a.1.b", paramValue, false)
	assert.Nil(t, err)
	ctx.BodyParams = common.InputParams{}
	paramValue = &common.InputParam{Value: util.EmptyMap, HasParsed: true}
	err = ctx.transformParam("b.[N].b", paramValue, false)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_PARAM_INVALID_ERROR, "b.[N].b")))
	ctx.BodyParams = common.InputParams{}
	paramValue = &common.InputParam{Value: util.EmptyMap, HasParsed: true}
	err = ctx.transformParam("c", paramValue, false)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_PARAM_INVALID_ERROR, "c")))
}

func TestTransArrayQueryParam(t *testing.T) {
	innerParam := common.InnerParam{
		Name:      []string{"a", "b", util.ParamArray},
		Position:  ParamPositionQuery,
		ParamType: string(ArrayStringType),
		MinItems:  0,
		MaxItems:  3,
		Minimum:   math.MinInt64,
		Maximum:   math.MaxInt64,
	}
	err := transArrayQueryParam("a.b.2", "Java", &innerParam)
	assert.Nil(t, err)
	err = transArrayQueryParam("a.b.4", "Java", &innerParam)
	util.EqualError(t, err, util.GetMessageWithThreeParam(util.MSG_PARAM_ITEMS_OUTOFRANGE_ERROR, "a.b.4", "0", "3"))

	innerParam.Name = []string{"a", "b", util.ParamArray}
	innerParam.ParamType = "array<number>"
	err = transArrayQueryParam("a.b.2", "10.9", &innerParam)
	assert.Nil(t, err)
	err = transArrayQueryParam("a.b.4", "10.9", &innerParam)
	util.EqualError(t, err, util.GetMessageWithThreeParam(util.MSG_PARAM_ITEMS_OUTOFRANGE_ERROR, "a.b.4", "0", "3"))

	innerParam.Name = []string{"a", util.ParamArray}
	innerParam.ParamType = "array<integer>"
	err = transArrayQueryParam("a.2", "100", &innerParam)
	assert.Nil(t, err)
	err = transArrayQueryParam("a.2", "test", &innerParam)
	util.EqualError(t, err, util.GetMessageWithTwoParam(util.MSG_PARAM_INVALID_TYPE_VALUE_ERROR, innerParam.ParamType, "a.2"))
	err = transArrayQueryParam("a.4", "100", &innerParam)
	util.EqualError(t, err, util.GetMessageWithThreeParam(util.MSG_PARAM_ITEMS_OUTOFRANGE_ERROR, "a.4", "0", "3"))
}

func TestCheckAndAddSysPlusApiParamToCtx(t *testing.T) {
	ctx := NewContext()
	param := common.InnerParam{Name: []string{config.UserNameOldParam}, Required: true, ParamType: string(StringType), Position: ParamPositionQuery, Format: common.PasswordFormat}
	paramValue := &common.InputParam{Value: "test", HasParsed: true}
	err := ctx.checkAndAddSysPlusApiParamToCtx(config.UserNameOldParam, paramValue, param)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Len(t, ctx.AuthParams, 1)
	assert.Len(t, ctx.QueryParams, 1)
	assert.True(t, paramValue.IsEncrypt)

	param = common.InnerParam{Name: []string{"param", util.ParamObject, "bb"}, Required: true, ParamType: string(StringType), Position: ParamPositionHeader, EnumValue: []interface{}{"ww", "yy"}}
	paramValue = &common.InputParam{Value: "test", HasParsed: true}
	err = ctx.checkAndAddSysPlusApiParamToCtx("param.test1.test2", paramValue, param)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_PARAM_INVALID_ENUM_ERROR, "param.test1.test2", "[ww|yy]")))

	param.Name = []string{"ww"}
	paramValue = &common.InputParam{Value: "ww", HasParsed: true}
	err = ctx.checkAndAddSysPlusApiParamToCtx("param.test1.test2", paramValue, param)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Len(t, ctx.HeaderParams, 1)
	assert.Len(t, ctx.Options, 1)
}

func TestPutParamToCtxByPosition(t *testing.T) {
	ctx := NewContext()
	paramKey := "status"
	paramValue := common.InputParam{Value: "test", HasParsed: true}
	err := ctx.putParamToCtxByPosition(Body, paramKey, &common.InputParam{Value: util.NullString, HasParsed: true})
	assert.Nil(t, err)
	assert.Equal(t, util.NullString, ctx.BodyParams[paramKey].Value)

	err = ctx.putParamToCtxByPosition(Query, paramKey, &common.InputParam{Value: util.NullString, HasParsed: true})
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_PARAM_VALUE_IS_EMPTY_ERROR, paramKey)))

	err = ctx.putParamToCtxByPosition(Query, paramKey, &paramValue)
	assert.Nil(t, err)
	assert.Len(t, ctx.QueryParams, 1)
	assert.Equal(t, paramValue.Value, ctx.QueryParams[paramKey].Value)

	err = ctx.putParamToCtxByPosition(option, config.UserNameOldParam, &paramValue)
	assert.Nil(t, err)
	assert.Len(t, ctx.AuthParams, 1)
	assert.Equal(t, paramValue.Value, ctx.AuthParams[config.UserNameOldParam].Value)

	err = ctx.putParamToCtxByPosition(option, config.RegionOldParam, &paramValue)
	assert.Nil(t, err)
	assert.Len(t, ctx.Options, 1)
	assert.Equal(t, paramValue.Value, ctx.Options[config.RegionOldParam].Value)

	err = ctx.putParamToCtxByPosition(Path, ApiParamProjectId, &paramValue)
	assert.Nil(t, err)
	assert.Len(t, ctx.AuthParams, 2)
	assert.Equal(t, paramValue.Value, ctx.AuthParams[ApiParamProjectId].Value)
	assert.Equal(t, paramValue.Value, ctx.PathParams[ApiParamProjectId].Value)

	err = ctx.putParamToCtxByPosition(Path, paramKey, &paramValue)
	assert.Nil(t, err)
	assert.Len(t, ctx.PathParams, 2)
	assert.Equal(t, paramValue.Value, ctx.PathParams[paramKey].Value)

	err = ctx.putParamToCtxByPosition(Header, config.LangOldParam, &paramValue)
	assert.Nil(t, err)
	assert.Len(t, ctx.HeaderParams, 1)
	assert.Equal(t, paramValue.Value, ctx.HeaderParams[config.LangOldParam].Value)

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
	sysParam = isAuthParamWithCli(config.UserNameOldParam)
	assert.True(t, sysParam)
	sysParam = isAuthParamWithCli(config.UserNameParam)
	assert.True(t, sysParam)
	sysParam = isAuthParamWithCli(config.ModeOldParam)
	assert.False(t, sysParam)
}

func TestCheckSingleAuthParamGroup(t *testing.T) {
	ctx := NewContext()
	assert.Nil(t, ctx.checkSingleAuthParamGroup())

	ctx.AuthParams = common.InputParams{config.XAuthTokenParam: &common.InputParam{Value: "token", HasParsed: true}}
	assert.Nil(t, ctx.checkSingleAuthParamGroup())

	ctx.AuthParams = common.InputParams{
		config.XAuthTokenOldParam: &common.InputParam{Value: "testToken", HasParsed: true},
		config.UserNameOldParam:   &common.InputParam{Value: "testName", HasParsed: true},
		config.PasswordOldParam:   &common.InputParam{Value: "testPassword", HasParsed: true},
		config.DomainOldParam:     &common.InputParam{Value: "testDomain", HasParsed: true},
		config.AccessKeyOldParam:  &common.InputParam{Value: "testAK", HasParsed: true},
	}
	err := ctx.checkSingleAuthParamGroup()
	util.EqualError(t, err, util.GetMessageWithOneParam(util.MSG_MORE_THAN_ONE_AUTH_TYPE_ERROR,
		aKSKAuthMode+util.VerticalLine+accountAuthMode+util.VerticalLine+tokenAuthMode))

	ctx.AuthParams = common.InputParams{
		config.XAuthTokenOldParam: &common.InputParam{Value: "testToken", HasParsed: true},
		config.XAuthTokenParam:    &common.InputParam{Value: "testTokenWithCli", HasParsed: true},
		config.AccessKeyOldParam:  &common.InputParam{Value: "testAK", HasParsed: true},
		config.SecretKeyParam:     &common.InputParam{Value: "testSK", HasParsed: true},
	}
	err = ctx.checkSingleAuthParamGroup()
	util.EqualError(t, err, util.GetMessageWithOneParam(util.MSG_MORE_THAN_ONE_AUTH_TYPE_ERROR, aKSKAuthMode+util.VerticalLine+tokenAuthMode))
}

func TestTransformInputParams(t *testing.T) {
	ctx, err := prepareContextTest(&config.Profile{})
	assert.Nil(t, err)
	if err != nil {
		return
	}
	ctx.InputParams = common.InputParams{util.ParamPrefix + util.Debug: &common.InputParam{Value: util.NullString, HasParsed: true},
		config.ModeParam: &common.InputParam{Value: aKSKAuthMode, HasParsed: true}}
	err = ctx.TransformInputParams()
	assert.Nil(t, err)
	ctx.InputParams[config.ModeParam] = &common.InputParam{Value: "custom.aa", HasParsed: true}
	err = ctx.TransformInputParams()
	assert.Nil(t, err)
	ctx.InputParams["test"] = &common.InputParam{Value: aKSKAuthMode, HasParsed: true}
	err = ctx.TransformInputParams()
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_PARAM_INVALID_ERROR, "test")))
}

func TestIsParamMatch_Partial(t *testing.T) {
	apiParam := common.InnerParam{Name: []string{"aa"}, Position: ParamPositionBody}
	paramValue := common.InputParam{Value: "test"}
	matchType := GetMatchType(apiParam, &paramValue, "bb")
	assert.Equal(t, common.NotMatched, matchType)
	assert.Equal(t, common.NotMatched, paramValue.MatchedApiType)
	assert.Nil(t, paramValue.InputKey)

	apiParam.Name = []string{"bb", "cc"}
	paramValue = common.InputParam{Value: "test"}
	matchType = GetMatchType(apiParam, &paramValue, "bb")
	assert.Equal(t, common.PartialMatched, matchType)
	assert.Equal(t, []string{"bb"}, paramValue.InputKey)

	apiParam.Name = []string{"paths", util.ParamObject, util.ParamObject, "operationId"}
	paramValue = common.InputParam{Value: "test"}
	matchType = GetMatchType(apiParam, &paramValue, "paths.test1.operationId")
	assert.Equal(t, common.PartialMatched, matchType)
	assert.Equal(t, []string{"paths", "test1", "operationId"}, paramValue.InputKey)

	apiParam.Position = ParamPositionHeader
	paramValue = common.InputParam{Value: "test"}
	matchType = GetMatchType(apiParam, &paramValue, "bb")
	assert.Equal(t, common.NotMatched, matchType)
	assert.Nil(t, paramValue.InputKey)
}

func TestIsParamMatch_Total(t *testing.T) {
	apiParam := common.InnerParam{Name: []string{"aa"}, Position: ParamPositionBody}
	paramValue := common.InputParam{Value: "test"}
	matchType := GetMatchType(apiParam, &paramValue, "aa")
	assert.Equal(t, common.TotalMatched, matchType)
	assert.Equal(t, []string{"aa"}, paramValue.InputKey)

	apiParam.Name = []string{util.ParamObject}
	paramValue = common.InputParam{Value: "test"}
	matchType = GetMatchType(apiParam, &paramValue, "bb")
	assert.Equal(t, common.TotalMatched, matchType)
	assert.Equal(t, []string{"bb"}, paramValue.InputKey)

	apiParam.Name = []string{util.ParamArray}
	paramValue = common.InputParam{Value: "test"}
	matchType = GetMatchType(apiParam, &paramValue, "1")
	assert.Equal(t, common.TotalMatched, matchType)
	assert.Equal(t, []string{"1"}, paramValue.InputKey)

	apiParam.Name = []string{util.ParamArray}
	paramValue = common.InputParam{Value: "test"}
	matchType = GetMatchType(apiParam, &paramValue, "test")
	assert.Equal(t, common.NotMatched, matchType)
	assert.Nil(t, paramValue.InputKey)

	paramValue = common.InputParam{Value: "test"}
	apiParam.Name = []string{"aa", util.ParamArray, util.ParamObject, "bb"}
	matchType = GetMatchType(apiParam, &paramValue, "aa.1.aa.bb")
	assert.Equal(t, common.TotalMatched, matchType)
	assert.Equal(t, []string{"aa", "1", "aa", "bb"}, paramValue.InputKey)

	paramValue = common.InputParam{Value: "test"}
	apiParam.Name = []string{"aa", util.ParamArray, "aa", "bb"}
	matchType = GetMatchType(apiParam, &paramValue, "aa."+util.ParamArray+".cc.bb")
	assert.Equal(t, common.NotMatched, matchType)
	assert.Nil(t, paramValue.InputKey)

	paramValue = common.InputParam{Value: "test"}
	apiParam.Name = []string{"paths", util.ParamObject, util.ParamObject, "operationId"}
	matchType = GetMatchType(apiParam, &paramValue, "paths.test1.test2.operationId")
	assert.Equal(t, common.TotalMatched, matchType)
	assert.Equal(t, []string{"paths", "test1", "test2", "operationId"}, paramValue.InputKey)

	paramValue = common.InputParam{Value: "test"}
	apiParam.Name = []string{"paths", "test1.test2", "operationId"}
	matchType = GetMatchType(apiParam, &paramValue, "paths.test1.test2.operationId")
	assert.Equal(t, common.TotalMatched, matchType)
	assert.Equal(t, []string{"paths", "test1.test2", "operationId"}, paramValue.InputKey)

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
		[]string{"mapping", "rules", "1", "local", "1", "params", "name"},
		[]string{"mapping", "rules", "1", "local", "2", "params", "name"},
		[]string{"mapping", "rules", "1", "remote", "1", "type"},
		[]string{"test", "rules", "1", "local", "3", "params", "name"},
		[]string{"21", "rules", "1", "local", "5", "params", "name"},
		[]string{"21", "rules", "1", "local", "5", "params", "name"},
		[]string{"22", "rules", "1", "local1", "4", "params", "name"},
		[]string{"mapping1", "rules", "1", "local", "7", "params", "name"},
		[]string{"mapping", "rules", "1", "remote", "8", "params", "name"},
		[]string{"mapping", "rules", "2", "local", "6", "params", "name"},
		[]string{"mapping", "rules", "1", "local", "14", "params", "name"},
		[]string{"mapping", "rules", "3", "local", "12", "params", "1"},
		[]string{"mapping", "rules", "3", "local", "12", "params", "1", "1"},
		[]string{"mapping", "rules", "3", "local", "12", "params", "22"}}

	expected := ParamNames{
		[]string{"21", "rules", "1", "local", "5", "params", "name"},
		[]string{"21", "rules", "1", "local", "5", "params", "name"},
		[]string{"22", "rules", "1", "local1", "4", "params", "name"},
		[]string{"mapping", "rules", "1", "local", "1", "params", "name"},
		[]string{"mapping", "rules", "1", "local", "2", "params", "name"},
		[]string{"mapping", "rules", "1", "local", "14", "params", "name"},
		[]string{"mapping", "rules", "1", "remote", "1", "type"},
		[]string{"mapping", "rules", "1", "remote", "8", "params", "name"},
		[]string{"mapping", "rules", "2", "local", "6", "params", "name"},
		[]string{"mapping", "rules", "3", "local", "12", "params", "1"},
		[]string{"mapping", "rules", "3", "local", "12", "params", "1", "1"},
		[]string{"mapping", "rules", "3", "local", "12", "params", "22"},
		[]string{"mapping1", "rules", "1", "local", "7", "params", "name"},
		[]string{"test", "rules", "1", "local", "3", "params", "name"}}
	result := testParamCmd.Len()
	assert.Equal(t, 14, result)
	flag := testParamCmd.Less(2, 3)
	assert.True(t, flag)
	sort.Sort(testParamCmd)
	assert.Equal(t, expected, testParamCmd)
}

func TestGetLastParamName(t *testing.T) {
	matched := common.LastMatched{}
	last := GetLastParam(matched.Total, []string{"test"})
	assert.Equal(t, []string{"test"}, last)
	matched.Total = []string{"a", "2", "b"}
	last = GetLastParam(matched.Total, []string{"a", "3"})
	assert.Equal(t, []string{"a", "3"}, last)
	last = GetLastParam(matched.Total, []string{util.NullString})
	assert.Equal(t, []string{"a", "2", "b"}, last)
	last = GetLastParam([]string{util.NullString}, []string{util.NullString})
	assert.Equal(t, []string{util.NullString}, last)
}

func TestIsBlankValue(t *testing.T) {
	assert.False(t, isBlankValue(util.NullString))
	assert.True(t, isBlankValue(util.EmptyMap))
}

func TestGetMatchTypeBySplits_TotalMatch(t *testing.T) {
	apiParam := common.InnerParam{Name: []string{"a", "b.c", "d", util.ParamObject, util.ParamArray, "e"}}
	paramValue := common.InputParam{}
	paramKey := "a.b.c.d.f.1.e"
	assert.Equal(t, common.TotalMatched, GetMatchTypeBySplits(apiParam, &paramValue, paramKey))
	assert.Equal(t, []string{"a", "b.c", "d", "f", "1", "e"}, paramValue.InputKey)

	paramValue.InputKey = nil
	paramKey = "a.b.c.d.2.1.e"
	assert.Equal(t, common.TotalMatched, GetMatchTypeBySplits(apiParam, &paramValue, paramKey))
	assert.Equal(t, []string{"a", "b.c", "d", "2", "1", "e"}, paramValue.InputKey)

	paramKey = "a.b.c.d.f.g.e"
	paramValue.InputKey = nil
	assert.Equal(t, common.NotMatched, GetMatchTypeBySplits(apiParam, &paramValue, paramKey))

	paramKey = "a.b.c.r.d.f.1.e"
	paramValue.InputKey = nil
	assert.Equal(t, common.NotMatched, GetMatchTypeBySplits(apiParam, &paramValue, paramKey))

	paramKey = "a.b.c.d.f.1.e."
	paramValue.InputKey = nil
	assert.Equal(t, common.NotMatched, GetMatchTypeBySplits(apiParam, &paramValue, paramKey))

	apiParam.Name = []string{"a", "b", util.ParamArray}
	paramKey = "a.b.3"
	paramValue.InputKey = nil
	assert.Equal(t, common.TotalMatched, GetMatchTypeBySplits(apiParam, &paramValue, paramKey))
	assert.Equal(t, []string{"a", "b", "3"}, paramValue.InputKey)

	paramKey = "a.b.c"
	paramValue.InputKey = nil
	assert.Equal(t, common.NotMatched, GetMatchTypeBySplits(apiParam, &paramValue, paramKey))
}

func TestGetMatchTypeBySplits_PartialMatch(t *testing.T) {
	apiParam := common.InnerParam{Name: []string{"a", "b.c", "d", util.ParamObject, util.ParamArray, "e"}}
	paramValue := common.InputParam{}
	paramKey := "a.b.c.d.e.1"
	assert.Equal(t, common.NotMatched, GetMatchTypeBySplits(apiParam, &paramValue, paramKey))

	apiParam.Position = ParamPositionBody
	paramValue.InputKey = nil
	assert.Equal(t, common.PartialMatched, GetMatchTypeBySplits(apiParam, &paramValue, paramKey))
	assert.Equal(t, []string{"a", "b.c", "d", "e", "1"}, paramValue.InputKey)

	paramKey = "a.b.c.d"
	paramValue.InputKey = nil
	assert.Equal(t, common.PartialMatched, GetMatchTypeBySplits(apiParam, &paramValue, paramKey))
	assert.Equal(t, []string{"a", "b.c", "d"}, paramValue.InputKey)
}
