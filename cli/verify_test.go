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
	cliContext.Options = meta.InputParams{}
	err := checkAndSetOutputParams(cliContext.Command, cliContext.Options)
	assert.Nil(t, err)

	cliContext.Options[config.Region] = &meta.InputParamValue{Value: "br-iaas-odin1", HasParsed: true}
	err = checkAndSetOutputParams(cliContext.Command, cliContext.Options)
	assert.Nil(t, err)

	cliContext.Options[config.OutputColsWithCli] = &meta.InputParamValue{Value: util.NullString, HasParsed: true}
	cliContext.Options[config.OutputRowsWithCli] = &meta.InputParamValue{Value: "ListAllMyBucketsResult.Buckets.Bucket[0]", HasParsed: true}
	err = checkAndSetOutputParams(cliContext.Command, cliContext.Options)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_PARAM_INVALID_ERROR, config.OutputColsWithCli)))

	cliContext.Options[config.OutputColsWithCli].Value = "Name,CreationDate"
	err = checkAndSetOutputParams(cliContext.Command, cliContext.Options)
	assert.Nil(t, err)

	cliContext.Options[config.OutputNum] = &meta.InputParamValue{Value: "test", HasParsed: true}
	err = checkAndSetOutputParams(cliContext.Command, cliContext.Options)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_CONFIG_ENUM_UNSUPPORT_ERROR, cliContext.Command.Output.TableNumKey, util.BracketSliceToString(config.BoolValueList))))

	cliContext.Options[config.OutputNum].Value = util.TrueStr
	err = checkAndSetOutputParams(cliContext.Command, cliContext.Options)
	assert.Nil(t, err)
	assert.Equal(t, util.TableFormat, cliContext.Command.Output.OutputFormat)
	assert.Equal(t, cliContext.Options[config.OutputRowsWithCli].Value, cliContext.Command.Output.FilterExpression)
	assert.Equal(t, []string{"No.", "Name", "CreationDate"}, cliContext.Command.Output.Fields)

	cliContext.Options[config.JsonFilter] = &meta.InputParamValue{Value: "vpcs[0].id", HasParsed: true}
	err = checkAndSetOutputParams(cliContext.Command, cliContext.Options)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessage(util.MSG_OUTPUT_FORMAT_DUPLICATE_ERROR)))

	delete(cliContext.Options, config.OutputColsWithCli)
	delete(cliContext.Options, config.OutputRowsWithCli)
	delete(cliContext.Options, config.OutputNum)
	err = checkAndSetOutputParams(cliContext.Command, cliContext.Options)
	assert.Nil(t, err)
	assert.Equal(t, util.RawFormat, cliContext.Command.Output.OutputFormat)
	assert.Equal(t, cliContext.Options[config.JsonFilter].Value, cliContext.Command.Output.FilterExpression)

	cliContext.Options[config.QueryWithCli] = &meta.InputParamValue{Value: "vpcs[]", HasParsed: true}
	err = checkAndSetOutputParams(cliContext.Command, cliContext.Options)
	assert.Nil(t, err)
	assert.Equal(t, util.JsonFormat, cliContext.Command.Output.QueryOutput.Format)
	assert.Equal(t, cliContext.Options[config.QueryWithCli].Value, cliContext.Command.Output.QueryOutput.Query)

	cliContext.Options[config.OutputWithCli] = &meta.InputParamValue{Value: "test", HasParsed: true}
	cliContext.Options[config.OutputColsWithCli] = &meta.InputParamValue{Value: "vpcs[0].name", HasParsed: true}
	err = checkAndSetOutputParams(cliContext.Command, cliContext.Options)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_CONFIG_ENUM_UNSUPPORT_ERROR, util.OutputWithCli, util.BracketSliceToString(config.OutputFormatList))))
}

func getAndConstructCommandForTest(serviceCmd []string) (*model.Command, meta.InputParams, error) {
	ctx := model.InitializeMiddleContext(&config.Conf{Offline: util.FalseStr, Language: util.LangCn,
		Configuration: &config.Configuration{}}, nil)
	testParams, err := buildInputParamMapAndCommand(ctx.Command, serviceCmd)
	if err != nil {
		return ctx.Command, testParams, err
	}
	ctx.InputParams = testParams
	region, regionKey, err := getRegionForYaml(ctx)
	if err != nil {
		return ctx.Command, testParams, err
	}
	err = constructCommand(ctx.Command, region, regionKey)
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

	command.Definition.Params = append(command.Definition.Params, meta.InnerParam{Position: string(model.Path), Required: true, ParamName: pathDomainId})
	temp := config.IsGlobalService
	config.IsGlobalService = true
	params = getRequiredParams(command)
	assert.Len(t, params, 5)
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
	innerParam := meta.InnerParam{ParamName: strings.ToLower(config.XAuthToken), Position: model.ParamPositionHeader}
	whitelist := isInParamWhitelist(innerParam, "Test")
	assert.True(t, whitelist)

	innerParam = meta.InnerParam{ParamName: model.Authorization, Position: model.ParamPositionHeader}
	whitelist = isInParamWhitelist(innerParam, "Test")
	assert.True(t, whitelist)

	innerParam = meta.InnerParam{ParamName: model.Date, Position: model.ParamPositionHeader}
	whitelist = isInParamWhitelist(innerParam, "Test")
	assert.True(t, whitelist)

	innerParam = meta.InnerParam{ParamName: util.HeaderContentType, Position: model.ParamPositionHeader}
	whitelist = isInParamWhitelist(innerParam, "Test")
	assert.True(t, whitelist)

	innerParam = meta.InnerParam{ParamName: strings.ToLower(config.XAuthToken), Position: model.ParamPositionPath}
	whitelist = isInParamWhitelist(innerParam, "Test")
	assert.False(t, whitelist)

	innerParam = meta.InnerParam{ParamName: model.UserProjectId, Position: model.ParamPositionPath}
	whitelist = isInParamWhitelist(innerParam, "Test")
	assert.True(t, whitelist)

	innerParam = meta.InnerParam{ParamName: model.UserProjectId, Position: model.ParamPositionPath}
	whitelist = isInParamWhitelist(innerParam, "DevCloud")
	assert.False(t, whitelist)

	innerParam = meta.InnerParam{ParamName: model.UserProjectId, Position: model.ParamPositionHeader}
	whitelist = isInParamWhitelist(innerParam, "Test")
	assert.False(t, whitelist)

	innerParam = meta.InnerParam{ParamName: config.SystemProjectId, Position: model.ParamPositionPath}
	whitelist = isInParamWhitelist(innerParam, "Test")
	assert.False(t, whitelist)

	itemGlobal := config.IsGlobalService
	config.IsGlobalService = true
	innerParam = meta.InnerParam{ParamName: "domain_id", Position: model.ParamPositionPath}
	whitelist = isInParamWhitelist(innerParam, "Test")
	assert.True(t, whitelist)
	config.IsGlobalService = itemGlobal

	innerParam = meta.InnerParam{ParamName: "domain_id", Position: model.ParamPositionHeader}
	whitelist = isInParamWhitelist(innerParam, "Test")
	assert.False(t, whitelist)
}

func TestIsJsonInput(t *testing.T) {
	ctx := model.InitializeMiddleContext(&config.Conf{Offline: util.FalseStr, Language: util.LangCn}, &config.Profile{})
	ctx.Command.IsAutoComplete = false
	ctx.InputParams = meta.InputParams{config.JsonInput: &meta.InputParamValue{Value: "test.json", HasParsed: true}}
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

	ctx.InputParams = meta.InputParams{"jsonInPut": &meta.InputParamValue{Value: "test.json", HasParsed: true}}
	result, err = isJsonInput(ctx)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.False(t, result)

	ctx.InputParams = meta.InputParams{config.JsonInputWithCli: &meta.InputParamValue{Value: "test.json", HasParsed: true}}
	result, err = isJsonInput(ctx)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.True(t, result)

	ctx.InputParams = meta.InputParams{config.JsonInputWithCli: &meta.InputParamValue{Value: util.NullString, HasParsed: true}}
	result, err = isJsonInput(ctx)
	assert.NotNil(t, err)
	assert.True(t, result)

	ctx.InputParams = meta.InputParams{"paramKey": &meta.InputParamValue{Value: "paramValue", HasParsed: true}}
	result, err = isJsonInput(ctx)
	assert.Nil(t, err)
	assert.False(t, result)
}

func TestCheckRequiredParam(t *testing.T) {
	ctx := model.InitializeMiddleContext(&config.Conf{Offline: util.FalseStr, Language: util.LangCn}, &config.Profile{})
	ctx.Command.Service = "IAM"
	ctx.Command.Operation = "KeystoneCreateUserTokenByPassword/v3"
	ctx.Command.IsMultipleVersion = false
	ctx.InputParams = meta.InputParams{
		"X-Access-Token":     &meta.InputParamValue{Value: "v2", HasParsed: true},
		config.RegionWithCli: &meta.InputParamValue{Value: "cn-north-7", HasParsed: true},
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
		assert.Contains(t, err.Error(), "缺少必填参数:\n"+identityMethods+util.Separator+util.ParamArray+"\n"+identityDomainName+"\n"+identityUserName+"\n"+identityPassword)
	}

	ctx.InputParams[identityMethods+".1"] = &meta.InputParamValue{Value: passwordMethod, HasParsed: true}
	ctx.InputParams[identityDomainName] = &meta.InputParamValue{Value: "testDomainName", HasParsed: true}
	ctx.InputParams[identityUserName] = &meta.InputParamValue{Value: "testUserName", HasParsed: true}
	ctx.InputParams[identityPassword] = &meta.InputParamValue{Value: "testPassword", HasParsed: true}
	ctx.InputParams[config.Region] = &meta.InputParamValue{Value: "cn-north-7", HasParsed: true}
	assert.Nil(t, checkRequiredParam(ctx))

	delete(ctx.InputParams, identityUserName)
	err = checkRequiredParam(ctx)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, identityUserName)))

	ctx.InputParams = meta.InputParams{}
	ctx.Command.Definition.Params = append(ctx.Command.Definition.Params, []meta.InnerParam{{Required: true, Position: model.ParamPositionBody, ParamName: "test01"},
		{Required: true, Position: string(model.Body), ParamName: "test02"}, {Required: true, Position: model.ParamPositionBody, ParamName: "test03"},
		{Required: true, Position: string(model.Body), ParamName: "test04"}, {Required: true, Position: model.ParamPositionBody, ParamName: "test05"},
		{Required: true, Position: string(model.Body), ParamName: "test06"}, {Required: true, Position: model.ParamPositionHeader, ParamName: util.HeaderContentType}}...)
	err = checkRequiredParam(ctx)
	assert.NotNil(t, err)
	if err != nil {
		assert.Contains(t, err.Error(), config.Ellipsis)
	}
	ctx.InputParams[config.JsonInput] = &meta.InputParamValue{Value: "test.json"}
	assert.Nil(t, checkRequiredParam(ctx))

	ctx.InputParams[config.JsonInput].Value = util.NullString
	err = checkRequiredParam(ctx)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_PARAM_VALUE_IS_EMPTY_ERROR, config.JsonInput)))
}

func TestCheckAndSetParamValue(t *testing.T) {
	params := []string{"--external_fields.paramJson={\"id\":\"123\",\"name\":\"123\"}",
		"--external_fields.timestamps=7", "--external_fields.id=\"home\""}
	var upItem interface{}
	upItemMap := map[string]interface{}{"body": map[string]interface{}{"external_fields": map[string]interface{}{}}}
	bp := &tMatchBodyParser{apiParam: meta.InnerParam{ParamName: "external_fields." + util.ParamObject, Required: false,
		Position: model.ParamPositionBody, ParamType: "object", Usage: "根据用户自定义数据类型,填入相应的数值。"}}
	var ok bool
	for index := 0; index < len(params); index++ {
		inputKey, inputValue := model.GetParamDetail(params[index])
		bp.paramValue = &meta.InputParamValue{Value: inputValue, HasParsed: true}
		bp.paramKey = addBodyPrefix(inputKey)
		bp.setSplit()
		upItem, ok = upItemMap["body"].(map[string]interface{})["external_fields"].(map[string]interface{})
		if !ok {
			return
		}
		err := bp.checkAndSetValue(&(upItem), 0)
		assert.Nil(t, err)
		if err != nil {
			return
		}
		assert.NotNil(t, upItem.(map[string]interface{})[strings.TrimPrefix(inputKey, "external_fields.")])
	}
	assert.Equal(t, "123", upItemMap["body"].(map[string]interface{})["external_fields"].(map[string]interface{})["paramJson"].(map[string]interface{})["id"])

	bp.apiParam.ParamType = util.ParamTypeNonFlag + string(model.StringType)
	bp.paramKey = addBodyPrefix("external_fields.testKey")
	bp.paramValue = &meta.InputParamValue{Value: "testValue", HasParsed: true}
	bp.setSplit()
	upItem, ok = upItemMap["body"].(map[string]interface{})["external_fields"].(map[string]interface{})
	if !ok {
		return
	}
	err := bp.checkAndSetValue(&upItem, 0)
	assert.Nil(t, err)
	assert.NotNil(t, upItem.(map[string]interface{})["testKey"])
	upItem = "test"
	err = bp.checkAndSetValue(&upItem, 0)
	assert.EqualError(t, err, util.GetMessageWithTwoParam(util.MSG_PARAM_UNSUPPORT_TYPE_ERROR, "external_fields.testKey", bp.apiParam.ParamType))
}

func TestCheckAndSetValue_Array(t *testing.T) {
	var upItem interface{}
	params := []string{"--1.1=test01", "--1.2=test02", "--1.3=数组嵌套测试01", "--2.1=数组嵌套测试02"}
	upItemArray := []interface{}{
		[]interface{}{util.NullString, util.NullString, util.NullString},
		[]interface{}{util.NullString}}
	bp := &tMatchBodyParser{apiParam: meta.InnerParam{ParamName: util.ParamArray + util.Separator + util.ParamArray, Required: false,
		Position: model.ParamPositionBody, ParamType: "array<array<string>>", Usage: "数组嵌套参数类型。"}}
	var lastIndex int
	var currentIndex int
	var lastKey string
	var err error
	for index := 0; index < len(params); index++ {
		input := params[index]
		inputKey, inputValue := model.GetParamDetail(input)
		bp.paramKey = addBodyPrefix(inputKey)
		bp.paramValue = &meta.InputParamValue{Value: inputValue, HasParsed: true}
		bp.setSplit()
		lastKey = getTotalMatchKeyFromKeys(bp.inputSpt, bp.apiParamSpt)
		lastIndex, err = strconv.Atoi(lastKey)
		assert.Nil(t, err)
		if err != nil {
			return
		}
		if upItemArray != nil {
			upItem = upItemArray[lastIndex-1]
		}
		currentIndex, err = strconv.Atoi(bp.inputSpt[len(bp.inputSpt)-1])
		assert.Nil(t, err)
		if err != nil {
			return
		}
		err = bp.checkAndSetValue(&upItem, currentIndex)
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
	result, err = getAndCheckArrayIdx("pathParams", "010")
	assert.Nil(t, err)
	assert.Equal(t, 10, result)
	result, err = getAndCheckArrayIdx("pathParams", "test")
	assert.NotNil(t, err)
	assert.Equal(t, 0, result)
}

func TestGetContentTypeParam(t *testing.T) {
	headersParams := meta.InputParams{
		"Content-Type": &meta.InputParamValue{Value: "\"application/json\"", HasParsed: true},
		"X-Domain-Id":  &meta.InputParamValue{Value: "testDomainId", HasParsed: true},
	}

	ok := getContentTypeParam(headersParams)
	assert.True(t, ok)
	delete(headersParams, "Content-Type")
	ok = getContentTypeParam(headersParams)
	assert.False(t, ok)
}

func TestHasDuplicateParam(t *testing.T) {
	err := hasDuplicateParam([]string{util.ParamPrefix + config.RegionWithCli + util.EqualSign + "test"})
	assert.Nil(t, err)

	params := []string{util.ParamPrefix + config.RegionWithCli + util.EqualSign + "test", "-y", "--debug", util.ParamPrefix + config.SystemProjectIdWithCli + util.EqualSign + "test"}
	err = hasDuplicateParam(params)
	assert.Nil(t, err)

	params = []string{util.ParamPrefix + config.RegionWithCli + util.EqualSign + "test2", util.ParamPrefix + config.SystemProjectIdWithCli + util.EqualSign + "test", util.ParamPrefix + config.RegionWithCli + util.EqualSign + "test1"}
	err = hasDuplicateParam(params)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_RESERVED_PARAM_WITH_CLI_DUPLICATE_ERROR, config.RegionWithCli, util.GetSupportUrl(util.JsonInputSupport))))

	params = []string{"--server_id=XXX", "--debug", "--server_id=XXX"}
	err = hasDuplicateParam(params)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_PARAM_DUPLICATE_ERROR, "server_id")))

	params = []string{util.ParamPrefix + config.Region + util.EqualSign + "test1", "--debug", util.ParamPrefix + config.Region + util.EqualSign + "test2"}
	err = hasDuplicateParam(params)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithThreeParam(util.MSG_RESERVED_PARAM_DUPLICATE_ERROR, config.Region, config.ReservedParamLib[config.Region], util.CliName)))

	params = []string{"--download-path=\"C:\\Downloads\\aa\\ --cli-region=\"br-iaas-odin1\"", "--X-Access-Token=abcdefghj"}
	err = hasDuplicateParam(params)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessage(util.MSG_SPEIC_QUOTE_ERROR)))

	params = []string{"--download-path=\"C:\\Downloads\\aa\\ --cli-region=\"br-iaas-odin1\"", util.ParamPrefix + config.SecretKey + util.EqualSign + "test"}
	err = hasDuplicateParam(params)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessage(util.MSG_SPEIC_QUOTE_ERROR)))

	params = []string{util.ParamPrefix + config.RegionWithCli + util.EqualSign + "test", "--debug", "--debug", util.ParamPrefix + config.SystemProjectIdWithCli + util.EqualSign + "test"}
	err = hasDuplicateParam(params)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_PARAM_DUPLICATE_ERROR, "--debug")))
}

func TestHandleDuplicateParamError(t *testing.T) {
	util.Environment = "ecloud"
	err := handleDuplicateParamError(config.RegionWithCli)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_RESERVED_PARAM_WITH_CLI_DUPLICATE_ERROR_FOR_ECLOUD, config.RegionWithCli)))
	util.Environment = "beta"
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
	inputParams := meta.InputParams{util.ParamDebug: &meta.InputParamValue{Value: util.NullString, HasParsed: true}}
	removeSystemParam(inputParams, util.ParamDebug)
	assert.Len(t, inputParams, 0)

	inputParams = meta.InputParams{model.Yes: &meta.InputParamValue{Value: util.NullString, HasParsed: true}}
	removeSystemParam(inputParams, model.Yes)
	assert.Len(t, inputParams, 0)

	inputParams = meta.InputParams{util.ParamDryRun: &meta.InputParamValue{Value: util.NullString, HasParsed: true}}
	removeSystemParam(inputParams, util.ParamDryRun)
	assert.Len(t, inputParams, 0)

	inputParams = meta.InputParams{
		model.Yes:        &meta.InputParamValue{Value: util.NullString, HasParsed: true},
		util.ParamDryRun: &meta.InputParamValue{Value: util.NullString, HasParsed: true},
		util.ParamDebug:  &meta.InputParamValue{Value: util.NullString, HasParsed: true},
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
