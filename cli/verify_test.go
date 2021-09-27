// Copyright (c) Huawei Technologies Co., Ltd. 2020-2021. All rights reserved.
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

    param = "--help"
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

func TestCheckParamsFormat(t *testing.T) {
    param := []string{"--help", "--debug",}
    result := checkParamsFormat(param)
    assert.Nil(t, result)
    param = []string{util.ParamDryRun, "--debug",}
    result = checkParamsFormat(param)
    assert.Nil(t, result)
    param = []string{util.ParamDryRun, "--test",}
    result = checkParamsFormat(param)
    assert.NotNil(t, result)
    param = []string{util.ParamDryRun, "--test=test",}
    result = checkParamsFormat(param)
    assert.Nil(t, result)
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
    result = isHelpParam("--help")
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
    if err != nil {
        return
    }

    cliContext.options[config.RegionWithCli] = &meta.UserParamValue{Value: defaultRegionValue, HasParsed: true}
    cliContext.options[config.OutputColsWithCli] = &meta.UserParamValue{Value: "Name,CreationDate", HasParsed: true}
    cliContext.options[config.OutputRowsWithCli] = &meta.UserParamValue{Value: "ListAllMyBucketsResult.Buckets.Bucket[0]", HasParsed: true}
    err = checkAndSetOutputParams(cliContext.options, cliContext.command)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.Equal(t, "ListAllMyBucketsResult.Buckets.Bucket[0]", cliContext.command.Output.FilterExpression)
    assert.Len(t, cliContext.command.Output.Fields, 3)

    cliContext.options[config.OutputRowsWithCli] = &meta.UserParamValue{Value: util.NullString, HasParsed: true}
    err = checkAndSetOutputParams(cliContext.options, cliContext.command)
    assert.NotNil(t, err)

    cliContext.options[config.OutputColsWithCli] = &meta.UserParamValue{Value: util.NullString, HasParsed: true}
    cliContext.options[config.OutputRowsWithCli] = &meta.UserParamValue{Value: "ListAllMyBucketsResult.Buckets.Bucket[0]", HasParsed: true}
    err = checkAndSetOutputParams(cliContext.options, cliContext.command)
    assert.NotNil(t, err)

    delete(cliContext.options, config.RegionWithCli)
    cliContext.options[config.OutputColsWithCli] = &meta.UserParamValue{Value: "Name,CreationDate", HasParsed: true}
    cliContext.options[config.OutputNum] = &meta.UserParamValue{Value: util.NullString, HasParsed: true}
    err = checkAndSetOutputParams(cliContext.options, cliContext.command)
    assert.NotNil(t, err)

    cliContext.options = meta.UserParams{config.OutputNum: &meta.UserParamValue{Value: config.FalseStr, HasParsed: true}}
    err = checkAndSetOutputParams(cliContext.options, cliContext.command)
    assert.Nil(t, err)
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
    cmd := []string{"hcloud", "configure", "set", "--cli-profile=test", "--cli-mode=token", "--cli-x-auth-token=1"}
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

    cmd = []string{"hcloud", "configure", "set", "--profile=test", "--mode=token", "--X-Auth-Token=1"}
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
    _, err = constructCommand(command, userParams)
    return command, userParams, err
}

func TestGetRequiredParams(t *testing.T) {
    SetInnerRequestFlag()
    _ = meta.SetDefaultPath()
    serviceCmd := []string{"hcloud", "HWCloudCliTest", "ListVpcs", "--X-Access-Token=v2", "--cli-region=br-iaas-odin1"}
    command, _, err := getAndConstructCommandForTest(serviceCmd)
    assert.Nil(t, err)
    if err != nil {
        return
    }

    assert.False(t, command.hasProjectIdParam)
    params := getRequiredParams(command)
    assert.Len(t, params, 2)
    assert.True(t, command.hasProjectIdParam)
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

    innerParam = meta.InnerParam{ParamName: "domain_id", Position: "path"}
    whitelist = isInParamWhitelist(innerParam, "Test")
    assert.True(t, whitelist)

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
    if err != nil {
        return
    }
    assert.False(t, result)
}

func TestCheckRequiredParam(t *testing.T) {
    SetInnerRequestFlag()
    _ = meta.SetDefaultPath()
    command := &Command{service: "HWCloudCliTest", operation: "ListVpcs", isMultiple: false}
    userParams := meta.UserParams{
        "X-Access-Token":     &meta.UserParamValue{Value: "v2", HasParsed: true},
        config.RegionWithCli: &meta.UserParamValue{Value: "br-iaas-odin1", HasParsed: true},
    }
    _, err := constructCommand(command, userParams)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    err = checkRequiredParam(command, userParams)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    serviceCmd := []string{
        "hcloud",
        "HWCloudCliTest",
        "CreateCloudServers",
        "--cli-region=br-iaas-odin1",
        "--server.availability_zone=test01",
        "--server.vpcid=0dae26c9-9a70-4392-93f3-87d531156666",
        "--server.nics.1.subnet_id=157ee789-03ea-45b1-a698-76c92660dd83",
        "--server.root_volume.volumetype=SAS",
        "--server.flavorRef=test02",
        "--server.imageRef=test03",
        "--cli-access-key=TESTACCESSKEYIDNUM01",
        "--cli-secret-key=TESTsecretKEYIDNUM01TESTsecretKEYIDNUM01",
    }
    command, userParams, err = buildInputParamMapAndCommand(serviceCmd)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    _, err = constructCommand(command, userParams)
    assert.Nil(t, err)
    if err != nil {
        return
    }

    err = checkRequiredParam(command, userParams)
    if err != nil {
        assert.Contains(t, err.Error(), "缺少必填参数:server.name")
    }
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
    params := []string{"--cli-region=XXX", "--cli-project-id=XXX"}
    err := hasDuplicateParam(params)
    assert.Nil(t, err)
    params = []string{"--cli-region=region2", "--cli-project-id=project", "--cli-region=region1"}
    err = hasDuplicateParam(params)
    assert.NotNil(t, err)
    params = []string{"--download-path=\"C:\\Users\\wwx751319\\Downloads\\aa\\ --cli-region=\"br-iaas-odin1\"", "--X-Access-Token=abcdefghj"}
    err = hasDuplicateParam(params)
    assert.NotNil(t, err)
}

func TestPreProcessCommand(t *testing.T) {
    inputCommandStr1 := []string{"hcloud", "--debug", "--cli-region=XXX", "HWCloudCliTest", "ShowServer", "--server_id=XXXX"}
    preProcessCommand(inputCommandStr1)
    assert.Equal(t, []string{"hcloud", "HWCloudCliTest", "ShowServer", "--debug", "--cli-region=XXX", "--server_id=XXXX"}, inputCommandStr1)

    inputCommandStr2 := []string{"hcloud", "--debug", "--cli-region=XXX", "--output=XXX", "HWCloudCliTest", "ShowServer", "--server_id=XXXX"}
    preProcessCommand(inputCommandStr2)
    assert.Equal(t, []string{"hcloud", "HWCloudCliTest", "ShowServer", "--output=XXX", "--debug", "--cli-region=XXX", "--server_id=XXXX"}, inputCommandStr2)

    inputCommandStr3 := []string{"hcloud", "--debug", "--cli-region=XXX", "--cli-project-id=XXX"}
    preProcessCommand(inputCommandStr3)
    assert.Equal(t, []string{"hcloud", "--debug", "--cli-region=XXX", "--cli-project-id=XXX"}, inputCommandStr3)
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
    cmd := []string{util.HCloud, "HWCloudCliTest", "CreateDbUser"}
    SetCliIsMutual(cmd)
    assert.False(t, config.IsMutual)

    cmd = []string{util.HCloud, "HWCloudCliTest", "CreateDbUser", "-y"}
    SetCliIsMutual(cmd)
    assert.True(t, config.IsMutual)

    cmd = []string{util.HCloud, "HWCloudCliTest", "CreateDbUser", "-Y"}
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
    isConnectTimeoutFromCommand, err := setTimeoutByCondition(context, config.ConnectTimeout, config.MaxConnectTimeout)
    assert.Nil(t, err)
    assert.Len(t, isConnectTimeoutFromCommand.Value, 0)
    context.inputParams[config.ConnectTimeout] = &meta.UserParamValue{Value: "1", HasParsed: true}
    isConnectTimeoutFromCommand, err = setTimeoutByCondition(context, config.ConnectTimeout, config.MaxConnectTimeout)
    assert.Nil(t, err)
    assert.True(t, isConnectTimeoutFromCommand.Value != util.NullString)
    context.inputParams[config.ConnectTimeout] = &meta.UserParamValue{Value: "-1", HasParsed: true}
    _, err = setTimeoutByCondition(context, config.ConnectTimeout, config.MaxConnectTimeout)
    assert.NotNil(t, err)
    assert.Equal(t, util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, config.ConnectTimeout, fmt.Sprintf("min=%d,max=%d", config.MinTimeout, config.MaxConnectTimeout)), err.Error())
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
    complete := &Complete{Parameter: []string{"--lang=", "--help"}, CurrentArgs: "--lang"}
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
    err := checkSystemParamKey(paramMap, config.ConfigureParams[operation])
    assert.Nil(t, err)

    operation = "set"
    paramMap[config.Region] = &meta.UserParamValue{Value: "xxx", HasParsed: true}
    err = checkSystemParamKey(paramMap, config.ConfigureParams[operation])
    assert.Nil(t, err)
    delete(paramMap, config.Region)

    operation = "show"
    paramMap[config.ProfileField] = &meta.UserParamValue{Value: "test", HasParsed: true}
    err = checkSystemParamKey(paramMap, config.ConfigureParams[operation])
    assert.Nil(t, err)

    operation = "delete"
    err = checkSystemParamKey(paramMap, config.ConfigureParams[operation])
    assert.Nil(t, err)

    operation = "list"
    paramMap[config.OutputRows] = &meta.UserParamValue{Value: "profiles", HasParsed: true}
    delete(paramMap, config.ProfileField)
    err = checkSystemParamKey(paramMap, config.ConfigureParams[operation])
    assert.Nil(t, err)
}
