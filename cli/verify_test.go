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
	result, err := isJsonInput(ctx)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.True(t, result)

	ctx.Command.Service = "Meeting"
	ctx.Command.Operation = "AddToPersonalSpace"
	_, err = isJsonInput(ctx)
	util.EqualError(t, err, "[USE_ERROR]EOF")

	ctx.InputParams = common.InputParams{"jsonInPut": &common.InputParam{Value: "test.json", HasParsed: true}}
	result, err = isJsonInput(ctx)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.False(t, result)

	ctx.InputParams = common.InputParams{config.JsonInputWithCli: &common.InputParam{Value: "test.json", HasParsed: true}}
	result, err = isJsonInput(ctx)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.True(t, result)

	ctx.InputParams = common.InputParams{config.JsonInputWithCli: &common.InputParam{Value: util.NullString, HasParsed: true}}
	result, err = isJsonInput(ctx)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_PARAM_VALUE_IS_EMPTY_ERROR, config.JsonInputWithCli)))
	assert.True(t, result)

	ctx.InputParams = common.InputParams{"paramKey": &common.InputParam{Value: "paramValue", HasParsed: true}}
	result, err = isJsonInput(ctx)
	assert.Nil(t, err)
	assert.False(t, result)
}

func TestCheckRequiredParam(t *testing.T) {
	ctx, err := prepareContextForTest(&config.Profile{})
	assert.Nil(t, err)
	if err != nil {
		return
	}
	ctx.Command.Service = "IAM"
	ctx.Command.Operation = "KeystoneCreateUserTokenByPassword/v3"
	ctx.Command.IsMultipleVersion = false
	ctx.InputParams = common.InputParams{"X-Access-Token": &common.InputParam{Value: "v2", HasParsed: true},
		config.RegionWithCli: &common.InputParam{Value: "cn-north-7", HasParsed: true}}
	region, err := constructCommand(ctx)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, "cn-north-7", region.Value)
	err = checkRequiredParam(ctx)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, util.NewlineSeparator+identityMethods+util.Separator+util.ParamArray+
		util.NewlineSeparator+identityDomainName+util.NewlineSeparator+identityUserName+util.NewlineSeparator+identityPassword)))

	ctx.InputParams[identityMethods+".1"] = &common.InputParam{Value: passwordMethod, HasParsed: true, MatchedApiType: common.TotalMatched, MatchedApiParam: common.InnerParam{Name: []string{"auth", "identity", "methods", util.ParamArray}}}
	ctx.InputParams[identityDomainName] = &common.InputParam{Value: "testDomainName", HasParsed: true, MatchedApiType: common.TotalMatched, MatchedApiParam: common.InnerParam{Name: []string{"auth", "identity", "password", "user", "domain", "name"}}}
	ctx.InputParams[identityUserName] = &common.InputParam{Value: "testUserName", HasParsed: true, MatchedApiType: common.TotalMatched, MatchedApiParam: common.InnerParam{Name: []string{"auth", "identity", "password", "user", "name"}}}
	ctx.InputParams[identityPassword] = &common.InputParam{Value: "testPassword", HasParsed: true, MatchedApiType: common.TotalMatched, MatchedApiParam: common.InnerParam{Name: []string{"auth", "identity", "password", "user", "password"}}}
	ctx.InputParams[config.Region] = &common.InputParam{Value: "cn-north-7", HasParsed: true, MatchedApiType: common.TotalMatched}
	assert.Nil(t, checkRequiredParam(ctx))

	delete(ctx.InputParams, identityUserName)
	err = checkRequiredParam(ctx)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, identityUserName)))

	ctx.InputParams = common.InputParams{}
	ctx.Command.Params = append(ctx.Command.Params, []common.InnerParam{{Required: true, Position: model.ParamPositionBody, Name: []string{"test01"}},
		{Required: true, Position: model.ParamPositionBody, Name: []string{"test02"}}, {Required: true, Position: model.ParamPositionBody, Name: []string{"test03"}},
		{Required: true, Position: model.ParamPositionBody, Name: []string{"test04"}}, {Required: true, Position: model.ParamPositionBody, Name: []string{"test05"}},
		{Required: true, Position: model.ParamPositionBody, Name: []string{"test06"}}, {Required: true, Position: model.ParamPositionHeader, Name: []string{util.HeaderContentType}}}...)
	err = checkRequiredParam(ctx)
	assert.NotNil(t, err)
	if err != nil {
		assert.Contains(t, err.Error(), config.Ellipsis)
	}
	ctx.InputParams[config.JsonInput] = &common.InputParam{Value: "test.json"}
	assert.Nil(t, checkRequiredParam(ctx))

	ctx.InputParams[config.JsonInput].Value = util.NullString
	err = checkRequiredParam(ctx)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_PARAM_VALUE_IS_EMPTY_ERROR, config.JsonInput)))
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
