// Copyright (c) Huawei Technologies Co., Ltd. 2020-2022. All rights reserved.
package cli

import (
    "bytes"
    "fmt"
    "github.com/stretchr/testify/assert"
    "hwcloudcli/config"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "strconv"
    "strings"
    "testing"
    "time"
)

func TestCheckParamFormat(t *testing.T) {
    var param string
    var result bool
    param = "--cli-region=cn-north-1"
    result = checkParamFormat(param)
    assert.True(t, result)

    param = paramHelp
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

func TestIsParam(t *testing.T) {
    result := isParam("--debug")
    assert.True(t, result)
    result = isParam("---debug")
    assert.True(t, result)
    result = isParam("-debug")
    assert.False(t, result)
}

func TestIsHelpParam(t *testing.T) {
    result := isHelpParam("--HELP")
    assert.True(t, result)
    result = isHelpParam(paramHelp)
    assert.True(t, result)
    result = isHelpParam("--Help")
    assert.True(t, result)
    result = isHelpParam("--debug")
    assert.False(t, result)
}

func TestIsNoValueParam(t *testing.T) {
    result := isNoValueParam("--HELP")
    assert.True(t, result)
    result = isNoValueParam("-y")
    assert.True(t, result)
    result = isNoValueParam("--Clear")
    assert.True(t, result)
    result = isNoValueParam("--debug")
    assert.True(t, result)
    result = isNoValueParam("--test")
    assert.False(t, result)
}

func TestGetParamDetail(t *testing.T) {
    paramKey, paramValue := getParamDetail("--HELP")
    assert.Equal(t, "--HELP", paramKey)
    assert.Equal(t, util.NullString, paramValue)
    paramKey, paramValue = getParamDetail("-y")
    assert.Equal(t, "-y", paramKey)
    assert.Equal(t, util.NullString, paramValue)
    paramKey, paramValue = getParamDetail("--key=")
    assert.Equal(t, paramValue, util.NullString)
    assert.Equal(t, "key", paramKey)
    paramKey, paramValue = getParamDetail("--=")
    assert.Equal(t, "--=", paramKey)
    assert.Equal(t, util.NullString, paramValue)
    paramKey, paramValue = getParamDetail("--key=\"\"")
    assert.Equal(t, "key", paramKey)
    assert.Equal(t, "\"\"", paramValue)
    paramKey, paramValue = getParamDetail("--key=value")
    assert.Equal(t, "key", paramKey)
    assert.Equal(t, "value", paramValue)
    paramKey, paramValue = getParamDetail("--key= value")
    assert.Equal(t, "key", paramKey)
    assert.Equal(t, " value", paramValue)
    paramKey, paramValue = getParamDetail("--key")
    assert.Equal(t, "key", paramKey)
    assert.Equal(t, util.NullString, paramValue)
}

func TestGetItemValueByName(t *testing.T) {
    var inputs []string
    value := getItemValueByName(inputs, paramPositionPath)
    assert.Equal(t, util.NullString, value)
    inputs = append(inputs, "--query=aabb")
    value = getItemValueByName(inputs, paramPositionQuery)
    assert.Equal(t, "aabb", value)
}

func TestCheckAndSetOutputParams(t *testing.T) {
    cliContext := initializeNewCLIContext()
    cliContext.options = meta.UserParams{}
    err := checkAndSetOutputParams(cliContext.options, cliContext.command)
    assert.Nil(t, err)

    cliContext.options[config.Region] = &meta.UserParamValue{Value: "br-iaas-odin1", HasParsed: true}
    err = checkAndSetOutputParams(cliContext.options, cliContext.command)
    assert.Nil(t, err)

    cliContext.options[config.OutputColsWithCli] = &meta.UserParamValue{Value: util.NullString, HasParsed: true}
    cliContext.options[config.OutputRowsWithCli] = &meta.UserParamValue{Value: "ListAllMyBucketsResult.Buckets.Bucket[0]", HasParsed: true}
    err = checkAndSetOutputParams(cliContext.options, cliContext.command)
    util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_PARAM_INVALID_ERROR, config.OutputColsWithCli)))

    cliContext.options[config.OutputColsWithCli].Value = "Name,CreationDate"
    err = checkAndSetOutputParams(cliContext.options, cliContext.command)
    assert.Nil(t, err)

    cliContext.options[config.OutputNum] = &meta.UserParamValue{Value: "test", HasParsed: true}
    err = checkAndSetOutputParams(cliContext.options, cliContext.command)
    util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_CONFIG_ENUM_UNSUPPORT_ERROR, cliContext.command.Output.TableNumKey, config.BracketSliceToString(config.BoolValueList))))

    cliContext.options[config.OutputNum].Value = util.TrueStr
    err = checkAndSetOutputParams(cliContext.options, cliContext.command)
    assert.Nil(t, err)
    assert.Equal(t, util.TableFormat, cliContext.command.Output.OutputFormat)
    assert.Equal(t, cliContext.options[config.OutputRowsWithCli].Value, cliContext.command.Output.FilterExpression)
    assert.Equal(t, []string{"No.", "Name", "CreationDate",}, cliContext.command.Output.Fields)

    cliContext.options[config.JsonFilter] = &meta.UserParamValue{Value: "vpcs[0].id", HasParsed: true}
    err = checkAndSetOutputParams(cliContext.options, cliContext.command)
    util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessage(util.MSG_OUTPUT_FORMAT_DUPLICATE_ERROR)))

    delete(cliContext.options, config.OutputColsWithCli)
    delete(cliContext.options, config.OutputRowsWithCli)
    delete(cliContext.options, config.OutputNum)
    err = checkAndSetOutputParams(cliContext.options, cliContext.command)
    assert.Nil(t, err)
    assert.Equal(t, util.RawFormat, cliContext.command.Output.OutputFormat)
    assert.Equal(t, cliContext.options[config.JsonFilter].Value, cliContext.command.Output.FilterExpression)

    cliContext.options[config.QueryWithCli] = &meta.UserParamValue{Value: "vpcs[]", HasParsed: true}
    err = checkAndSetOutputParams(cliContext.options, cliContext.command)
    assert.Nil(t, err)
    assert.Equal(t, util.JsonFormat, cliContext.command.Output.QueryOutput.Format)
    assert.Equal(t, cliContext.options[config.QueryWithCli].Value, cliContext.command.Output.QueryOutput.Query)

    cliContext.options[config.OutputWithCli] = &meta.UserParamValue{Value: "test", HasParsed: true}
    cliContext.options[config.OutputColsWithCli] = &meta.UserParamValue{Value: "vpcs[0].name", HasParsed: true}
    err = checkAndSetOutputParams(cliContext.options, cliContext.command)
    util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_CONFIG_ENUM_UNSUPPORT_ERROR, util.OutputWithCli, config.BracketSliceToString(config.OutputFormatList))))
}

func TestIsMetaCmdValid(t *testing.T) {
    pathParams := meta.UserParams{}
    result := isMetaCmdValid(pathParams)
    assert.True(t, result)

    pathParams = meta.UserParams{
        paramHelp: &meta.UserParamValue{Value: util.NullString, HasParsed: true},
        clear:     &meta.UserParamValue{Value: util.NullString, HasParsed: true},
    }
    result = isMetaCmdValid(pathParams)
    assert.False(t, result)

    pathParams = meta.UserParams{
        "a":   &meta.UserParamValue{Value: util.NullString, HasParsed: true},
        clear: &meta.UserParamValue{Value: util.NullString, HasParsed: true},
    }
    result = isMetaCmdValid(pathParams)
    assert.False(t, result)
}

func TestGetParamMapAndCheck(t *testing.T) {
    err := getParamMapAndCheck(&Context{command: &Command{service: "test"}})
    assert.Nil(t, err)

    err = getParamMapAndCheck(&Context{command: &Command{service: configureOperate, operation: config.TestOperation}})
    assert.Nil(t, err)

    err = getParamMapAndCheck(&Context{command: &Command{service: configureOperate, operation: "test01"}})
    assert.Nil(t, err)

    cmd := []string{util.CliShortName, "configure", "set", "--cli-profile=test", "--cli-mode=token", "--cli-x-auth-token=1"}
    command, userParams, err := buildInputParamMapAndCommand(cmd)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    context := initializeNewCLIContext()
    context.command = command
    context.inputParams = userParams
    err = getParamMapAndCheck(context)
    assert.Nil(t, err)
    assert.Len(t, context.inputParams, 3)

    cmd = []string{util.CliShortName, "configure", "set", "--profile=test", "--mode=token", "--X-Auth-Token=1"}
    command, userParams, err = buildInputParamMapAndCommand(cmd)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    context = initializeNewCLIContext()
    context.command = command
    context.inputParams = userParams
    err = getParamMapAndCheck(context)
    assert.Nil(t, err)
    assert.Len(t, context.inputParams, 3)

    context.inputParams = meta.UserParams{}
    _ = getParamMapAndCheck(context)
    assert.Len(t, context.inputParams, 0)
}

func TestCheckMultiCmdInput(t *testing.T) {
    command := &Command{service: configureOperate}
    result := checkMultiCmdInput(command, config.ConfigureCmd)
    assert.False(t, result)

    command.isHelp = true
    result = checkMultiCmdInput(command, config.ConfigureCmd)
    assert.False(t, result)

    command.operation = "aa"
    command.isHelp = false
    result = checkMultiCmdInput(command, config.ConfigureCmd)
    assert.False(t, result)

    command.operation = "set"
    result = checkMultiCmdInput(command, config.ConfigureCmd)
    assert.True(t, result)

    command.isHelp = true
    result = checkMultiCmdInput(command, config.ConfigureCmd)
    assert.True(t, result)
}

func getAndConstructCommandForTest(serviceCmd []string) (*Command, meta.UserParams, error) {
    command, userParams, err := buildInputParamMapAndCommand(serviceCmd)
    if err != nil {
        return command, userParams, err
    }
    region, regionIndex, err := getRegionForYaml(command, userParams)
    if err != nil {
        return command, userParams, err
    }
    err = constructCommand(command, region, regionIndex)
    return command, userParams, err
}

func TestGetRequiredParams(t *testing.T) {
    serviceCmd := []string{util.CliShortName, "HWCloudCliTest", "ImportApiIntoApiGroup/v1", "--X-Access-Token=v2", "--cli-region=br-iaas-odin1"}
    command, _, err := getAndConstructCommandForTest(serviceCmd)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    defer util.RemovePath(meta.GetTemplateMetaPath())
    assert.False(t, command.hasProjectIdParam)
    params := getRequiredParams(command)
    assert.Empty(t, params)
    assert.False(t, command.hasProjectIdParam)
    assert.False(t, command.hasDomainIdParam)

    serviceCmd = []string{"hcloud", "HWCloudCliTest", "CreateHook", "--namespace=test01", "--cli-region=br-iaas-odin1", "--project=test02", "--project_id=test03"}
    command, _, err = getAndConstructCommandForTest(serviceCmd)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.False(t, command.hasProjectIdParam)
    params = getRequiredParams(command)
    assert.Len(t, params, 3)
    assert.True(t, command.hasProjectIdParam)
    assert.False(t, command.hasDomainIdParam)

    command.definition.Params = append(command.definition.Params, meta.InnerParam{Position: string(path), Required: true, ParamName: userDomainId})
    temp := config.IsGlobalService
    config.IsGlobalService = true
    params = getRequiredParams(command)
    assert.Len(t, params, 4)
    assert.True(t, command.hasProjectIdParam)
    assert.True(t, command.hasDomainIdParam)
    config.IsGlobalService = temp

    command.definition.Params = nil
    params = getRequiredParams(command)
    assert.Empty(t, params)

    command.definition = nil
    params = getRequiredParams(command)
    assert.Empty(t, params)
}

func TestIsInParamWhitelist(t *testing.T) {
    innerParam := meta.InnerParam{ParamName: "x-auth-token", Position: "header"}
    whitelist := isInParamWhitelist(innerParam, "Test")
    assert.True(t, whitelist)

    innerParam = meta.InnerParam{ParamName: "authorization", Position: "header"}
    whitelist = isInParamWhitelist(innerParam, "Test")
    assert.True(t, whitelist)

    innerParam = meta.InnerParam{ParamName: "date", Position: "header"}
    whitelist = isInParamWhitelist(innerParam, "Test")
    assert.True(t, whitelist)

    innerParam = meta.InnerParam{ParamName: "content-type", Position: "header"}
    whitelist = isInParamWhitelist(innerParam, "Test")
    assert.True(t, whitelist)

    innerParam = meta.InnerParam{ParamName: "x-auth-token", Position: "path"}
    whitelist = isInParamWhitelist(innerParam, "Test")
    assert.False(t, whitelist)

    innerParam = meta.InnerParam{ParamName: "project_id", Position: "path"}
    whitelist = isInParamWhitelist(innerParam, "Test")
    assert.True(t, whitelist)

    innerParam = meta.InnerParam{ParamName: "project_id", Position: "path"}
    whitelist = isInParamWhitelist(innerParam, "DevCloud")
    assert.False(t, whitelist)

    innerParam = meta.InnerParam{ParamName: "project_id", Position: "header"}
    whitelist = isInParamWhitelist(innerParam, "Test")
    assert.False(t, whitelist)

    innerParam = meta.InnerParam{ParamName: "project-id", Position: "path"}
    whitelist = isInParamWhitelist(innerParam, "Test")
    assert.False(t, whitelist)

    itemGlobal := config.IsGlobalService
    config.IsGlobalService = true
    innerParam = meta.InnerParam{ParamName: "domain_id", Position: "path"}
    whitelist = isInParamWhitelist(innerParam, "Test")
    assert.True(t, whitelist)
    config.IsGlobalService = itemGlobal

    innerParam = meta.InnerParam{ParamName: "domain_id", Position: "header"}
    whitelist = isInParamWhitelist(innerParam, "Test")
    assert.False(t, whitelist)
}

func TestIsJsonInput(t *testing.T) {
    command := &Command{isAutoComplete: false}
    userParams := meta.UserParams{config.JsonInput: &meta.UserParamValue{Value: "test.json", HasParsed: true}}
    result, err := isJsonInput(command, userParams)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.True(t, result)

    command = &Command{service: "Meeting", operation: "AddToPersonalSpace", isAutoComplete: false}
    _, err = isJsonInput(command, userParams)
    util.EqualError(t, err, "[USE_ERROR]EOF")

    userParams = meta.UserParams{"jsonInPut": &meta.UserParamValue{Value: "test.json", HasParsed: true}}
    result, err = isJsonInput(command, userParams)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.False(t, result)

    userParams = meta.UserParams{config.JsonInputWithCli: &meta.UserParamValue{Value: "test.json", HasParsed: true}}
    result, err = isJsonInput(command, userParams)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.True(t, result)

    userParams = meta.UserParams{config.JsonInputWithCli: &meta.UserParamValue{Value: util.NullString, HasParsed: true}}
    result, err = isJsonInput(command, userParams)
    assert.NotNil(t, err)
    assert.True(t, result)

    userParams = meta.UserParams{"key": &meta.UserParamValue{Value: "value", HasParsed: true}}
    result, err = isJsonInput(command, userParams)
    assert.Nil(t, err)
    assert.False(t, result)
}

func TestCheckRequiredParam(t *testing.T) {
    command := &Command{service: "IAM", operation: getAccountTokenApi, isMultiple: false}
    userParams := meta.UserParams{
        "X-Access-Token":     &meta.UserParamValue{Value: "v2", HasParsed: true},
        config.RegionWithCli: &meta.UserParamValue{Value: defaultRegionValue, HasParsed: true},
    }
    region, regionIndex, err := getRegionForYaml(command, userParams)
    if err != nil {
        return
    }
    err = constructCommand(command, region, regionIndex)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    err = checkRequiredParam(command, userParams)
    assert.Contains(t, err.Error(), "缺少必填参数:\nauth.identity.methods.[N]\nauth.identity.password.user.domain.name\nauth.identity.password.user.name\nauth.identity.password.user.password")

    userParams["auth.identity.methods.1"] = &meta.UserParamValue{Value: "password", HasParsed: true}
    userParams["auth.identity.password.user.domain.name"] = &meta.UserParamValue{Value: "test01", HasParsed: true}
    userParams["auth.identity.password.user.name"] = &meta.UserParamValue{Value: "test02", HasParsed: true}
    userParams["auth.identity.password.user.password"] = &meta.UserParamValue{Value: "test03", HasParsed: true}
    userParams["region"] = &meta.UserParamValue{Value: "cn-north-7", HasParsed: true}
    assert.Nil(t, checkRequiredParam(command, userParams))

    delete(userParams, "auth.identity.password.user.name")
    err = checkRequiredParam(command, userParams)
    util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, "auth.identity.password.user.name")))

    userParams = meta.UserParams{}
    command.definition.Params = append(command.definition.Params, []meta.InnerParam{{Required: true, Position: string(body), ParamName: "test01"},
        {Required: true, Position: string(body), ParamName: "test02"}, {Required: true, Position: string(body), ParamName: "test03"},
        {Required: true, Position: string(body), ParamName: "test04"}, {Required: true, Position: string(body), ParamName: "test05"},
        {Required: true, Position: string(body), ParamName: "test06"}, {Required: true, Position: string(header), ParamName: contentTypeKey}}...)
    err = checkRequiredParam(command, userParams)
    assert.Contains(t, err.Error(), config.Ellipsis)

    userParams[config.JsonInput] = &meta.UserParamValue{Value: "test.json"}
    assert.Nil(t, checkRequiredParam(command, userParams))

    userParams[config.JsonInput].Value = util.NullString
    err = checkRequiredParam(command, userParams)
    util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_PARAM_VALUE_IS_EMPTY_ERROR, config.JsonInput)))
}

func TestReplaceDigits(t *testing.T) {
    srcParam := "server.nics.2.subnet_id"
    dstParam := replaceDigits(srcParam)
    assert.Equal(t, "server.nics.[N].subnet_id", dstParam)

    srcParam = "servers.nics.1.grouip.2.id"
    dstParam = replaceDigits(srcParam)
    assert.Equal(t, "servers.nics.[N].grouip.[N].id", dstParam)

    srcParam = "server.root_volume.extendparam.resourceSpecCode"
    dstParam = replaceDigits(srcParam)
    assert.Equal(t, "server.root_volume.extendparam.resourceSpecCode", dstParam)
}

func TestCheckNotBodyParam(t *testing.T) {
    innerParam := meta.InnerParam{
        Position: paramPositionBody,
    }
    err := checkNotBodyParam("123", innerParam)
    assert.Nil(t, err)

    innerParam = meta.InnerParam{
        Position:  paramPositionQuery,
        ParamType: "string",
        MinLength: 3,
        MaxLength: 8,
    }
    err = checkNotBodyParam("12", innerParam)
    assert.NotNil(t, err)
    err = checkNotBodyParam("NVTMTXKI", innerParam)
    assert.Nil(t, err)

    enum := []interface{}{"aaa", "bbb", "ccc"}
    innerParam = meta.InnerParam{
        Position:  paramPositionQuery,
        ParamType: "string",
        EnumValue: enum,
    }
    err = checkNotBodyParam("123", innerParam)
    assert.NotNil(t, err)
    err = checkNotBodyParam("aaa", innerParam)
    assert.Nil(t, err)

    innerParam = meta.InnerParam{
        Position:  paramPositionQuery,
        ParamType: "boolean",
    }
    err = checkNotBodyParam("abc", innerParam)
    assert.NotNil(t, err)
    err = checkNotBodyParam("false", innerParam)
    assert.Nil(t, err)
    err = checkNotBodyParam("1.1", innerParam)
    assert.NotNil(t, err)
    err = checkNotBodyParam("1", innerParam)
    assert.Nil(t, err)

    innerParam.ParamType = util.ParamTypeNonFlag + string(numberType)
    err = checkNotBodyParam("abc", innerParam)
    assert.Nil(t, err)
}

func TestCheckNotBodyParamMaxAndMin(t *testing.T) {
    innerParam := meta.InnerParam{
        Position:  paramPositionQuery,
        ParamType: "integer",
        Maximum:   8,
        Minimum:   3,
    }
    err := checkNotBodyParam("1", innerParam)
    assert.NotNil(t, err)
    err = checkNotBodyParam("5", innerParam)
    assert.Nil(t, err)
    innerParam = meta.InnerParam{
        Position:  paramPositionQuery,
        ParamType: "number",
        Maximum:   8.8,
        Minimum:   3.3,
    }
    err = checkNotBodyParam("1.1", innerParam)
    assert.NotNil(t, err)
    err = checkNotBodyParam("5.5", innerParam)
    assert.Nil(t, err)
}

func TestResumeDigits(t *testing.T) {

    srcParam := "server.root_volume.extendparam.resourceSpecCode"
    dstParam := resumeDigits(srcParam, "server.root_volume.extendparam.resourceSpecCode")
    assert.Equal(t, "server.root_volume.extendparam.resourceSpecCode", dstParam)

    srcParam = "server.rootVolume.extendparam.resourceSpecCode"
    dstParam = resumeDigits(srcParam, "server.root_volume.extendparam.resourceSpecCode")
    assert.Equal(t, "server.root_volume.extendparam.resourceSpecCode", dstParam)

    srcParam = "servers.nics.1.grouip.2.id"
    dstParam = resumeDigits(srcParam, "servers.nics.[N].grouip.[N].id")
    assert.Equal(t, "servers.nics.1.grouip.2.id", dstParam)

    srcParam = "alias.alias.1.alias.2.alias"
    dstParam = resumeDigits(srcParam, "servers.nics.[N].grouip.[N].id")
    assert.Equal(t, "servers.nics.1.grouip.2.id", dstParam)

    srcParam = "alias.alias.1.alias"
    dstParam = resumeDigits(srcParam, "servers.nics.[N].grouip.[N].id")
    assert.Equal(t, util.NullString, dstParam)

    srcParam = "alias"
    dstParam = resumeDigits(srcParam, "paramName")
    assert.Equal(t, srcParam, dstParam)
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
        Position: paramPositionBody, ParamType: "object", Usage: "根据用户自定义数据类型,填入相应的数值。"}
    for index := 0; index < len(params); index++ {
        inputKey, inputValue := getParamDetail(params[index])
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

    innerParam.ParamType = util.ParamTypeNonFlag + string(stringType)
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
        Position: paramPositionBody, ParamType: "array<array<string>>", Usage: "数组嵌套参数类型。"}
    var keys []string
    var splitParamKey []string
    var lastIndex int
    var currentIndex int
    var lastKey string
    var err error
    for index := 0; index < len(params); index++ {
        input := params[index]
        inputKey, inputValue := getParamDetail(input)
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
    util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_RESERVED_PARAM_WITH_CLI_DUPLICATE_ERROR, "cli-region", supportJsonInputUrl)))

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

    inputParams = meta.UserParams{yes: &meta.UserParamValue{Value: util.NullString, HasParsed: true}}
    removeSystemParam(inputParams, yes)
    assert.Len(t, inputParams, 0)

    inputParams = meta.UserParams{util.ParamDryRun: &meta.UserParamValue{Value: util.NullString, HasParsed: true}}
    removeSystemParam(inputParams, util.ParamDryRun)
    assert.Len(t, inputParams, 0)

    inputParams = meta.UserParams{
        yes:              &meta.UserParamValue{Value: util.NullString, HasParsed: true},
        util.ParamDryRun: &meta.UserParamValue{Value: util.NullString, HasParsed: true},
        util.ParamDebug:  &meta.UserParamValue{Value: util.NullString, HasParsed: true},
    }
    removeSystemParam(inputParams, yes, util.ParamDryRun, util.ParamDebug)
    assert.Len(t, inputParams, 0)
}

func TestSetCliIsMutual(t *testing.T) {
    cmd := []string{util.CliShortName, "HWCloudCliTest", "CreateDbUser"}
    SetCliIsMutual(cmd)
    assert.False(t, config.IsMutual)

    cmd = []string{util.CliShortName, "HWCloudCliTest", "CreateDbUser", "-y"}
    SetCliIsMutual(cmd)
    assert.True(t, config.IsMutual)

    cmd = []string{util.CliShortName, "HWCloudCliTest", "CreateDbUser", "-Y"}
    SetCliIsMutual(cmd)
    assert.True(t, config.IsMutual)
}

func prepareAkSkProfileForTest() {
    context := initializeNewCLIContext()
    cmd := []string{"--cli-profile=testTime01", "--access-key=TESTACCESSKEY", "--secret-key=TESTSECRETKEY", "--read-timeout=5", "--connect-timeout=6"}
    context.inputParams = parseInputUserParamToMap(cmd)
    context.command.service = configureOperate
    context.command.operation = config.SetOperation
    context.Write = write
    doConfigureCmd(context)
    cmd = []string{"--cli-profile=testTime02", "--access-key=TESTACCESSKEY", "--secret-key=TESTSECRETKEY", "--read-timeout=7", "--connect-timeout=8"}
    context.inputParams = parseInputUserParamToMap(cmd)
    context.Write.(*bytes.Buffer).Reset()
    doConfigureCmd(context)
}

func deletePrepareAkSkProfileForTest() {
    context := initializeNewCLIContext()
    context.inputParams = meta.UserParams{config.ProfileFieldWithCli: &meta.UserParamValue{Value: "testTime01", HasParsed: true}}
    context.command.operation = config.DeleteOperation
    doConfigureCmd(context)

    context.inputParams[config.ProfileFieldWithCli] = &meta.UserParamValue{Value: "testTime02", HasParsed: true}
    doConfigureCmd(context)
}

func TestCheckParamsFormatAndTimeoutParams(t *testing.T) {
    context := initializeNewCLIContext()
    context.inputParams = parseInputUserParamToMap([]string{"--cli-profile=testTime", "--read-timeout=1", "--connect-timeout=2"})
    err := checkTimeoutParams(context)
    assert.Nil(t, err)
    assert.Equal(t, 1*time.Second, config.TimeoutMap[config.ReadTimeout])
    assert.Equal(t, 2*time.Second, config.TimeoutMap[config.ConnectTimeout])

    context.inputParams = parseInputUserParamToMap([]string{"--cli-read-timeout=3", "--cli-connect-timeout=4"})
    context.command.customProfile = nil
    err = checkTimeoutParams(context)
    assert.Nil(t, err)
    assert.Equal(t, 3*time.Second, config.TimeoutMap[config.ReadTimeout])
    assert.Equal(t, 4*time.Second, config.TimeoutMap[config.ConnectTimeout])

    cmd := []string{"--read-timeout=1", "--connect-timeout=2", "--cli-read-timeout=3", "--cli-connect-timeout=4"}
    context.inputParams = parseInputUserParamToMap(cmd)
    context.command.customProfile = nil
    err = checkTimeoutParams(context)
    assert.Nil(t, err)
    assert.Equal(t, 3*time.Second, config.TimeoutMap[config.ReadTimeout])
    assert.Equal(t, 4*time.Second, config.TimeoutMap[config.ConnectTimeout])

    prepareAkSkProfileForTest()

    context.inputParams = parseInputUserParamToMap([]string{"--profile=testTime01", "--cli-read-timeout=3", "--cli-connect-timeout=4"})
    context.command.customProfile = nil
    err = checkTimeoutParams(context)
    assert.Nil(t, err)
    assert.Equal(t, 3*time.Second, config.TimeoutMap[config.ReadTimeout])
    assert.Equal(t, 4*time.Second, config.TimeoutMap[config.ConnectTimeout])

    context.inputParams = meta.UserParams{config.ProfileField: &meta.UserParamValue{Value: "testTime01", HasParsed: true}}
    context.command.customProfile = nil
    err = checkTimeoutParams(context)
    assert.Nil(t, err)
    assert.Equal(t, 5*time.Second, config.TimeoutMap[config.ReadTimeout])
    assert.Equal(t, 6*time.Second, config.TimeoutMap[config.ConnectTimeout])

    context.inputParams = parseInputUserParamToMap([]string{"--profile=testTime01", "--cli-profile=testTime02"})
    context.command.customProfile = nil
    err = checkTimeoutParams(context)
    assert.Nil(t, err)
    assert.Equal(t, 7*time.Second, config.TimeoutMap[config.ReadTimeout])
    assert.Equal(t, 8*time.Second, config.TimeoutMap[config.ConnectTimeout])

    deletePrepareAkSkProfileForTest()
}

func TestSetTimeoutByCondition(t *testing.T) {
    context := initializeNewCLIContext()
    isConnectTimeoutFromCommand, err := setTimeoutByCondition(context, config.ConnectTimeout)
    assert.Nil(t, err)
    assert.Len(t, isConnectTimeoutFromCommand.Value, 0)
    context.inputParams[config.ConnectTimeout] = &meta.UserParamValue{Value: "1", HasParsed: true}
    isConnectTimeoutFromCommand, err = setTimeoutByCondition(context, config.ConnectTimeout)
    assert.Nil(t, err)
    assert.True(t, isConnectTimeoutFromCommand.Value != util.NullString)
    context.inputParams[config.ConnectTimeout] = &meta.UserParamValue{Value: "-1", HasParsed: true}
    _, err = setTimeoutByCondition(context, config.ConnectTimeout)
    util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, config.ConnectTimeout, fmt.Sprintf("Min.: %d", config.MinTimeout))))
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
    complete := &Complete{Parameter: []string{"--lang=", paramHelp}, CurrentArgs: "--lang"}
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

func TestCheckSystemParamKey(t *testing.T) {
    paramMap := make(meta.UserParams)
    operation := "init"
    err := checkSystemParamKey(paramMap, config.ConfigureCmdParams[operation])
    assert.Nil(t, err)

    operation = "set"
    paramMap[config.Region] = &meta.UserParamValue{Value: "xxx", HasParsed: true}
    err = checkSystemParamKey(paramMap, config.ConfigureCmdParams[operation])
    assert.Nil(t, err)
    delete(paramMap, config.Region)

    operation = "show"
    paramMap[config.ProfileField] = &meta.UserParamValue{Value: "test", HasParsed: true}
    err = checkSystemParamKey(paramMap, config.ConfigureCmdParams[operation])
    assert.Nil(t, err)

    operation = "delete"
    err = checkSystemParamKey(paramMap, config.ConfigureCmdParams[operation])
    assert.Nil(t, err)

    operation = "list"
    paramMap[config.OutputRows] = &meta.UserParamValue{Value: "profiles", HasParsed: true}
    delete(paramMap, config.ProfileField)
    err = checkSystemParamKey(paramMap, config.ConfigureCmdParams[operation])
    assert.Nil(t, err)
}
