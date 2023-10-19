// Copyright (c) Huawei Technologies Co., Ltd. 2020-2023. All rights reserved.
package cli

import (
	"fmt"
	"github.com/stretchr/testify/assert"
	"hwcloudcli/common"
	"hwcloudcli/config"
	"hwcloudcli/model"
	"hwcloudcli/util"
	"strings"
	"testing"
)

func TestCheckParamFormat(t *testing.T) {
	var param string
	var result bool
	param = "--cli-region=cn-north-1"
	result = checkParamFormat(param)
	assert.True(t, result)

	param = util.ParamPrefix + util.Help
	result = checkParamFormat(param)
	assert.True(t, result)

	param = "--cli-region="
	result = checkParamFormat(param)
	assert.True(t, result)

	param = "--region"
	result = checkParamFormat(param)
	assert.False(t, result)

	param = "region"
	result = checkParamFormat(param)
	assert.False(t, result)

	param = "--=cn-north-1"
	result = checkParamFormat(param)
	assert.False(t, result)

	param = "--  ="
	result = checkParamFormat(param)
	assert.True(t, result)
}

func getAndConstructCommandForTest(serviceCmd []string) (*model.Command, common.InputParams, error) {
	ctx, err := prepareContextForTest(nil)
	if err != nil {
		return nil, nil, err
	}
	testParams, err := buildInputParamMapAndCommand(ctx.Command, serviceCmd)
	if err != nil {
		return ctx.Command, testParams, err
	}
	ctx.InputParams = testParams
	_, err = constructCommand(ctx)
	return ctx.Command, testParams, err
}

func TestGetRequiredParams(t *testing.T) {
	serviceCmd := []string{util.CliShortName, "HWCloudCliTest", "ImportApiIntoApiGroup/v1", "--X-Access-Token=v2", "--cli-region=br-iaas-odin1"}
	command, _, err := getAndConstructCommandForTest(serviceCmd)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.False(t, command.HasProjectIdParam)
	params := getRequiredParams(command)
	assert.Empty(t, params)
	assert.False(t, command.HasProjectIdParam)
	assert.False(t, command.HasDomainIdParam)

	serviceCmd = []string{util.CliShortName, "HWCloudCliTestTriple", "UpdateComponent", "--component_id=test01", "--cli-region=br-iaas-odin1", "--description=test", "--project_id=test03"}
	command, _, err = getAndConstructCommandForTest(serviceCmd)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.False(t, command.HasProjectIdParam)
	params = getRequiredParams(command)
	assert.Len(t, params, 4)
	assert.True(t, command.HasProjectIdParam)
	assert.False(t, command.HasDomainIdParam)

	command.Params = append(command.Params, common.InnerParam{Position: string(model.Path), Required: true, Name: []string{apiParamDomainId}})
	config.IsGlobalService = true
	params = getRequiredParams(command)
	assert.Len(t, params, 5)
	assert.True(t, command.HasProjectIdParam)
	assert.True(t, command.HasDomainIdParam)
	config.IsGlobalService = false

	command.Params = nil
	params = getRequiredParams(command)
	assert.Empty(t, params)
}

func TestIsInParamWhitelist(t *testing.T) {
	innerParam := common.InnerParam{Name: []string{strings.ToLower(config.XAuthToken)}, Position: model.ParamPositionHeader}
	whitelist := isInParamWhitelist(innerParam, "Test")
	assert.True(t, whitelist)

	innerParam = common.InnerParam{Name: []string{model.HeaderAuthorization}, Position: model.ParamPositionHeader}
	whitelist = isInParamWhitelist(innerParam, "Test")
	assert.True(t, whitelist)

	innerParam = common.InnerParam{Name: []string{model.HeaderDate}, Position: model.ParamPositionHeader}
	whitelist = isInParamWhitelist(innerParam, "Test")
	assert.True(t, whitelist)

	innerParam = common.InnerParam{Name: []string{util.HeaderContentType}, Position: model.ParamPositionHeader}
	whitelist = isInParamWhitelist(innerParam, "Test")
	assert.True(t, whitelist)

	innerParam = common.InnerParam{Name: []string{strings.ToLower(config.XAuthToken)}, Position: model.ParamPositionPath}
	whitelist = isInParamWhitelist(innerParam, "Test")
	assert.False(t, whitelist)

	innerParam = common.InnerParam{Name: []string{model.ApiParamProjectId}, Position: model.ParamPositionPath}
	whitelist = isInParamWhitelist(innerParam, "Test")
	assert.True(t, whitelist)

	innerParam = common.InnerParam{Name: []string{model.ApiParamProjectId}, Position: model.ParamPositionPath}
	whitelist = isInParamWhitelist(innerParam, "CodeArts")
	assert.False(t, whitelist)

	innerParam = common.InnerParam{Name: []string{model.ApiParamProjectId}, Position: model.ParamPositionHeader}
	whitelist = isInParamWhitelist(innerParam, "Test")
	assert.False(t, whitelist)

	innerParam = common.InnerParam{Name: []string{config.SystemProjectId}, Position: model.ParamPositionPath}
	whitelist = isInParamWhitelist(innerParam, "Test")
	assert.False(t, whitelist)

	config.IsGlobalService = true
	innerParam = common.InnerParam{Name: []string{apiParamDomainId}, Position: model.ParamPositionPath}
	whitelist = isInParamWhitelist(innerParam, "Test")
	assert.True(t, whitelist)
	config.IsGlobalService = false

	innerParam = common.InnerParam{Name: []string{apiParamDomainId}, Position: model.ParamPositionHeader}
	whitelist = isInParamWhitelist(innerParam, "Test")
	assert.False(t, whitelist)
}

func TestIsJsonInput(t *testing.T) {
	ctx, err := prepareContextForTest(&config.Profile{})
	assert.Nil(t, err)
	if err != nil {
		return
	}
	ctx.Command.SetAutoComplete(false)
	ctx.InputParams = common.InputParams{config.JsonInput: &common.InputParam{Value: "test.json", HasParsed: true}}
	err = isJsonInput(ctx)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, config.JsonInput, ctx.Command.JsonInputInfo.JsonKey)
	assert.Equal(t, "test.json", ctx.Command.JsonInputInfo.JsonValue)

	ctx.Command.JsonInputInfo = nil
	ctx.Command.Service = "Meeting"
	ctx.Command.Operation = "AddToPersonalSpace"
	err = isJsonInput(ctx)
	util.EqualError(t, err, "[USE_ERROR]EOF")
	assert.Nil(t, ctx.Command.JsonInputInfo)

	ctx.InputParams = common.InputParams{"jsonInPut": &common.InputParam{Value: "test.json", HasParsed: true}}
	err = isJsonInput(ctx)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Nil(t, ctx.Command.JsonInputInfo)

	ctx.InputParams = common.InputParams{config.JsonInputWithCli: &common.InputParam{Value: "test.json", HasParsed: true}}
	err = isJsonInput(ctx)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, config.JsonInputWithCli, ctx.Command.JsonInputInfo.JsonKey)
	assert.Equal(t, "test.json", ctx.Command.JsonInputInfo.JsonValue)

	ctx.Command.JsonInputInfo = nil
	ctx.InputParams = common.InputParams{config.JsonInputWithCli: &common.InputParam{Value: util.NullString, HasParsed: true}}
	err = isJsonInput(ctx)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_PARAM_VALUE_IS_EMPTY_ERROR, config.JsonInputWithCli)))
	assert.Nil(t, ctx.Command.JsonInputInfo)

	ctx.InputParams = common.InputParams{"paramKey": &common.InputParam{Value: "paramValue", HasParsed: true}}
	err = isJsonInput(ctx)
	assert.Nil(t, err)
	assert.Nil(t, ctx.Command.JsonInputInfo)
}

func TestCheckRequiredParam_TotalMatch(t *testing.T) {
	ctx, err := prepareContextForTest(&config.Profile{})
	assert.Nil(t, err)
	if err != nil {
		return
	}
	ctx.Command.Service = "HWCloudCliTest"
	ctx.Command.Operation = "CreateSFSTurbo/v1"
	ctx.Command.IsMultipleVersion = true
	ctx.InputParams = common.InputParams{config.RegionWithCli: &common.InputParam{Value: "br-iaas-odin1", HasParsed: true}}
	region, err := constructCommand(ctx)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, "br-iaas-odin1", region.Value)
	util.EqualError(t, checkRequiredParam(ctx), fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR,
		"\nshare.availability_zone\nshare.name\nshare.security_group_id\nshare.share_proto\nshare.share_type\nshare.size\nshare.subnet_id\nshare.vpc_id")))

	tempParams := ctx.Command.Params
	ctx.Command.Params = append(ctx.Command.Params, []common.InnerParam{{Required: true, Position: model.ParamPositionBody, Name: []string{"test01"}},
		{Required: true, Position: model.ParamPositionBody, Name: []string{"test02"}}}...)
	err = checkRequiredParam(ctx)
	assert.NotNil(t, err)
	if err != nil {
		assert.Contains(t, err.Error(), config.Ellipsis)
	}

	ctx.Command.Params = tempParams
	ctx.InputParams["share.availability_zone"] = &common.InputParam{Value: "test", HasParsed: true}
	ctx.InputParams["share.name"] = &common.InputParam{Value: "test", HasParsed: true}
	ctx.InputParams["share.security_group_id"] = &common.InputParam{Value: "test", HasParsed: true}
	ctx.InputParams["share.share_proto"] = &common.InputParam{Value: "test", HasParsed: true}
	ctx.InputParams["share.share_type"] = &common.InputParam{Value: "test", HasParsed: true}
	ctx.InputParams["share.size"] = &common.InputParam{Value: "test", HasParsed: true}
	ctx.InputParams["share.subnet_id"] = &common.InputParam{Value: "test", HasParsed: true}
	ctx.InputParams[config.Region] = &common.InputParam{Value: "cn-north-7", ParamPosition: common.ApiPosParam, HasParsed: true}
	err = ctx.TransformInputParams()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	util.EqualError(t, checkRequiredParam(ctx), fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, "share.vpc_id")))

	ctx.InputParams = common.InputParams{"share.vpc_id": &common.InputParam{Value: "test", HasParsed: true}}
	err = ctx.TransformInputParams()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Nil(t, checkRequiredParam(ctx))
}

func TestCheckRequiredParam_JsonInput(t *testing.T) {
	ctx, err := prepareContextForTest(&config.Profile{})
	assert.Nil(t, err)
	if err != nil {
		return
	}
	ctx.Command.Service = "HWCloudCliTest"
	ctx.Command.Operation = "CreateSFSTurbo/v1"
	ctx.Command.IsMultipleVersion = true
	ctx.InputParams = common.InputParams{config.RegionWithCli: &common.InputParam{Value: "br-iaas-odin1", HasParsed: true}}
	region, err := constructCommand(ctx)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, "br-iaas-odin1", region.Value)

	ctx.Command.JsonInputInfo = &model.JsonInputInfo{JsonKey: config.JsonInput, JsonValue: "test.json"}
	assert.Nil(t, checkRequiredParam(ctx))

	ctx.Command.JsonInputInfo = nil
	ctx.InputParams["share"] = &common.InputParam{Value: util.EmptyMap, HasParsed: true}
	err = ctx.TransformInputParams()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Nil(t, checkRequiredParam(ctx))
}

func TestGetAndCheckArrayIdx(t *testing.T) {
	result, err := getAndCheckArrayIdx("pathParams", "1")
	assert.Nil(t, err)
	assert.Equal(t, 0, result)
	result, err = getAndCheckArrayIdx("pathParams", "-1")
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_PARAM_ARRAY_INDEX_INVALID_ERROR, "pathParams")))
	assert.Equal(t, -1, result)
	result, err = getAndCheckArrayIdx("pathParams", "0")
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_PARAM_ARRAY_INDEX_0_ERROR, "pathParams")))
	assert.Equal(t, 0, result)
	result, err = getAndCheckArrayIdx("pathParams", "010")
	assert.Nil(t, err)
	assert.Equal(t, 9, result)
	result, err = getAndCheckArrayIdx("pathParams", "test")
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_PARAM_ARRAY_INDEX_INVALID_ERROR, "pathParams")))
	assert.Equal(t, 0, result)
}

func TestGetContentTypeParam(t *testing.T) {
	headersParams := common.InputParams{
		util.HeaderContentType: &common.InputParam{Value: `"application/json"`, HasParsed: true},
		HeaderXDomainId:        &common.InputParam{Value: "testDomainId", HasParsed: true},
	}

	ok := getContentTypeParam(headersParams)
	assert.True(t, ok)
	delete(headersParams, util.HeaderContentType)
	ok = getContentTypeParam(headersParams)
	assert.False(t, ok)
}

func TestShuffleInputParams(t *testing.T) {
	inputs := []string{util.CliShortName, util.ParamPrefix + util.Debug,
		util.ParamPrefix + config.RegionWithCli + util.EqualSign + "test", "vpc", util.ParamPrefix + util.DryRun, "ListVpcs"}
	ShuffleInputParams(inputs)
	except := []string{util.CliShortName, "vpc", "ListVpcs"}
	assert.Equal(t, except, inputs[:3])
}

func TestCheckDuplicateParam(t *testing.T) {
	err := CheckDuplicateParam([]string{util.ParamPrefix + config.RegionWithCli + util.EqualSign + "test"})
	assert.Nil(t, err)

	inputs := []string{util.ParamPrefix + config.RegionWithCli + util.EqualSign + "test", util.ParamYes, util.ParamPrefix + util.Debug, util.ParamPrefix + config.SystemProjectIdWithCli + util.EqualSign + "test"}
	err = CheckDuplicateParam(inputs)
	assert.Nil(t, err)

	inputs = []string{util.ParamPrefix + config.RegionWithCli + util.EqualSign + "test2", util.ParamPrefix + config.SystemProjectIdWithCli + util.EqualSign + "test", util.ParamPrefix + config.RegionWithCli + util.EqualSign + "test1"}
	err = CheckDuplicateParam(inputs)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_RESERVED_PARAM_WITH_CLI_DUPLICATE_ERROR, config.RegionWithCli, util.GetSupportUrl(util.JsonInputSupport))))

	inputs = []string{"--server_id=XXX", util.ParamPrefix + util.Debug, "--server_id=XXX"}
	err = CheckDuplicateParam(inputs)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_PARAM_DUPLICATE_ERROR, "server_id")))

	inputs = []string{util.ParamPrefix + config.Region + util.EqualSign + "test1", util.ParamPrefix + util.Debug, util.ParamPrefix + config.Region + util.EqualSign + "test2"}
	err = CheckDuplicateParam(inputs)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithThreeParam(util.MSG_RESERVED_PARAM_DUPLICATE_ERROR, config.Region, config.ReservedParamLib[config.Region], util.CliName)))

	inputs = []string{`--download-path="C:\Downloads\aa\ ` + util.ParamPrefix + config.RegionWithCli + util.EqualSign + `"br-iaas-odin1"`,
		"--X-Access-Token=abcdefghj"}
	err = CheckDuplicateParam(inputs)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessage(util.MSG_SPEIC_QUOTE_ERROR)))

	inputs = []string{`--download-path="C:\Downloads\aa\ ` + util.ParamPrefix + config.RegionWithCli + util.EqualSign + `"br-iaas-odin1"`,
		util.ParamPrefix + config.SecretKey + util.EqualSign + "test"}
	err = CheckDuplicateParam(inputs)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessage(util.MSG_SPEIC_QUOTE_ERROR)))

	inputs = []string{util.ParamPrefix + config.RegionWithCli + util.EqualSign + "test", util.ParamPrefix + util.Debug, util.ParamPrefix + util.Debug, util.ParamPrefix + config.SystemProjectIdWithCli + util.EqualSign + "test"}
	err = CheckDuplicateParam(inputs)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_PARAM_DUPLICATE_ERROR, util.ParamPrefix+util.Debug)))
}

func TestHandleDuplicateParamError(t *testing.T) {
	util.Station = "ecloud"
	err := handleDuplicateParamError(config.RegionWithCli)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_RESERVED_PARAM_WITH_CLI_DUPLICATE_ERROR, config.RegionWithCli, util.GetSupportUrl(util.JsonInputSupport))))
	util.Station = "cn"
	err = handleDuplicateParamError(config.RegionWithCli)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_RESERVED_PARAM_WITH_CLI_DUPLICATE_ERROR, config.RegionWithCli, util.GetSupportUrl(util.JsonInputSupport))))
	err = handleDuplicateParamError(config.Region)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithThreeParam(util.MSG_RESERVED_PARAM_DUPLICATE_ERROR, config.Region, config.ReservedParamLib[config.Region], util.CliName)))
	err = handleDuplicateParamError("test")
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_PARAM_DUPLICATE_ERROR, "test")))
}

func TestRemoveSystemParam(t *testing.T) {
	inputs := common.InputParams{util.ParamPrefix + util.Debug: &common.InputParam{Value: util.NullString, HasParsed: true}}
	removeSystemParam(inputs, util.ParamPrefix+util.Debug)
	assert.Len(t, inputs, 0)

	inputs = common.InputParams{util.ParamYes: &common.InputParam{Value: util.NullString, HasParsed: true}}
	removeSystemParam(inputs, util.ParamYes)
	assert.Len(t, inputs, 0)

	inputs = common.InputParams{util.ParamPrefix + util.DryRun: &common.InputParam{Value: util.NullString, HasParsed: true}}
	removeSystemParam(inputs, util.ParamPrefix+util.DryRun)
	assert.Len(t, inputs, 0)

	inputs = common.InputParams{
		util.ParamYes:                  &common.InputParam{Value: util.NullString, HasParsed: true},
		util.ParamPrefix + util.DryRun: &common.InputParam{Value: util.NullString, HasParsed: true},
		util.ParamPrefix + util.Debug:  &common.InputParam{Value: util.NullString, HasParsed: true},
	}
	removeSystemParam(inputs, util.ParamYes, util.ParamPrefix+util.DryRun, util.ParamPrefix+util.Debug)
	assert.Len(t, inputs, 0)
}

func TestIsSpecialCategory(t *testing.T) {
	result := isSpecialCategory("test")
	assert.False(t, result)
	result = isSpecialCategory("软件开发生产线")
	assert.True(t, result)
	result = isSpecialCategory("CodeArts")
	assert.True(t, result)
}

func TestCheckCompParamFormatAndDup(t *testing.T) {
	complete := &Complete{Parameter: []string{"--lang=", util.ParamPrefix + util.Help}, CurrentArgs: "--lang"}
	dup := checkCompParamFormatAndDup(complete.Parameter, complete.CurrentArgs)
	assert.True(t, dup)

	complete.CurrentArgs = "--lang="
	dup = checkCompParamFormatAndDup(complete.Parameter, complete.CurrentArgs)
	assert.False(t, dup)

	complete.Parameter = []string{"--lang=en", "--help=rr"}
	dup = checkCompParamFormatAndDup(complete.Parameter, complete.CurrentArgs)
	assert.False(t, dup)

	complete.Parameter = []string{"--lang=en", "--debuG", "--mode=AKSK"}
	complete.CurrentArgs = "--profile="
	dup = checkCompParamFormatAndDup(complete.Parameter, complete.CurrentArgs)
	assert.True(t, dup)
}
