// Copyright (c) Huawei Technologies Co., Ltd. 2020-2021. All rights reserved.
package cli

import (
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
    command := Command{}
    var cliContext Context
    err := checkAndSetOutputParams(&cliContext, &command)
    assert.Nil(t, err)
    if err != nil {
        return
    }

    cliContext.options = []string{"--cli-region=cn-north-7", "--cli-output-cols=Name,CreationDate", "--cli-output-rows=ListAllMyBucketsResult.Buckets.Bucket[0]"}
    err = checkAndSetOutputParams(&cliContext, &command)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.Equal(t, "ListAllMyBucketsResult.Buckets.Bucket[0]", command.Output.FilterExpression)
    assert.Len(t, command.Output.Fields, 3)

    cliContext.options = []string{"--cli-region=cn-north-7", "--cli-output-cols=Name,CreationDate", "--cli-output-rows="}
    err = checkAndSetOutputParams(&cliContext, &command)
    assert.NotNil(t, err)

    cliContext.options = []string{"--cli-region=cn-north-7", "--cli-output-cols= ", "--cli-output-rows=ListAllMyBucketsResult.Buckets.Bucket[0]"}
    err = checkAndSetOutputParams(&cliContext, &command)
    assert.NotNil(t, err)

    cliContext.options = []string{"--cli-output-cols=Name,CreationDate", "--cli-output-rows=ListAllMyBucketsResult.Buckets.Bucket[0]", "--output-num="}
    err = checkAndSetOutputParams(&cliContext, &command)
    assert.NotNil(t, err)

    cliContext.options = []string{"--output-num=false"}
    err = checkAndSetOutputParams(&cliContext, &command)
    assert.Nil(t, err)
}

func TestIsMetaCmdValid(t *testing.T) {
    pathParams := []string{"hcloud", "meta"}
    result := isMetaCmdValid(pathParams)
    assert.True(t, result)
    pathParams = []string{"hcloud", "meta", "--help", "--clear"}
    result = isMetaCmdValid(pathParams)
    assert.False(t, result)
    pathParams = []string{"hcloud", "meta", "--a", "--clear"}
    result = isMetaCmdValid(pathParams)
    assert.False(t, result)
}

func TestGetParamMapAndCheck(t *testing.T) {
    cmd := []string{"hcloud", "configure", "set", "--cli-profile=test", "--cli-mode=token", "--cli-x-auth-token=1"}
    operation := "set"
    targetMap := map[string]string{
        config.XAuthTokenWithCli:   "1",
        config.ModeWithCli:         "token",
        config.ProfileFieldWithCli: "test",
    }

    paramMap, err := getParamMapAndCheck(operation, cmd)
    assert.Nil(t, err)
    assert.Equal(t, targetMap, paramMap)

    cmd = []string{"hcloud", "configure", "set", "--profile=test", "--mode=token", "--X-Auth-Token=1"}
    paramMap, err = getParamMapAndCheck(operation, cmd)
    assert.Nil(t, err)
    assert.Equal(t, map[string]string{config.Mode: "token", config.ProfileField: "test", config.XAuthToken: "1"}, paramMap)

    cmd = []string{"hcloud", "configure", "set"}
    paramMap, _ = getParamMapAndCheck(operation, cmd)
    assert.Equal(t, map[string]string{}, paramMap)
}

func TestCheckMultiCmdInput(t *testing.T) {
    pathParams := []string{"hcloud", "configure"}
    result := checkMultiCmdInput(pathParams, config.ConfigureCmd)
    assert.False(t, result)
    pathParams = []string{"hcloud", "configure", "--help"}
    result = checkMultiCmdInput(pathParams, config.ConfigureCmd)
    assert.False(t, result)
    pathParams = []string{"hcloud", "configure", "--help", "--clear"}
    result = checkMultiCmdInput(pathParams, config.ConfigureCmd)
    assert.False(t, result)
    pathParams = []string{"hcloud", "configure", "aa"}
    result = checkMultiCmdInput(pathParams, config.ConfigureCmd)
    assert.False(t, result)
    pathParams = []string{"hcloud", "configure", "set"}
    result = checkMultiCmdInput(pathParams, config.ConfigureCmd)
    assert.True(t, result)
    pathParams = []string{"hcloud", "configure", "set", "--help"}
    result = checkMultiCmdInput(pathParams, config.ConfigureCmd)
    assert.True(t, result)
}

func TestGetRequiredParams(t *testing.T) {
    SetInnerRequestFlag()
    _ = meta.SetDefaultPath()
    serviceCmd := []string{"hcloud", "HWCloudCliTest", "ListVpcs", "--X-Access-Token=v2", "--cli-region=br-iaas-odin1"}
    command := &Command{service: "HWCloudCliTest", operation: "ListVpcs", isMultiple: false}
    _, _, err := constructCommand(serviceCmd, command)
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
    pathParams := []string{"hcloud", "--jsonInput=test.json"}
    result := isJsonInput(pathParams)
    assert.True(t, result)
    pathParams = []string{"hcloud", "--jsonInPut=test.json"}
    result = isJsonInput(pathParams)
    assert.False(t, result)
    pathParams = []string{"hcloud", "--cli-jsonInput=test.json"}
    result = isJsonInput(pathParams)
    assert.True(t, result)
    pathParams = []string{"hcloud", "--cli-jsonInput="}
    result = isJsonInput(pathParams)
    assert.True(t, result)
    pathParams = []string{"hcloud", "--key=value"}
    result = isJsonInput(pathParams)
    assert.False(t, result)
}

func TestCheckRequiredParam(t *testing.T) {
    SetInnerRequestFlag()
    _ = meta.SetDefaultPath()
    serviceCmd := []string{"hcloud", "HWCloudCliTest", "ListVpcs", "--X-Access-Token=v2", "--cli-region=br-iaas-odin1"}
    command := &Command{service: "HWCloudCliTest", operation: "ListVpcs", isMultiple: false}
    _, _, err := constructCommand(serviceCmd, command)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    err = checkRequiredParam(command, serviceCmd[3:])
    assert.Nil(t, err)
    if err != nil {
        return
    }
    serviceCmd = []string{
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
    command = &Command{service: "HWCloudCliTest", operation: "CreateCloudServers", isMultiple: false}
    _, _, err = constructCommand(serviceCmd, command)
    assert.Nil(t, err)
    if err != nil {
        return
    }

    err = checkRequiredParam(command, serviceCmd[3:])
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
        if upItemMap != nil {
            upItem = upItemMap
        }
        upItemMap[inputKey] = util.NullString
        err := checkAndSetParamValue(&upItem, 0, inputKey, inputValue, innerParam)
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
        err = checkAndSetParamValue(&upItem, currentIndex, lastKey, inputValue, innerParam)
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
    headersParams := []string{"--Content-Type=\"application/json\"", "--X-Domain-Id=1232456789990998"}

    ok := getContentTypeParam(headersParams)
    assert.True(t, ok)
    headersParams2 := []string{"--X-Domain-Id=1232456789990998"}
    ok = getContentTypeParam(headersParams2)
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

func TestPreCheckHelp(t *testing.T) {
    input := []string{util.HCloud}
    result, err := preCheckHelp(input)
    assert.True(t, result)
    assert.Nil(t, err)

    input = []string{"hcloud", "--help"}
    result, err = preCheckHelp(input)
    assert.True(t, result)
    assert.Nil(t, err)

    input = []string{"hcloud", "--xxx", "--region"}
    result, err = preCheckHelp(input)
    assert.False(t, result)
    assert.NotNil(t, err)

    input = []string{"hcloud", "ecs", "ListServersDetails", "--offset=1"}
    result, err = preCheckHelp(input)
    assert.False(t, result)
    assert.Nil(t, err)
}

func TestRemoveSystemParam(t *testing.T) {
    serviceCmd := []string{"hcloud", "HWCloudCliTest", "AddResource", "--debug"}
    expectServiceCmd := []string{"hcloud", "HWCloudCliTest", "AddResource"}
    serviceCmd = removeSystemParam(serviceCmd, util.ParamDebug)
    assert.Equal(t, expectServiceCmd, serviceCmd)

    serviceCmd = []string{"hcloud", "configure", "set", "-y"}
    expectServiceCmd = []string{"hcloud", "configure", "set"}
    serviceCmd = removeSystemParam(serviceCmd, yes)
    assert.Equal(t, expectServiceCmd, serviceCmd)

    serviceCmd = []string{"hcloud", "configure", "set", "--dryrun"}
    expectServiceCmd = []string{"hcloud", "configure", "set"}
    serviceCmd = removeSystemParam(serviceCmd, util.ParamDryRun)
    assert.Equal(t, expectServiceCmd, serviceCmd)

    serviceCmd = []string{"hcloud", "configure", "set", "--dryrun", "--debug", "-y"}
    expectServiceCmd = []string{"hcloud", "configure", "set"}
    serviceCmd = removeSystemParam(serviceCmd, yes, util.ParamDryRun, util.ParamDebug)
    assert.Equal(t, expectServiceCmd, serviceCmd)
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

func TestCheckParamsFormatAndTimeoutParams(t *testing.T) {
    cmd := []string{"--cli-profile=testTime", "--read-timeout=1", "--connect-timeout=2"}
    err := checkParamsFormatAndTimeoutParams(cmd)
    assert.Nil(t, err)
    assert.Equal(t, 1*time.Second, config.TimeoutMap[config.ReadTimeout])
    assert.Equal(t, 2*time.Second, config.TimeoutMap[config.ConnectTimeout])
    cmd = []string{"--cli-read-timeout=3", "--cli-connect-timeout=4"}
    err = checkParamsFormatAndTimeoutParams(cmd)
    assert.Nil(t, err)
    assert.Equal(t, 3*time.Second, config.TimeoutMap[config.ReadTimeout])
    assert.Equal(t, 4*time.Second, config.TimeoutMap[config.ConnectTimeout])
    cmd = []string{"--read-timeout=1", "--connect-timeout=2", "--cli-read-timeout=3", "--cli-connect-timeout=4"}
    err = checkParamsFormatAndTimeoutParams(cmd)
    assert.Nil(t, err)
    assert.Equal(t, 3*time.Second, config.TimeoutMap[config.ReadTimeout])
    assert.Equal(t, 4*time.Second, config.TimeoutMap[config.ConnectTimeout])
    cmd = []string{"hcloud", "configure", "set", "--cli-profile=testTime01", "--access-key=TESTACCESSKEY",
        "--secret-key=TESTSECRETKEY", "--read-timeout=5", "--connect-timeout=6"}
    doConfigureCmd(cmd, write)
    cmd = []string{"hcloud", "configure", "set", "--cli-profile=testTime02", "--access-key=TESTACCESSKEY",
        "--secret-key=TESTSECRETKEY", "--read-timeout=7", "--connect-timeout=8"}
    doConfigureCmd(cmd, write)
    cmd = []string{"--profile=testTime01", "--cli-read-timeout=3", "--cli-connect-timeout=4"}
    err = checkParamsFormatAndTimeoutParams(cmd)
    assert.Nil(t, err)
    assert.Equal(t, 3*time.Second, config.TimeoutMap[config.ReadTimeout])
    assert.Equal(t, 4*time.Second, config.TimeoutMap[config.ConnectTimeout])
    cmd = []string{"--profile=testTime01"}
    err = checkParamsFormatAndTimeoutParams(cmd)
    assert.Nil(t, err)
    assert.Equal(t, 5*time.Second, config.TimeoutMap[config.ReadTimeout])
    assert.Equal(t, 6*time.Second, config.TimeoutMap[config.ConnectTimeout])
    cmd = []string{"--profile=testTime01", "--cli-profile=testTime02"}
    err = checkParamsFormatAndTimeoutParams(cmd)
    assert.Nil(t, err)
    assert.Equal(t, 7*time.Second, config.TimeoutMap[config.ReadTimeout])
    assert.Equal(t, 8*time.Second, config.TimeoutMap[config.ConnectTimeout])
    cmd = []string{"hcloud", "configure", "delete", "--cli-profile=testTime01"}
    doConfigureCmd(cmd, write)
    cmd = []string{"hcloud", "configure", "delete", "--cli-profile=testTime02"}
    doConfigureCmd(cmd, write)
}

func TestSetTimeoutByCondition(t *testing.T) {
    paramsMap := map[string]string{}
    isConnectTimeoutFromCommand, err := setTimeoutByCondition(paramsMap, config.ConnectTimeout, config.ConnectTimeoutWithCli, config.MaxConnectTimeout)
    assert.Nil(t, err)
    assert.False(t, isConnectTimeoutFromCommand)
    paramsMap[config.ConnectTimeout] = "1"
    isConnectTimeoutFromCommand, err = setTimeoutByCondition(paramsMap, config.ConnectTimeout, config.ConnectTimeoutWithCli, config.MaxConnectTimeout)
    assert.Nil(t, err)
    assert.True(t, isConnectTimeoutFromCommand)
    paramsMap[config.ConnectTimeout] = "-1"
    isConnectTimeoutFromCommand, err = setTimeoutByCondition(paramsMap, config.ConnectTimeout, config.ConnectTimeoutWithCli, config.MaxConnectTimeout)
    assert.NotNil(t, err)
    if err == nil {
        return
    }
    assert.Equal(t, util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, config.ConnectTimeout, fmt.Sprintf("min=%d,max=%d", config.MinTimeout, config.MaxConnectTimeout)), err.Error())
    assert.True(t, isConnectTimeoutFromCommand)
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

func TestCheckLogSetParam(t *testing.T) {
    paramMap := make(map[string]string)
    logMap := make(map[string]int, 4)
    paramMap["retention-period"] = "test"
    _, err := checkLogSetParam(paramMap)
    assert.NotNil(t, err)
    paramMap["retention-period"] = "30"
    result, err := checkLogSetParam(paramMap)
    assert.Nil(t, err)
    logMap["retention-period"] = 30
    assert.Equal(t, logMap, result)

    paramMap["max-file-size"] = "test"
    _, err = checkLogSetParam(paramMap)
    assert.NotNil(t, err)
    paramMap["max-file-size"] = "10"
    result, err = checkLogSetParam(paramMap)
    assert.Nil(t, err)
    logMap["max-file-size"] = 10
    assert.Equal(t, logMap, result)

    paramMap["max-file-num"] = "test"
    _, err = checkLogSetParam(paramMap)
    assert.NotNil(t, err)
    paramMap["max-file-num"] = "10"
    result, err = checkLogSetParam(paramMap)
    assert.Nil(t, err)
    logMap["max-file-num"] = 10
    assert.Equal(t, logMap, result)

    paramMap["level"] = "test"
    _, err = checkLogSetParam(paramMap)
    assert.NotNil(t, err)
    paramMap["level"] = "info"
    result, err = checkLogSetParam(paramMap)
    assert.Nil(t, err)
    logMap["level"] = 4
    assert.Equal(t, logMap, result)
}

func TestCheckSystemParams(t *testing.T) {
    paramMap := make(map[string]string)
    operation := "init"
    err := CheckSystemParams(paramMap, config.ConfigureParams[operation])
    assert.Nil(t, err)

    operation = "set"
    paramMap[config.Region] = "xxx"
    err = CheckSystemParams(paramMap, config.ConfigureParams[operation])
    assert.Nil(t, err)
    delete(paramMap, config.Region)

    operation = "show"
    paramMap[config.ProfileField] = "test"
    err = CheckSystemParams(paramMap, config.ConfigureParams[operation])
    assert.Nil(t, err)

    operation = "delete"
    err = CheckSystemParams(paramMap, config.ConfigureParams[operation])
    assert.Nil(t, err)

    operation = "list"
    paramMap[config.OutputRows] = "profiles"
    delete(paramMap, config.ProfileField)
    err = CheckSystemParams(paramMap, config.ConfigureParams[operation])
    assert.Nil(t, err)
}
