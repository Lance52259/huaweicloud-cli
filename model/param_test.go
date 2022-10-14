// Copyright (c) Huawei Technologies Co., Ltd. 2022-2022. All rights reserved.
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
	"testing"
)

func TestCheckHasCliReservedParam(t *testing.T) {
	cliRegionValue := &meta.UserParamValue{Value: "testA", HasParsed: true}
	regionValue := &meta.UserParamValue{Value: "testA", HasParsed: true}
	testParams := meta.UserParams{
		config.RegionWithCli: cliRegionValue,
		config.Region:        regionValue,
	}
	checkHasCliReservedParam(testParams, config.Region, regionValue)
	assert.Equal(t, meta.ApiTypeParam, regionValue.ParamType)

	testProjectValue := &meta.UserParamValue{Value: "testA", HasParsed: true}
	testParams = meta.UserParams{
		UserProjectId: testProjectValue,
	}
	checkHasCliReservedParam(testParams, UserProjectId, testProjectValue)
	assert.Equal(t, util.NullString, testProjectValue.ParamType)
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

func TestTransformParam(t *testing.T) {
	paramValue := &meta.UserParamValue{Value: "test1", HasParsed: true}
	context := InitializeNewCLIContext()
	err := context.transformParam(config.UserNameWithCli, paramValue, true)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Len(t, context.AuthParams, 1)
	assert.Equal(t, "test1", context.AuthParams[config.UserNameWithCli].Value)

	context.Command.Definition = &meta.ApiDefinition{Params: []meta.InnerParam{
		{ParamName: "test", Required: true, Position: ParamPositionBody, ParamType: string(StringType)},
	}}
	err = context.transformParam("test", paramValue, false)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Len(t, context.BodyParams, 1)
	assert.Equal(t, "test1", context.BodyParams["test"].Value)

	paramValue.ParamType = meta.SysAndApiTypeParam
	context.Command.Definition.Params = []meta.InnerParam{
		{ParamName: config.UserName, Required: true, Position: ParamPositionHeader, ParamType: string(StringType)},
	}
	err = context.transformParam(config.UserName, paramValue, true)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Len(t, context.HeaderParams, 1)
	assert.Len(t, context.AuthParams, 2)
	assert.Equal(t, "test1", context.HeaderParams[config.UserName].Value)
}

func TestResumeDigits(t *testing.T) {
	srcParam := "server.volume.extendparam.resourceSpecCode"
	dstParam := resumeDigits(srcParam, "server.volume.extendparam.resourceSpecCode")
	assert.Equal(t, "server.volume.extendparam.resourceSpecCode", dstParam)

	srcParam = "server.Volume.extendparam.resourceSpecCode"
	dstParam = resumeDigits(srcParam, "server.volume.extendparam.resourceSpecCode")
	assert.Equal(t, "server.volume.extendparam.resourceSpecCode", dstParam)

	srcParam = "servers.nics.1.grouip.2.id"
	dstParam = resumeDigits(srcParam, "servers.nics."+util.ParamArray+".grouip."+util.ParamArray+".id")
	assert.Equal(t, "servers.nics.1.grouip.2.id", dstParam)

	srcParam = "alias.alias.1.alias.2.alias"
	dstParam = resumeDigits(srcParam, "servers.nics."+util.ParamArray+".grouip."+util.ParamArray+".id")
	assert.Equal(t, "servers.nics.1.grouip.2.id", dstParam)

	srcParam = "alias.alias.1.alias"
	dstParam = resumeDigits(srcParam, "servers.nics."+util.ParamArray+".grouip."+util.ParamArray+".id")
	assert.Equal(t, util.NullString, dstParam)

	srcParam = "alias"
	dstParam = resumeDigits(srcParam, "paramName")
	assert.Equal(t, srcParam, dstParam)
}

func TestTransArrayQueryParam(t *testing.T) {
	innerParam := meta.InnerParam{
		ParamName: "a.b."+util.ParamArray,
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
	assert.NotNil(t, err)

	innerParam.ParamName = "a.b."+util.ParamArray
	innerParam.ParamType = string(arrayNumberType)
	err = transArrayQueryParam("a.b.2", "10.9", &innerParam)
	assert.Nil(t, err)
	err = transArrayQueryParam("a.b.4", "10.9", &innerParam)
	assert.NotNil(t, err)

	innerParam.ParamName = "a."+util.ParamArray
	innerParam.ParamType = string(arrayIntegerType)
	err = transArrayQueryParam("a.2", "100", &innerParam)
	assert.Nil(t, err)
	err = transArrayQueryParam("a.4", "100", &innerParam)
	assert.NotNil(t, err)
}

func TestCheckAndAddSysPlusApiParamToCtx(t *testing.T) {
	context := InitializeNewCLIContext()
	param := meta.InnerParam{ParamName: config.UserName, Required: true, ParamType: string(StringType), Position: ParamPositionQuery, Format: meta.PasswordFormat}
	paramValue := &meta.UserParamValue{Value: "test", HasParsed: true}
	err := context.checkAndAddSysPlusApiParamToCtx(config.UserName, paramValue, param, false)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Len(t, context.AuthParams, 1)
	assert.Len(t, context.QueryParams, 1)
	assert.True(t, paramValue.IsEncrypt)

	param = meta.InnerParam{ParamName: "param."+util.ParamObject+".bb", Required: true, ParamType: string(StringType), Position: ParamPositionHeader, EnumValue: []interface{}{"ww", "yy"}}
	paramValue = &meta.UserParamValue{Value: "test", HasParsed: true}
	err = context.checkAndAddSysPlusApiParamToCtx("param.test1.test2", paramValue, param, true)
	assert.NotNil(t, err)

	paramValue = &meta.UserParamValue{Value: "ww", HasParsed: true}
	err = context.checkAndAddSysPlusApiParamToCtx("param.test1.test2", paramValue, param, false)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Len(t, context.HeaderParams, 1)
	assert.Len(t, context.Options, 1)
}

func TestPutParamToCtxByPosition(t *testing.T) {
	ctx := InitializeNewCLIContext()
	paramKey := "status"
	paramValue := meta.UserParamValue{Value: "test", HasParsed: true}
	err := ctx.putParamToCtxByPosition(Body, paramKey, &meta.UserParamValue{Value: util.NullString, HasParsed: true})
	assert.Nil(t, err)
	assert.Equal(t, util.ParamWithEmptyValue, ctx.BodyParams[paramKey].Value)

	err = ctx.putParamToCtxByPosition(Query, paramKey, &meta.UserParamValue{Value: util.NullString, HasParsed: true})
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

	err = ctx.putParamToCtxByPosition(Path, UserProjectId, &paramValue)
	assert.Nil(t, err)
	assert.Len(t, ctx.AuthParams, 2)
	assert.Equal(t, paramValue.Value, ctx.AuthParams[UserProjectId].Value)
	assert.Equal(t, paramValue.Value, ctx.PathParams[UserProjectId].Value)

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
	param, paramWithCli := isAuthParamWithCli("aa")
	assert.False(t, param)
	assert.False(t, paramWithCli)
	param, paramWithCli = isAuthParamWithCli(config.UserName)
	assert.True(t, param)
	assert.False(t, paramWithCli)
	param, paramWithCli = isAuthParamWithCli(config.UserNameWithCli)
	assert.True(t, param)
	assert.True(t, paramWithCli)
	param, paramWithCli = isAuthParamWithCli(config.Mode)
	assert.False(t, param)
	assert.False(t, paramWithCli)
}

func TestCheckSingleAuthParamGroup(t *testing.T) {
	ctx := &Context{}
	assert.Nil(t, ctx.checkSingleAuthParamGroup())

	ctx.AuthParams = meta.UserParams{config.XAuthTokenWithCli: &meta.UserParamValue{Value: "token", HasParsed: true}}
	assert.Nil(t, ctx.checkSingleAuthParamGroup())

	ctx.AuthParams = meta.UserParams{
		config.XAuthToken: &meta.UserParamValue{Value: "testToken", HasParsed: true},
		config.UserName:   &meta.UserParamValue{Value: "testName", HasParsed: true},
		config.Password:   &meta.UserParamValue{Value: "testPassword", HasParsed: true},
		config.Domain:     &meta.UserParamValue{Value: "testDomain", HasParsed: true},
		config.AccessKey:  &meta.UserParamValue{Value: "testAK", HasParsed: true},
	}
	err := ctx.checkSingleAuthParamGroup()
	assert.NotNil(t, err)
	if assert.Error(t, err) {
		assert.Contains(t, err.Error(), "Token")
		assert.Contains(t, err.Error(), "Account")
		assert.Contains(t, err.Error(), "AKSK")
	}
	ctx.AuthParams = meta.UserParams{
		config.XAuthToken:        &meta.UserParamValue{Value: "testToken", HasParsed: true},
		config.XAuthTokenWithCli: &meta.UserParamValue{Value: "testTokenWithCli", HasParsed: true},
		config.AccessKey:         &meta.UserParamValue{Value: "testAK", HasParsed: true},
		config.SecretKeyWithCli:  &meta.UserParamValue{Value: "testSK", HasParsed: true},
	}
	err = ctx.checkSingleAuthParamGroup()
	assert.NotNil(t, err)
	if assert.Error(t, err) {
		assert.Contains(t, err.Error(), "Token")
		assert.Contains(t, err.Error(), "AKSK")
	}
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

	err = os.WriteFile(filePath, []byte("{}"), 0600)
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

func TestCheckNeedAskUser(t *testing.T) {
	askUser := checkNeedAskUser(util.ParamObject, false, true)
	assert.False(t, askUser)
	askUser = checkNeedAskUser("aa."+util.ParamArray+".aa.bb", false, false)
	assert.False(t, askUser)
	askUser = checkNeedAskUser("aa."+util.ParamArray+util.Separator+util.ParamObject+".bb", false, true)
	assert.False(t, askUser)
	askUser = checkNeedAskUser(config.UserName, true, false)
	assert.True(t, askUser)
	askUser = checkNeedAskUser(config.UserName, false, false)
	assert.False(t, askUser)
}

func TestTransformInputParams(t *testing.T) {
	ctx := InitializeMiddleContext(&config.Conf{Offline: util.FalseStr, Language: util.LangCn,
		Configuration: &config.Configuration{Profiles: []config.Profile{}}}, &config.Profile{})
	params := meta.UserParams{
		config.ModeWithCli: &meta.UserParamValue{Value: aKSKAuthMode, HasParsed: true}}
	err := ctx.TransformInputParams(params)
	assert.Nil(t, err)
	params[config.ModeWithCli] = &meta.UserParamValue{Value: "custom.aa", HasParsed: true}
	err = ctx.TransformInputParams(params)
	assert.Nil(t, err)
	params["test"] = &meta.UserParamValue{Value: aKSKAuthMode, HasParsed: true}
	err = ctx.TransformInputParams(params)
	assert.NotNil(t, err)
}
