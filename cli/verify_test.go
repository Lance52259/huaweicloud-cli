// Copyright (c) Huawei Technologies Co., Ltd. 2020-2022. All rights reserved.
package cli

import (
	"fmt"
	"github.com/stretchr/testify/assert"
	"hwcloudcli/config"
	"hwcloudcli/meta"
	"hwcloudcli/model"
	"hwcloudcli/util"
	"strconv"
	"strings"
	"testing"
)

func TestCheckParamFormat(t *testing.T) {
	var param string
	var result bool
	param = "--cli-region=cn-north-1"
	result = checkParamFormat(param)
	assert.True(t, result)

	param = model.ParamHelp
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

func TestCheckAndSetOutputParams(t *testing.T) {
	cliContext := model.InitializeNewCLIContext()
	cliContext.Options = meta.UserParams{}
	err := checkAndSetOutputParams(cliContext.Command, cliContext.Options)
	assert.Nil(t, err)

	cliContext.Options[config.Region] = &meta.UserParamValue{Value: "br-iaas-odin1", HasParsed: true}
	err = checkAndSetOutputParams(cliContext.Command, cliContext.Options)
	assert.Nil(t, err)

	cliContext.Options[config.OutputColsWithCli] = &meta.UserParamValue{Value: util.NullString, HasParsed: true}
	cliContext.Options[config.OutputRowsWithCli] = &meta.UserParamValue{Value: "ListAllMyBucketsResult.Buckets.Bucket[0]", HasParsed: true}
	err = checkAndSetOutputParams(cliContext.Command, cliContext.Options)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_PARAM_INVALID_ERROR, config.OutputColsWithCli)))

	cliContext.Options[config.OutputColsWithCli].Value = "Name,CreationDate"
	err = checkAndSetOutputParams(cliContext.Command, cliContext.Options)
	assert.Nil(t, err)

	cliContext.Options[config.OutputNum] = &meta.UserParamValue{Value: "test", HasParsed: true}
	err = checkAndSetOutputParams(cliContext.Command, cliContext.Options)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_CONFIG_ENUM_UNSUPPORT_ERROR, cliContext.Command.Output.TableNumKey, util.BracketSliceToString(config.BoolValueList))))

	cliContext.Options[config.OutputNum].Value = util.TrueStr
	err = checkAndSetOutputParams(cliContext.Command, cliContext.Options)
	assert.Nil(t, err)
	assert.Equal(t, util.TableFormat, cliContext.Command.Output.OutputFormat)
	assert.Equal(t, cliContext.Options[config.OutputRowsWithCli].Value, cliContext.Command.Output.FilterExpression)
	assert.Equal(t, []string{"No.", "Name", "CreationDate"}, cliContext.Command.Output.Fields)

	cliContext.Options[config.JsonFilter] = &meta.UserParamValue{Value: "vpcs[0].id", HasParsed: true}
	err = checkAndSetOutputParams(cliContext.Command, cliContext.Options)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessage(util.MSG_OUTPUT_FORMAT_DUPLICATE_ERROR)))

	delete(cliContext.Options, config.OutputColsWithCli)
	delete(cliContext.Options, config.OutputRowsWithCli)
	delete(cliContext.Options, config.OutputNum)
	err = checkAndSetOutputParams(cliContext.Command, cliContext.Options)
	assert.Nil(t, err)
	assert.Equal(t, util.RawFormat, cliContext.Command.Output.OutputFormat)
	assert.Equal(t, cliContext.Options[config.JsonFilter].Value, cliContext.Command.Output.FilterExpression)

	cliContext.Options[config.QueryWithCli] = &meta.UserParamValue{Value: "vpcs[]", HasParsed: true}
	err = checkAndSetOutputParams(cliContext.Command, cliContext.Options)
	assert.Nil(t, err)
	assert.Equal(t, util.JsonFormat, cliContext.Command.Output.QueryOutput.Format)
	assert.Equal(t, cliContext.Options[config.QueryWithCli].Value, cliContext.Command.Output.QueryOutput.Query)

	cliContext.Options[config.OutputWithCli] = &meta.UserParamValue{Value: "test", HasParsed: true}
	cliContext.Options[config.OutputColsWithCli] = &meta.UserParamValue{Value: "vpcs[0].name", HasParsed: true}
	err = checkAndSetOutputParams(cliContext.Command, cliContext.Options)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_CONFIG_ENUM_UNSUPPORT_ERROR, util.OutputWithCli, util.BracketSliceToString(config.OutputFormatList))))
}

func getAndConstructCommandForTest(serviceCmd []string) (*model.Command, meta.UserParams, error) {
	ctx := model.InitializeMiddleContext(&config.Conf{Offline: util.FalseStr, Language: util.LangCn,
		Configuration: &config.Configuration{}}, nil)
	userParams, err := buildInputParamMapAndCommand(ctx.Command, serviceCmd)
	if err != nil {
		return ctx.Command, userParams, err
	}
	ctx.InputParams = userParams
	region, regionKey, err := getRegionForYaml(ctx)
	if err != nil {
		return ctx.Command, userParams, err
	}
	err = constructCommand(ctx.Command, region, regionKey)
	return ctx.Command, userParams, err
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

	serviceCmd = []string{util.CliShortName, "HWCloudCliTestTriple", "StartInstance", "--namespace=test01", "--cli-region=br-iaas-odin1", "--action.action=filter", "--project_id=test03"}
	command, _, err = getAndConstructCommandForTest(serviceCmd)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.False(t, command.HasProjectIdParam)
	params = getRequiredParams(command)
	assert.Len(t, params, 2)
	assert.True(t, command.HasProjectIdParam)
	assert.False(t, command.HasDomainIdParam)

	command.Definition.Params = append(command.Definition.Params, meta.InnerParam{Position: string(model.Path), Required: true, ParamName: userDomainId})
	temp := config.IsGlobalService
	config.IsGlobalService = true
	params = getRequiredParams(command)
	assert.Len(t, params, 3)
	assert.True(t, command.HasProjectIdParam)
	assert.True(t, command.HasDomainIdParam)
	config.IsGlobalService = temp

	command.Definition.Params = nil
	params = getRequiredParams(command)
	assert.Empty(t, params)

	command.Definition = nil
	params = getRequiredParams(command)
	assert.Empty(t, params)
}

func TestIsInParamWhitelist(t *testing.T) {
	innerParam := meta.InnerParam{ParamName: "x-auth-token", Position: string(model.Header)}
	whitelist := isInParamWhitelist(innerParam, "Test")
	assert.True(t, whitelist)

	innerParam = meta.InnerParam{ParamName: model.Authorization, Position: string(model.Header)}
	whitelist = isInParamWhitelist(innerParam, "Test")
	assert.True(t, whitelist)

	innerParam = meta.InnerParam{ParamName: model.Date, Position: string(model.Header)}
	whitelist = isInParamWhitelist(innerParam, "Test")
	assert.True(t, whitelist)

	innerParam = meta.InnerParam{ParamName: util.HeaderContentType, Position: string(model.Header)}
	whitelist = isInParamWhitelist(innerParam, "Test")
	assert.True(t, whitelist)

	innerParam = meta.InnerParam{ParamName: "x-auth-token", Position: string(model.Path)}
	whitelist = isInParamWhitelist(innerParam, "Test")
	assert.False(t, whitelist)

	innerParam = meta.InnerParam{ParamName: "project_id", Position: string(model.Path)}
	whitelist = isInParamWhitelist(innerParam, "Test")
	assert.True(t, whitelist)

	innerParam = meta.InnerParam{ParamName: "project_id", Position: string(model.Path)}
	whitelist = isInParamWhitelist(innerParam, "DevCloud")
	assert.False(t, whitelist)

	innerParam = meta.InnerParam{ParamName: "project_id", Position: string(model.Header)}
	whitelist = isInParamWhitelist(innerParam, "Test")
	assert.False(t, whitelist)

	innerParam = meta.InnerParam{ParamName: "project-id", Position: string(model.Path)}
	whitelist = isInParamWhitelist(innerParam, "Test")
	assert.False(t, whitelist)

	itemGlobal := config.IsGlobalService
	config.IsGlobalService = true
	innerParam = meta.InnerParam{ParamName: "domain_id", Position: string(model.Path)}
	whitelist = isInParamWhitelist(innerParam, "Test")
	assert.True(t, whitelist)
	config.IsGlobalService = itemGlobal

	innerParam = meta.InnerParam{ParamName: "domain_id", Position: string(model.Header)}
	whitelist = isInParamWhitelist(innerParam, "Test")
	assert.False(t, whitelist)
}

func TestIsJsonInput(t *testing.T) {
	ctx := model.InitializeMiddleContext(&config.Conf{Offline: util.FalseStr, Language: util.LangCn}, &config.Profile{})
	ctx.Command.IsAutoComplete = false
	ctx.InputParams = meta.UserParams{config.JsonInput: &meta.UserParamValue{Value: "test.json", HasParsed: true}}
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

	ctx.InputParams = meta.UserParams{"jsonInPut": &meta.UserParamValue{Value: "test.json", HasParsed: true}}
	result, err = isJsonInput(ctx)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.False(t, result)

	ctx.InputParams = meta.UserParams{config.JsonInputWithCli: &meta.UserParamValue{Value: "test.json", HasParsed: true}}
	result, err = isJsonInput(ctx)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.True(t, result)

	ctx.InputParams = meta.UserParams{config.JsonInputWithCli: &meta.UserParamValue{Value: util.NullString, HasParsed: true}}
	result, err = isJsonInput(ctx)
	assert.NotNil(t, err)
	assert.True(t, result)

	ctx.InputParams = meta.UserParams{"key": &meta.UserParamValue{Value: "value", HasParsed: true}}
	result, err = isJsonInput(ctx)
	assert.Nil(t, err)
	assert.False(t, result)
}

func TestCheckRequiredParam(t *testing.T) {
	ctx := model.InitializeMiddleContext(&config.Conf{Offline: util.FalseStr, Language: util.LangCn}, &config.Profile{})
	ctx.Command.Service = "IAM"
	ctx.Command.Operation = "KeystoneCreateUserTokenByPassword/v3"
	ctx.Command.IsMultipleVersion = false
	ctx.InputParams = meta.UserParams{
		"X-Access-Token":     &meta.UserParamValue{Value: "v2", HasParsed: true},
		config.RegionWithCli: &meta.UserParamValue{Value: "cn-north-7", HasParsed: true},
	}
	region, regionKey, err := getRegionForYaml(ctx)
	if err != nil {
		return
	}
	err = constructCommand(ctx.Command, region, regionKey)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	err = checkRequiredParam(ctx)
	if err != nil {
		assert.Contains(t, err.Error(), "缺少必填参数:\nauth.identity.methods.[N]\nauth.identity.password.user.domain.name\nauth.identity.password.user.name\nauth.identity.password.user.password")
	}

	ctx.InputParams["auth.identity.methods.1"] = &meta.UserParamValue{Value: "password", HasParsed: true}
	ctx.InputParams["auth.identity.password.user.domain.name"] = &meta.UserParamValue{Value: "test01", HasParsed: true}
	ctx.InputParams["auth.identity.password.user.name"] = &meta.UserParamValue{Value: "test02", HasParsed: true}
	ctx.InputParams["auth.identity.password.user.password"] = &meta.UserParamValue{Value: "test03", HasParsed: true}
	ctx.InputParams["region"] = &meta.UserParamValue{Value: "cn-north-7", HasParsed: true}
	assert.Nil(t, checkRequiredParam(ctx))

	delete(ctx.InputParams, "auth.identity.password.user.name")
	err = checkRequiredParam(ctx)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, "auth.identity.password.user.name")))

	ctx.InputParams = meta.UserParams{}
	ctx.Command.Definition.Params = append(ctx.Command.Definition.Params, []meta.InnerParam{{Required: true, Position: string(model.Body), ParamName: "test01"},
		{Required: true, Position: string(model.Body), ParamName: "test02"}, {Required: true, Position: string(model.Body), ParamName: "test03"},
		{Required: true, Position: string(model.Body), ParamName: "test04"}, {Required: true, Position: string(model.Body), ParamName: "test05"},
		{Required: true, Position: string(model.Body), ParamName: "test06"}, {Required: true, Position: string(model.Header), ParamName: util.HeaderContentType}}...)
	err = checkRequiredParam(ctx)
	assert.NotNil(t, err)
	if err != nil {
		assert.Contains(t, err.Error(), config.Ellipsis)
	}
	ctx.InputParams[config.JsonInput] = &meta.UserParamValue{Value: "test.json"}
	assert.Nil(t, checkRequiredParam(ctx))

	ctx.InputParams[config.JsonInput].Value = util.NullString
	err = checkRequiredParam(ctx)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_PARAM_VALUE_IS_EMPTY_ERROR, config.JsonInput)))
}

func TestCheckAndSetParamValue(t *testing.T) {
	params := []string{
		"--body.external_fields.paramJson={\"id\":\"123\",\"name\":\"123\"}",
		"--external_fields.timestamps=7",
		"--external_fields.id=\"home\"",
	}
	var upItem interface{}
	upItemMap := make(map[string]interface{}, len(params))
	innerParam := meta.InnerParam{ParamName: "external_fields.{*}", Required: false,
		Position: model.ParamPositionBody, ParamType: "object", Usage: "根据用户自定义数据类型,填入相应的数值。"}
	for index := 0; index < len(params); index++ {
		inputKey, inputValue := model.GetParamDetail(params[index])
		paramValue := &meta.UserParamValue{Value: inputValue, HasParsed: true}
		if upItemMap != nil {
			upItem = upItemMap
		}
		upItemMap[inputKey] = util.NullString
		err := checkAndSetParamValue(&upItem, 0, inputKey, paramValue, innerParam)
		assert.Nil(t, err)
		if err != nil {
			return
		}
	}
	assert.Equal(t, "123", upItemMap["body.external_fields.paramJson"].(map[string]interface{})["id"])

	innerParam.ParamType = util.ParamTypeNonFlag + string(model.StringType)
	err := checkAndSetParamValue(&upItem, 0, "testKey", &meta.UserParamValue{Value: "testValue", HasParsed: true}, innerParam)
	assert.Nil(t, err)

	upItem = "test"
	err = checkAndSetParamValue(&upItem, 0, "testKey", &meta.UserParamValue{Value: "testValue", HasParsed: true}, innerParam)
	util.EqualError(t, err, util.GetMessageWithTwoParam(util.MSG_PARAM_UNSUPPORT_TYPE_ERROR, "testKey", innerParam.ParamType))
}

func TestCheckAndSetParamValueArray(t *testing.T) {
	var upItem interface{}
	params := []string{"--1.1=test01", "--1.2=test02", "--1.3=数组嵌套测试01", "--2.1=数组嵌套测试02"}
	upItemArray := []interface{}{
		[]interface{}{util.NullString, util.NullString, util.NullString},
		[]interface{}{util.NullString},
	}
	innerParam := meta.InnerParam{ParamName: "[N].[N]", Required: false,
		Position: model.ParamPositionBody, ParamType: "array<array<string>>", Usage: "数组嵌套参数类型。"}
	var keys []string
	var splitParamKey []string
	var lastIndex int
	var currentIndex int
	var lastKey string
	var err error
	for index := 0; index < len(params); index++ {
		input := params[index]
		inputKey, inputValue := model.GetParamDetail(input)
		paramValue := &meta.UserParamValue{Value: inputValue, HasParsed: true}
		keys = strings.Split(inputKey, util.Separator)
		splitParamKey = strings.Split("body."+innerParam.ParamName, util.Separator)
		lastKey = getKeyFromKeys(keys, splitParamKey)
		lastIndex, err = strconv.Atoi(lastKey)
		assert.Nil(t, err)
		if err != nil {
			return
		}
		if upItemArray != nil {
			upItem = upItemArray[lastIndex-1]
		}
		currentIndex, err = strconv.Atoi(keys[len(keys)-1])
		assert.Nil(t, err)
		if err != nil {
			return
		}
		err = checkAndSetParamValue(&upItem, currentIndex, lastKey, paramValue, innerParam)
		assert.Nil(t, err)
		if err != nil {
			return
		}
	}
	assert.Equal(t, "test01", upItemArray[0].([]interface{})[0])
	assert.Equal(t, "test02", upItemArray[0].([]interface{})[1])
	assert.Equal(t, "数组嵌套测试01", upItemArray[0].([]interface{})[2])
	assert.Equal(t, "数组嵌套测试02", upItemArray[1].([]interface{})[0])
}

func TestGetAndCheckArrayIdx(t *testing.T) {
	result, err := getAndCheckArrayIdx("pathParams", "1")
	assert.Nil(t, err)
	assert.Equal(t, 1, result)
	result, err = getAndCheckArrayIdx("pathParams", "-1")
	assert.NotNil(t, err)
	assert.Equal(t, -1, result)
	result, err = getAndCheckArrayIdx("pathParams", "0")
	assert.NotNil(t, err)
	assert.Equal(t, 0, result)
	result, err = getAndCheckArrayIdx("pathParams", "000010")
	assert.Nil(t, err)
	assert.Equal(t, 10, result)
	result, err = getAndCheckArrayIdx("pathParams", "test")
	assert.NotNil(t, err)
	assert.Equal(t, 0, result)
}

func TestGetContentTypeParam(t *testing.T) {
	headersParams := meta.UserParams{
		"Content-Type": &meta.UserParamValue{Value: "\"application/json\"", HasParsed: true},
		"X-Domain-Id":  &meta.UserParamValue{Value: "1232456789990998", HasParsed: true},
	}

	ok := getContentTypeParam(headersParams)
	assert.True(t, ok)
	delete(headersParams, "Content-Type")
	ok = getContentTypeParam(headersParams)
	assert.False(t, ok)
}

func TestHasDuplicateParam(t *testing.T) {
	err := hasDuplicateParam([]string{"--cli-region=XXX"})
	assert.Nil(t, err)

	params := []string{"--cli-region=XXX", "-y", "--debug", "--cli-project-id=XXX"}
	err = hasDuplicateParam(params)
	assert.Nil(t, err)

	params = []string{"--cli-region=region2", "--cli-project-id=project", "--cli-region=region1"}
	err = hasDuplicateParam(params)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_RESERVED_PARAM_WITH_CLI_DUPLICATE_ERROR, "cli-region", util.GetSupportUrl(util.JsonInputSupport))))

	params = []string{"--server_id=XXX", "--debug", "--server_id=XXX"}
	err = hasDuplicateParam(params)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_PARAM_DUPLICATE_ERROR, "server_id")))

	params = []string{"--region=XXX", "--debug", "--region=XXX"}
	err = hasDuplicateParam(params)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithThreeParam(util.MSG_RESERVED_PARAM_DUPLICATE_ERROR, config.Region, config.ReservedParamLib[config.Region], util.CliName)))

	params = []string{"--download-path=\"C:\\Downloads\\aa\\ --cli-region=\"br-iaas-odin1\"", "--X-Access-Token=abcdefghj"}
	err = hasDuplicateParam(params)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessage(util.MSG_SPEIC_QUOTE_ERROR)))

	params = []string{"--download-path=\"C:\\Downloads\\aa\\ --cli-region=\"br-iaas-odin1\"", "--secret-key=abcdefghj"}
	err = hasDuplicateParam(params)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessage(util.MSG_SPEIC_QUOTE_ERROR)))

	params = []string{"--cli-region=XXX", "--debug", "--debug", "--cli-project-id=XXX"}
	err = hasDuplicateParam(params)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_PARAM_DUPLICATE_ERROR, "--debug")))
}

func TestHandleDuplicateParamError(t *testing.T) {
	util.Environment = util.ECloudEnv
	err := handleDuplicateParamError(config.RegionWithCli)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_RESERVED_PARAM_WITH_CLI_DUPLICATE_ERROR_FOR_ECLOUD, config.RegionWithCli)))
	util.Environment = util.BetaEnv
	err = handleDuplicateParamError(config.RegionWithCli)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_RESERVED_PARAM_WITH_CLI_DUPLICATE_ERROR, config.RegionWithCli, util.GetSupportUrl(util.JsonInputSupport))))
	err = handleDuplicateParamError(config.Region)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithThreeParam(util.MSG_RESERVED_PARAM_DUPLICATE_ERROR, config.Region, config.ReservedParamLib[config.Region], util.CliName)))
	err = handleDuplicateParamError("test")
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_PARAM_DUPLICATE_ERROR, "test")))
}

func TestPreProcessCommand(t *testing.T) {
	inputCommandStr1 := []string{util.CliShortName, "--debug", "--cli-region=XXX", "HWCloudCliTest", "ShowServer", "--server_id=XXXX"}
	preProcessCommand(inputCommandStr1)
	assert.Equal(t, []string{util.CliShortName, "HWCloudCliTest", "ShowServer", "--debug", "--cli-region=XXX", "--server_id=XXXX"}, inputCommandStr1)

	inputCommandStr2 := []string{util.CliShortName, "--debug", "--cli-region=XXX", "--output=XXX", "HWCloudCliTest", "ShowServer", "--server_id=XXXX"}
	preProcessCommand(inputCommandStr2)
	assert.Equal(t, []string{util.CliShortName, "HWCloudCliTest", "ShowServer", "--output=XXX", "--debug", "--cli-region=XXX", "--server_id=XXXX"}, inputCommandStr2)

	inputCommandStr3 := []string{util.CliShortName, "--debug", "--cli-region=XXX", "--cli-project-id=XXX"}
	preProcessCommand(inputCommandStr3)
	assert.Equal(t, []string{util.CliShortName, "--debug", "--cli-region=XXX", "--cli-project-id=XXX"}, inputCommandStr3)
}

func TestRemoveSystemParam(t *testing.T) {
	inputParams := meta.UserParams{util.ParamDebug: &meta.UserParamValue{Value: util.NullString, HasParsed: true}}
	removeSystemParam(inputParams, util.ParamDebug)
	assert.Len(t, inputParams, 0)

	inputParams = meta.UserParams{model.Yes: &meta.UserParamValue{Value: util.NullString, HasParsed: true}}
	removeSystemParam(inputParams, model.Yes)
	assert.Len(t, inputParams, 0)

	inputParams = meta.UserParams{util.ParamDryRun: &meta.UserParamValue{Value: util.NullString, HasParsed: true}}
	removeSystemParam(inputParams, util.ParamDryRun)
	assert.Len(t, inputParams, 0)

	inputParams = meta.UserParams{
		model.Yes:        &meta.UserParamValue{Value: util.NullString, HasParsed: true},
		util.ParamDryRun: &meta.UserParamValue{Value: util.NullString, HasParsed: true},
		util.ParamDebug:  &meta.UserParamValue{Value: util.NullString, HasParsed: true},
	}
	removeSystemParam(inputParams, model.Yes, util.ParamDryRun, util.ParamDebug)
	assert.Len(t, inputParams, 0)
}

func TestSetCliIsMutual(t *testing.T) {
	cmd := []string{util.CliShortName, "HWCloudCliTest", "CreateDbUser"}
	SetCliIsMutual(cmd)
	assert.False(t, util.IsMutual)

	cmd = []string{util.CliShortName, "HWCloudCliTest", "CreateDbUser", "-y"}
	SetCliIsMutual(cmd)
	assert.True(t, util.IsMutual)

	cmd = []string{util.CliShortName, "HWCloudCliTest", "CreateDbUser", "-Y"}
	SetCliIsMutual(cmd)
	assert.True(t, util.IsMutual)
}

func TestIsSpecialCategory(t *testing.T) {
	result := isSpecialCategory("test")
	assert.False(t, result)
	result = isSpecialCategory("软件开发服务")
	assert.True(t, result)
	result = isSpecialCategory("DevCloud")
	assert.True(t, result)
}

func TestCheckCompParamFormatAndDup(t *testing.T) {
	complete := &Complete{Parameter: []string{"--lang=", model.ParamHelp}, CurrentArgs: "--lang"}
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
