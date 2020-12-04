// Copyright (c) Huawei Technologies Co., Ltd. 2020-2020. All rights reserved.
package cli

import (
    "bytes"
    "github.com/sirupsen/logrus"
    "github.com/stretchr/testify/assert"
    "hwcloudcli/config"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "io/ioutil"
    "os"
    "strings"
    "testing"
)

func TestPreProcessCommand(t *testing.T) {

    inputCommandStr1 := []string{"hcloud", "--debug", "--cli-region=XXX", "HWCloudCliTest", "ShowServer", "--server_id=XXXX"}
    commandStr1 := preProcessCommand(inputCommandStr1)
    assert.Equal(t, []string{"hcloud", "HWCloudCliTest", "ShowServer", "--debug", "--cli-region=XXX", "--server_id=XXXX"}, commandStr1)

    inputCommandStr2 := []string{"hcloud", "--debug", "--cli-region=XXX", "--output=XXX", "HWCloudCliTest", "ShowServer", "--server_id=XXXX"}
    commandStr2 := preProcessCommand(inputCommandStr2)
    assert.Equal(t, []string{"hcloud", "HWCloudCliTest", "ShowServer", "--output=XXX", "--debug", "--cli-region=XXX", "--server_id=XXXX"}, commandStr2)

    inputCommandStr3 := []string{"hcloud", "--debug", "--cli-region=XXX", "--cli-project-id=XXX"}
    commandStr3 := preProcessCommand(inputCommandStr3)
    assert.Equal(t, []string{"hcloud", "--debug", "--cli-region=XXX", "--cli-project-id=XXX"}, commandStr3)
}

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
    assert.False(t, result)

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
    assert.False(t, result)
}

func TestHasDuplicateParam(t *testing.T) {

    params := []string{"--cli-region=XXX", "--cli-project-id=XXX"}
    err := hasDuplicateParam(params)
    assert.Nil(t, err)
    params = []string{"--cli-region=region2", "--cli-project-id=project", "--cli-region=region1"}
    err = hasDuplicateParam(params)
    assert.NotNil(t, err)
}

func TestGetCommandParams(t *testing.T) {

    inputParams := []string{"hcloud", "update"}
    commandParams := getCommandParams(inputParams)
    assert.Equal(t, 0, len(commandParams))

    inputParams = []string{"hcloud", "update", "--help"}
    commandParams = getCommandParams(inputParams)
    assert.Equal(t, []string{"--help"}, commandParams)

    inputParams = []string{"hcloud", "configure", "set"}
    commandParams = getCommandParams(inputParams)
    assert.Equal(t, 0, len(commandParams))

    inputParams = []string{"hcloud", "configure", "set", "--cli-profile=test", "--output=table"}
    commandParams = getCommandParams(inputParams)
    assert.Equal(t, []string{"--cli-profile=test", "--output=table"}, commandParams)

    inputParams = []string{"hcloud", "HWCloudCliTest", "AddResource", "--page=2", "--cli-profile=test", "--output=table"}
    commandParams = getCommandParams(inputParams)
    assert.Equal(t, []string{"--page=2", "--cli-profile=test", "--output=table"}, commandParams)

    inputParams = []string{"hcloud", "AddResource", "AddResource"}
    commandParams = getCommandParams(inputParams)
    assert.Equal(t, 0, len(commandParams))
}

func TestCheckServiceCommand(t *testing.T) {
    write := new(bytes.Buffer)
    InnerRequestFlag = true
    serviceCmd := []string{"hcloud", "--cli-profile"}
    flag, isMultiple := checkServiceAndOperation(serviceCmd, write)
    assert.False(t, flag)
    assert.False(t, isMultiple)

    serviceCmd = []string{"hcloud", "asdf"}
    flag, isMultiple = checkServiceAndOperation(serviceCmd, write)
    assert.False(t, flag)
    assert.False(t, isMultiple)

    serviceCmd = []string{"hcloud", "HWCloudCliTest"}
    flag, isMultiple = checkServiceAndOperation(serviceCmd, write)
    assert.False(t, flag)
    assert.False(t, isMultiple)

    serviceCmd = []string{"hcloud", "HWCloudCliTest", "--help"}
    flag, isMultiple = checkServiceAndOperation(serviceCmd, write)
    assert.False(t, flag)
    assert.False(t, isMultiple)

    serviceCmd = []string{"hcloud", "HWCloudCliTest", "BindServerVirtualIp"}
    flag, isMultiple = checkServiceAndOperation(serviceCmd, write)
    assert.False(t, flag)
    assert.True(t, isMultiple)

    serviceCmd = []string{"hcloud", "HWCloudCliTest", "AddResource"}
    flag, isMultiple = checkServiceAndOperation(serviceCmd, write)
    assert.True(t, flag)
    assert.True(t, isMultiple)

    serviceCmd = []string{"hcloud", "HWCloudCliTest", "--output=json"}
    flag, isMultiple = checkServiceAndOperation(serviceCmd, write)
    assert.False(t, flag)
    assert.False(t, isMultiple)
}

func TestConstructCommand(t *testing.T) {
    InnerRequestFlag = true
    meta.SetDefaultPath()
    serviceCmd := []string{
        "hcloud",
        "HWCloudCliTest",
        "CreateAmberServers",
        "--cli-region=br-iaas-odin1",
        "--project_id=2b31ed520xxxxxxebedb6e57xxxxxxxx",
        "--identity.methods.1=password",
        "--identity.amber_array_info.async_invoke_request.test01=test01value",
        "--identity.amber_array_info.nics.1.subnet_id=157ee789-03ea-45b1-a698-76c92660dd83",
        "--cli-access-key=TESTACCESSKEYIDNUM01",
        "--cli-secret-key=TESTsecretKEYIDNUM01TESTsecretKEYIDNUM01",
    }

    command, _, _, err := constructCommand(serviceCmd, false)
    assert.Nil(t, err)
    assert.Equal(t, "HWCloudCliTest", command.service)
    assert.Equal(t, "CreateAmberServers", command.operation)
    assert.Equal(t, service, command.commandType)
    assert.False(t, command.isHelp)
}

func TestCheckRequiredParam(t *testing.T) {
    SetInnerRequestFlag()
    meta.SetDefaultPath()
    serviceCmd := []string{
        "hcloud",
        "HWCloudCliTest",
        "ListVpcs",
        "--X-Access-Token=v2",
        "--cli-region=br-iaas-odin1",
    }

    command, _, _, err := constructCommand(serviceCmd, false)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    inputParams := getCommandParams(serviceCmd)
    err = checkRequiredParam(&command, inputParams)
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

    command, _, _, err = constructCommand(serviceCmd, false)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    inputParams = getCommandParams(serviceCmd)
    err = checkRequiredParam(&command, inputParams)
    if err != nil {
        assert.Equal(t, "缺少必填参数: server.name", err.Error())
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
        "--body.external_fields.paramjson={\"id\":\"123\",\"name\":\"123\"}",
        "--external_fields.timestamps=7",
        "--external_fields.id=\"home\"",
    }
    upItem := make(map[string]interface{}, len(params))
    var indexParam int
    innerParam := meta.InnerParam{ParamName: "external_fields.{*}", Required: false,
        Position: paramPositionBody, ParamType: "object", Usage: "根据用户自定义数据类型,填入相应的数值。"}
    var err error
    for index := 0; index < len(params); index++ {
        input := params[index]
        inputKey, inputValue := getParamDetail(input)
        upItem[inputKey] = util.NullString
        err = checkAndSetParamValue(upItem, indexParam, inputKey, inputValue, innerParam)
        if err != nil {
            break
        }
    }
    assert.Nil(t, err)
    assert.Equal(t, upItem["body.external_fields.paramjson"].(map[string]interface{})["id"], "123")
}

func TestBuildBody(t *testing.T) {
    SetInnerRequestFlag()
    templateStr := `{
    "paths": {
        "": {
            "": {
                "parameters": [
                    {
                        "ip_address": "",
                        "ipv6_bandwidth": "",
                        "ipv6_enable": "",
                        "subnet_id": ""
                    }
                ],
                "responses": {
                    "": {
                        "ip_address": "",
                        "ipv6_bandwidth": "",
                        "ipv6_enable": "",
                        "subnet_id": ""
                    }
                },
                "schemes": [
                    ""
                ],
                "security": [
                    {
                        "": [
                            ""
                        ]
                    }
                ],
                "x_apigateway_access_control": [
                    ""
                ]
            }
        }
    }
    }`

    targetBody := `{
    "body": {
        "paths": {
            "aaaPaths1": {
                "bbbPaths2": {
                    "parameters": [
                        {
                            "ip_address": "192.168.0.128",
                            "ipv6_bandwidth": "f4cef064-c176-xxxx-xxxx-f51c79506666",
                            "ipv6_enable": true,
                            "subnet_id": "157ee789-03ea-45b1-a698-76c92660dd83"
                        },
                        {
                            "ip_address": "192.168.0.111",
                            "ipv6_bandwidth": "f4cef064-c176-xxxx-xxxx-f51c79507777",
                            "ipv6_enable": false,
                            "subnet_id": "157ee789-03ea-45b1-a698-76c92660dd83"
                        }
                    ],
                    "responses": {
                        "qqqResponses1": {
                            "ip_address": "192.168.0.128",
                            "ipv6_bandwidth": "f4cef064-c176-xxxx-xxxx-f51c79506666",
                            "ipv6_enable": true,
                            "subnet_id": "157ee789-03ea-45b1-a698-76c92660dd83"
                        },
                        "qqqResponses2": {
                            "ip_address": "192.168.0.128",
                            "ipv6_bandwidth": "f4cef064-c176-xxxx-xxxx-f51c79506666",
                            "ipv6_enable": false,
                            "subnet_id": "157ee789-03ea-45b1-a698-76c92660dd83"
                        }
                    },
                    "schemes": [
                        "dddSchemes1",
                        "dddSchemes2"
                    ],
                    "security": [
                        {
                            "fffSecurity11": [
                                "eee",
                                "rrr"
                            ],
                            "iiiSecurity13": [
                                "ooo"
                            ],
                            "ttttSecurity12": [
                                "yyyy",
                                "uuu"
                            ]
                        },
                        {
                            "pppSecurity21": [
                                "lll"
                            ]
                        }
                    ],
                    "x_apigateway_access_control": [
                        "x-apigateway-access-control1",
                        "x-apigateway-access-control2"
                    ]
                }
            }
        }
    }
    }`

    params := []string{
        "hcloud",
        "HWCloudCliTest",
        "ImportApiIntoApiGroup",
        "--paths.aaaPaths1.bbbPaths2.parameters.1.ip_address=192.168.0.128",
        "--paths.aaaPaths1.bbbPaths2.parameters.1.ipv6_bandwidth=f4cef064-c176-xxxx-xxxx-f51c79506666",
        "--paths.aaaPaths1.bbbPaths2.parameters.1.ipv6_enable=true",
        "--paths.aaaPaths1.bbbPaths2.parameters.1.subnet_id=157ee789-03ea-45b1-a698-76c92660dd83",
        "--paths.aaaPaths1.bbbPaths2.parameters.2.ip_address=192.168.0.111",
        "--paths.aaaPaths1.bbbPaths2.parameters.2.ipv6_bandwidth=f4cef064-c176-xxxx-xxxx-f51c79507777",
        "--paths.aaaPaths1.bbbPaths2.parameters.2.ipv6_enable=false",
        "--paths.aaaPaths1.bbbPaths2.parameters.2.subnet_id=157ee789-03ea-45b1-a698-76c92660dd83",
        "--paths.aaaPaths1.bbbPaths2.responses.qqqResponses1.ip_address=192.168.0.128",
        "--paths.aaaPaths1.bbbPaths2.responses.qqqResponses1.ipv6_bandwidth=f4cef064-c176-xxxx-xxxx-f51c79506666",
        "--paths.aaaPaths1.bbbPaths2.responses.qqqResponses1.ipv6_enable=true",
        "--paths.aaaPaths1.bbbPaths2.responses.qqqResponses1.subnet_id=157ee789-03ea-45b1-a698-76c92660dd83",
        "--paths.aaaPaths1.bbbPaths2.responses.qqqResponses2.ip_address=192.168.0.128",
        "--paths.aaaPaths1.bbbPaths2.responses.qqqResponses2.ipv6_bandwidth=f4cef064-c176-xxxx-xxxx-f51c79506666",
        "--paths.aaaPaths1.bbbPaths2.responses.qqqResponses2.ipv6_enable=false",
        "--paths.aaaPaths1.bbbPaths2.responses.qqqResponses2.subnet_id=157ee789-03ea-45b1-a698-76c92660dd83",
        "--paths.aaaPaths1.bbbPaths2.schemes.1=dddSchemes1",
        "--paths.aaaPaths1.bbbPaths2.schemes.2=dddSchemes2",
        "--paths.aaaPaths1.bbbPaths2.security.1.fffSecurity11.1=eee",
        "--paths.aaaPaths1.bbbPaths2.security.1.fffSecurity11.2=rrr",
        "--paths.aaaPaths1.bbbPaths2.security.1.ttttSecurity12.1=yyyy",
        "--paths.aaaPaths1.bbbPaths2.security.1.ttttSecurity12.2=uuu",
        "--paths.aaaPaths1.bbbPaths2.security.1.iiiSecurity13.1=ooo",
        "--paths.aaaPaths1.bbbPaths2.security.2.pppSecurity21.1=lll",
        "--paths.aaaPaths1.bbbPaths2.x_apigateway_access_control.1=x-apigateway-access-control1",
        "--paths.aaaPaths1.bbbPaths2.x_apigateway_access_control.2=x-apigateway-access-control2",
    }

    _, _, _, err := constructCommand(append(params, "--cli-region=br-iaas-odin1"), false)
    assert.Nil(t, err)

    inputParams := getCommandParams(params)
    assert.Nil(t, err)

    bodyMap := make(map[string]interface{})
    err = util.ConvertStrToMap(templateStr, &bodyMap)
    assert.Nil(t, err)

    templateMap := make(map[string]interface{})
    templateMap[paramPositionBody] = bodyMap

    objMap, _ := buildBody(inputParams, templateMap)
    objBodyStr, _ := util.ConvertMapToJsonStr(objMap)

    targetBody = strings.Replace(targetBody, util.NewlineSeparator, util.NullString, -1)
    targetBody = strings.Replace(targetBody, config.OneSpaceStr, util.NullString, -1)
    assert.Equal(t, targetBody, objBodyStr)
}

func TestDoConfigureCmd(t *testing.T) {
    SetInnerRequestFlag()
    meta.SetDefaultPath()
    configPath := meta.GetRootPath() + "config.json"
    _ = os.Remove(configPath)

    targetProfile := config.Profile{ProfileName: "test", AuthMode: "AKSK", AccessKeyId: "TESTACCESSKEYIDNUM01",
        SecretAccessKey: "TESTsecretKEYIDNUM01TESTsecretKEYIDNUM01", ConnectTimeout: 5, ReadTimeout: 10}
    cmd := []string{"hcloud", "configure", "set", "--cli-profile=test", "--cli-access-key=TESTACCESSKEYIDNUM01", "--cli-secret-key=TESTsecretKEYIDNUM01TESTsecretKEYIDNUM01"}
    write := new(bytes.Buffer)
    doConfigureCmd(cmd, write)
    profile, err := getCurrentProfile(nil)
    assert.Nil(t, err)
    conf, err := config.GetConfiguration()
    assert.Nil(t, err)

    targetProfile.SetConfiguration(&conf)
    err = targetProfile.SetEncryptAkAndSk(targetProfile.AccessKeyId, targetProfile.SecretAccessKey)
    assert.Nil(t, err)
    targetProfile.SetConfiguration(nil)
    profile.SetConfiguration(nil)
    assert.Equal(t, targetProfile, profile)

    param := []string{"--cli-profile=test"}
    profile, err = getCurrentProfile(param)
    assert.Nil(t, err)
    profile.SetConfiguration(nil)
    assert.Equal(t, targetProfile, profile)

    cmd = []string{"hcloud", "configure", "delete", "--cli-profile=test"}
    doConfigureCmd(cmd, write)
    profile, err = getCurrentProfile(param)
    assert.NotNil(t, err)

    profile.SetConfiguration(nil)
    assert.Equal(t, config.Profile{}, profile)

    targetProfile = config.Profile{ProfileName: "test", AuthMode: "token", XAuthToken: "1", ConnectTimeout: 5, ReadTimeout: 10}
    cmd = []string{"hcloud", "configure", "set", "--cli-profile=test", "--cli-x-auth-token=1"}
    doConfigureCmd(cmd, write)
    conf, err = config.GetConfiguration()
    assert.Nil(t, err)
    param = []string{"--cli-profile=test"}
    profile, err = getCurrentProfile(param)
    assert.Nil(t, err)
    targetProfile.SetConfiguration(&conf)
    targetProfile.SetEncryptToken(targetProfile.XAuthToken)
    targetProfile.SetConfiguration(nil)
    profile.SetConfiguration(nil)
    assert.Equal(t, targetProfile, profile)

    cmd = []string{"hcloud", "configure", "delete", "--cli-profile=test"}
    doConfigureCmd(cmd, write)
    profile, err = getCurrentProfile(param)
    assert.NotNil(t, err)
    profile.SetConfiguration(nil)
    assert.Equal(t, config.Profile{}, profile)

    cmd = []string{"hcloud", "configure"}
    write.Reset()
    doConfigureCmd(cmd, write)
    expet := "配置管理, 进行profile配置添加、删除和修改等操作\n\nUsage:\n  hcloud configure <operation> --param1=value1 ..."
    assert.Contains(t, write.String(), expet)

    cmd = []string{"hcloud", "configure", "--help"}
    write.Reset()
    doConfigureCmd(cmd, write)
    assert.Contains(t, write.String(), expet)

    cmd = []string{"hcloud", "configure", "selp"}
    write.Reset()
    doConfigureCmd(cmd, write)
    assert.Contains(t, write.String(), expet)

    cmd = []string{"hcloud", "configure", "show", "--help"}
    write.Reset()
    doConfigureCmd(cmd, write)
    expet = "\nHCloud (Huawei Cloud CLI) Version 0.1 Copyright(C) 2020 www.huaweicloud.com\n\nDescription:\n  打印特定profile" +
        "信息\n\nUsage:\n  hcloud configure show --profile=profileName [--output-cols=name,mode,accessKeyId,secretAccessKey]" +
        "\n\nParams:\n  --profile <cli-profile>\n    required    string    指定profile\n  --output-rows <cli-output-rows>\n" +
        "    optional    string    表格化输出时,指定需要打印的层级\n  --output-cols <cli-output-cols>\n    optional    string" +
        "    表格化输出时,指定需要打印的字段\n  --output-num <cli-output-num>\n    optional    string    表格化输出时,是否打印行" +
        "号\n"
    assert.Equal(t, expet, write.String())

    _ = os.Remove(configPath)
}

func TestDoLogCmd(t *testing.T) {
    SetInnerRequestFlag()
    meta.SetDefaultPath()
    logConfigPath := meta.GetRootPath() + util.CliLogConfigName
    _ = os.Remove(logConfigPath)
    cmd := []string{"hcloud", "log", "set", "--level=info", "--max-file-size=5", "--max-file-num=3", "--retention-period=30"}
    write := new(bytes.Buffer)
    doLogCmd(cmd, write)
    cliLogger, err := config.GetLogConfig()
    assert.Nil(t, err)
    assert.Equal(t, logrus.InfoLevel, cliLogger.LogLevel)
    assert.Equal(t, int64(5), cliLogger.MaxFileSize)
    assert.Equal(t, 3, cliLogger.MaxFileNum)
    assert.Equal(t, 30, cliLogger.LogRetentionPeriod)
    cmd = []string{"hcloud", "log", "show"}
    write.Reset()
    doLogCmd(cmd, write)
    expect := "{\n  \"logLevel\": \"info\",\n  \"logRetentionPeriod\": 30,\n  \"maxFileNum\": 3,\n  \"maxFileSize\": 5\n}\n"
    assert.Equal(t, expect, write.String())
    _ = os.Remove(logConfigPath)
}

func TestParseCliInputParam(t *testing.T) {
    cmd := []string{"hcloud", "configure", "set", "--profile=test", "--mode=token", "--X-Auth-Token=1"}
    targetMap := make(map[string]string)
    targetMap[config.XAuthToken] = "1"
    targetMap[config.Mode] = "token"
    targetMap[config.ProfileField] = "test"

    paramMap := parseInputParamToMap(cmd, true)
    assert.Equal(t, targetMap, paramMap)

    cmd = []string{"hcloud", "configure", "set", "--cli-profile=", "--cli-mode=token", "--cli-x-auth-token=1"}
    paramMap = parseInputParamToMap(cmd, true)
    assert.Equal(t, map[string]string{config.ModeWithCli: "token", config.XAuthTokenWithCli: "1"}, paramMap)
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

    cmd = []string{"hcloud", "configure", "set", "--profile=test", "--mode=token", "--X-Auth-Token=1", "--region"}
    paramMap, err = getParamMapAndCheck(operation, cmd)
    assert.Nil(t, err)
    assert.Equal(t, map[string]string{config.Mode: "token", config.ProfileField: "test", config.XAuthToken: "1"}, paramMap)

    cmd = []string{"hcloud", "configure"}
    paramMap, _ = getParamMapAndCheck(operation, cmd)
    assert.Nil(t, paramMap)
}

func TestTransformParam(t *testing.T) {
    key := "cli-username"
    value := "xxxx"
    ctx := &Context{}
    err := ctx.transformParam(key, value, true, false)
    assert.Nil(t, err)
    expectParam := util.ParamPrefix + key + util.EqualSign + value
    assert.True(t, len(ctx.authParams) == 1)
    assert.Equal(t, expectParam, ctx.authParams[0])
}

func TestCreateAndSetAnonymousProfile(t *testing.T) {
    cliContext := &Context{}
    option := []string{"--cli-profile=test"}
    authParam := []string{"--cli-access-key=TESTACCESSKEYIDNUM01", "--cli-secret-key=TESTsecretKEYIDNUM01TESTsecretKEYIDNUM01"}
    cliContext.options = option
    cliContext.authParams = authParam

    err := createAndSetAnonymousProfile(cliContext)
    assert.NotNil(t, err)

    expectProfile := &config.Profile{
        AuthMode:        meta.AkSk,
        AccessKeyId:     "x",
        SecretAccessKey: "xxx",
    }

    cliContext.options = []string{}
    err = createAndSetAnonymousProfile(cliContext)
    assert.Nil(t, err)
    assert.Equal(t, expectProfile.AuthMode, cliContext.profile.AuthMode)
}

func TestCreateUserProfile(t *testing.T) {
    cliContext := &Context{}
    intputParam := []string{"hcloud", "HWCloudCliTest", "--offset=1", "--cli-domain=xxx", "--cli-username=x", "--cli-password=xx", "--cli-region=x", "--project_id=xxx"}
    cliContext.inputParams = intputParam

    err := createAndSetUserProfile(cliContext)
    assert.NotNil(t, err)
}

func TestIsSuccess(t *testing.T) {
    statusCode := 401
    assert.False(t, isSuccess(statusCode))

    statusCode = 201
    assert.True(t, isSuccess(statusCode))
}

func TestIsConnectError(t *testing.T) {
    statusCode := 401
    assert.False(t, isConnectError(statusCode))

    statusCode = 503
    assert.True(t, isConnectError(statusCode))
}

func TestNeedPrintBody(t *testing.T) {
    result := needPrintBody("obs", "GetObject")
    assert.False(t, result)

    result = needPrintBody("HWCloudCliTest", "AddResource")
    assert.True(t, result)
}

func TestIsServerError(t *testing.T) {
    statusCode := 502
    result := isServerError(statusCode)
    assert.True(t, result)

    statusCode = 201
    result = isServerError(statusCode)
    assert.False(t, result)
}

func TestInitObsOperation(t *testing.T) {
    cmd := Command{operation: "GetObject"}
    initObsOperation(&cmd)
    assert.NotNil(t, cmd.HandleAfterRequest)

    cmd = Command{operation: "PutObject"}
    initObsOperation(&cmd)
    assert.Nil(t, cmd.HandleAfterRequest)
}

func TestConstructUrl(t *testing.T) {
    result := constructUrl("https", "iam.cn-north-1.myhuaweicloud.com", "/v3/auth/tokens", "")
    assert.Equal(t, "https://iam.cn-north-1.myhuaweicloud.com/v3/auth/tokens", result)
}

func TestInitIamOperation(t *testing.T) {
    InnerRequestFlag = true
    cmd := Command{operation: "KeystoneCreateUserTokenByPassword"}
    initIamOperation(&cmd)
    assert.NotNil(t, cmd.HandleAfterRequest)

    cmd = Command{operation: "KeystoneValidateToken"}
    initIamOperation(&cmd)
    assert.Nil(t, cmd.HandleAfterRequest)
}

func TestIsServiceValid(t *testing.T) {
    InnerRequestFlag = true
    meta.SetDefaultPath()
    stardardService, result := isServiceValid("hwcloudclitest")
    assert.Equal(t, "HWCloudCliTest", stardardService)
    assert.Nil(t, result)

    stardardService, result = isServiceValid("HWCloUDCliTest")
    assert.Equal(t, "HWCloudCliTest", stardardService)
    assert.Nil(t, result)

    stardardService, result = isServiceValid("hwCloudCliTest")
    assert.Equal(t, "HWCloudCliTest", stardardService)
    assert.Nil(t, result)

    stardardService, result = isServiceValid("HWCloudCliTest")
    assert.Equal(t, "HWCloudCliTest", stardardService)
    assert.Nil(t, result)

    stardardService, result = isServiceValid("test")
    assert.Equal(t, "test", stardardService)
    assert.NotNil(t, result)
}

func TestIsOperationValid(t *testing.T) {
    InnerRequestFlag = true
    meta.SetDefaultPath()
    result, isMultiple, stardardOperation := isOperationValid("HWCloudCliTest", "CreateDCSInstance")
    assert.Equal(t, "CreateDCSInstance", strings.Split(stardardOperation, "/")[0])
    assert.True(t, result)
    assert.True(t, isMultiple)
    result, isMultiple, stardardOperation = isOperationValid("HWCloudCliTest", "CreatedCSInstance")
    assert.Equal(t, "CreateDCSInstance", strings.Split(stardardOperation, "/")[0])
    assert.True(t, result)
    assert.True(t, isMultiple)
    result, isMultiple, stardardOperation = isOperationValid("HWCloudCliTest", "crEAtedCSInstance")
    assert.Equal(t, "CreateDCSInstance", strings.Split(stardardOperation, "/")[0])
    assert.True(t, result)
    assert.True(t, isMultiple)
    result, isMultiple, stardardOperation = isOperationValid("HWCloudCliTest", "CREATEDCSINSTANCE")
    assert.Equal(t, "CreateDCSInstance", strings.Split(stardardOperation, "/")[0])
    assert.True(t, result)
    assert.True(t, isMultiple)
    result, isMultiple, stardardOperation = isOperationValid("HWCloudCliTest", "CreateDCSInstanceTEST")
    assert.Equal(t, "CreateDCSInstanceTEST", strings.Split(stardardOperation, "/")[0])
    assert.False(t, result)
    assert.True(t, isMultiple)
}

func TestGetRegionForYaml(t *testing.T) {
    serviceCmd := []string{
        "hcloud",
        "HWCloudCliTest",
        "CreateDCSInstance",
        "--project_id=123",
        "--cli-region=br-iaas-odin1",
    }
    region, _ := getRegionForYaml(serviceCmd, "HWCloudCliTest", "CreateDCSInstance", false)
    assert.Equal(t, "br-iaas-odin1", region)

    serviceCmd = []string{
        "hcloud",
        "HWCloudCliTest",
        "CreateDCSInstance",
        "--project_id=123",
    }
    region, _ = getRegionForYaml(serviceCmd, "HWCloudCliTest", "CreateDCSInstance", false)
    assert.Equal(t, util.NullString, region)
}

func TestCheckRegion(t *testing.T) {
    var command Command
    command.service = "HWCloudCliTest"
    command.operation = "CreateDCSInstance"
    err := checkRegion(command, "br-iaas-odin1", config.IndexInitValue)
    assert.Nil(t, err)
    command.service = "HWCloudCliTest123"
    err = checkRegion(command, "br-iaas-odin1", config.IndexInitValue)
    assert.NotNil(t, err)
}

func TestSetTableParams(t *testing.T) {
    apiDef := meta.ApiDefinition{}
    var cliContext Context
    cliContext.options = []string{"--cli-region=cn-north-7", "--cli-output-cols=Name,CreationDate", "--cli-output-rows=ListAllMyBucketsResult.Buckets.Bucket[0]"}
    setTableParams(&cliContext, &apiDef)
    assert.Equal(t, "ListAllMyBucketsResult.Buckets.Bucket[0]", apiDef.Output.TableFormat.TablePath)
    column1 := util.Column{
        Name:    "NO.",
        ColPath: "@index",
        Align:   util.AlignCentre,
    }
    column2 := util.Column{
        Name:  "Name",
        Align: util.AlignCentre,
    }
    column3 := util.Column{
        Name:  "CreationDate",
        Align: util.AlignCentre,
    }
    var columns []util.Column
    columns = append(append(append(columns, column1), column2), column3)
    assert.Equal(t, columns, apiDef.Output.TableFormat.Columns)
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

func TestOperatorMeta(t *testing.T) {
    write := new(bytes.Buffer)
    paramMap := map[string][]string{
        "meta": []string{"hcloud", "meta"},
        "help": []string{"hcloud", "meta", "--help", "--clear"},
        "a":    []string{"hcloud", "meta", "--a", "--clear"},
    }
    expect := "\nHCloud (Huawei Cloud CLI) Version " + config.GetVersion() + " Copyright(C) 2020 www.huaweicloud.com\n\n" +
        "Operation:\n\nDescription:\n  清除本地缓存\n\nUsage:\n  hcloud meta --clear\n\nParams:\n  --clear\n"
    for _, value := range paramMap {
        write.Reset()
        operatorMeta(value, write)
        if util.IsWindows() {
            assert.Equal(t, expect, write.String())
        } else {
            expect = "\nHCloud (Huawei Cloud CLI) Version " + config.GetVersion() + " Copyright(C) 2020 www.huaweicloud.com\n\n" +
                "Operation:\n  meta\n\nDescription:\n  清除本地缓存\n\nUsage:\n  hcloud meta --clear\n\nParams:\n  --clear\n"
            assert.Equal(t, expect, write.String())
        }
    }

    write.Reset()
    pathParams := []string{"hcloud", "meta", "--clear"}
    operatorMeta(pathParams, write)
    assert.Equal(t, util.NullString, write.String())
}

func TestDoAutoCompleteCmd(t *testing.T) {
    write := new(bytes.Buffer)
    paramMap := map[string][]string{
        "meta": []string{"hcloud", "auto-complete"},
        "help": []string{"hcloud", "auto-complete", "--help"},
        "a":    []string{"hcloud", "auto-complete", "--clear"},
    }
    expect := "\nHCloud (Huawei Cloud CLI) Version " + config.GetVersion() + " Copyright(C) 2020 www.huaweicloud.com\n\n" +
        "Description:\n  命令行自动补全开关, 包含自动补全的开启和关闭\n\nUsage:\n  hcloud auto-complete <operation>\n\nAvailable Operations:\n"
    for _, value := range paramMap {
        write.Reset()
        doAutoCompleteCmd(value, write)
        if util.IsWindows() {
            assert.Equal(t, expect, write.String())
        } else {
            expect = "\nHCloud (Huawei Cloud CLI) Version " + config.GetVersion() + " Copyright(C) 2020 www.huaweicloud.com\n\n" +
                "Description:\n  命令行自动补全开关, 包含自动补全的开启和关闭\n\nUsage:\n  hcloud auto-complete <operation>\n\nAvailable Operations:\n  on\n  off\n"
            assert.Equal(t, expect, write.String())
        }
    }

    write.Reset()
    pathParams := []string{"hcloud", "auto-complete", "on"}
    doAutoCompleteCmd(pathParams, write)
    assert.Equal(t, util.NullString, write.String())

    write.Reset()
    pathParams = []string{"hcloud", "auto-complete", "off"}
    doAutoCompleteCmd(pathParams, write)
    assert.Equal(t, util.NullString, write.String())

    write.Reset()
    pathParams = []string{"hcloud", "auto-complete", "on", "--help"}
    doAutoCompleteCmd(pathParams, write)
    expect = "\nHCloud (Huawei Cloud CLI) Version " + config.GetVersion() + " Copyright(C) 2020 www.huaweicloud.com\n\n" +
        "Description:\n  开启自动补全功能\n\nUsage:\n  hcloud auto-complete on\n"
    assert.Equal(t, expect, write.String())

    write.Reset()
    pathParams = []string{"hcloud", "auto-complete", "off", "--help"}
    doAutoCompleteCmd(pathParams, write)
    expect = "\nHCloud (Huawei Cloud CLI) Version " + config.GetVersion() + " Copyright(C) 2020 www.huaweicloud.com\n\n" +
        "Description:\n  关闭自动补全功能\n\nUsage:\n  hcloud auto-complete off\n"
    assert.Equal(t, expect, write.String())
}

func TestObsReadFile(t *testing.T) {
    fileName := "Test.json"
    fileContent := "HUA WEI CLOUD CLI"
    bodyByte := []byte(fileContent)
    filePath, _ := os.Getwd()
    _ = ioutil.WriteFile(filePath+string(os.PathSeparator)+fileName, bodyByte, 0600)
    cliContext := &Context{}
    pathParams := []string{"--objectName=Test.json"}
    cliContext.pathParams = pathParams
    cliRequest := &meta.CLIRequest{}
    _ = obsReadFile(cliContext, cliRequest)
    _ = os.Remove(filePath + string(os.PathSeparator) + fileName)
    assert.Equal(t, bodyByte, cliRequest.Body)
    assert.Equal(t, "application/json", cliRequest.ContentType)
}

func TestIsContainParamIgnoreCase(t *testing.T) {
    InnerRequestFlag = true
    meta.SetDefaultPath()
    remoteServices, _, _, err := getAllService()
    assert.Nil(t, err)
    contain, value := isContainParamIgnoreCase(remoteServices[0], remoteServices)
    assert.True(t, contain)
    assert.Equal(t, remoteServices[0], value)
}

func TestApiContainParamIgnoreCase(t *testing.T) {
    InnerRequestFlag = true
    meta.SetDefaultPath()
    operations, _, err := getServiceOperations("HWCloudCliTest")
    assert.Nil(t, err)
    var api string
    for operation := range operations.ApiList {
        api = operation
        break
    }
    contain, value := apiContainParamIgnoreCase(api, operations.ApiList)
    assert.True(t, contain)
    assert.Equal(t, api, strings.Split(value, refSeparator)[0])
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

func TestIsInParamWhitelist(t *testing.T) {
    InnerRequestFlag = true
    meta.SetDefaultPath()
    config.SetLanguage()
    whitelist := isInParamWhitelist("x-auth-token")
    assert.True(t, whitelist)
    whitelist = isInParamWhitelist("value")
    assert.False(t, whitelist)
}

func TestGetFileDirAndName(t *testing.T) {
    paramValue := "test.json"
    filePathTemp, _ := os.Getwd()
    dir, fileName, err := GetFileDirAndName(paramValue)
    assert.Nil(t, err)
    assert.Equal(t, dir, filePathTemp)
    assert.Equal(t, fileName, paramValue)

    paramValue2 := "D:/TEST/test.json"
    dir, fileName, err = GetFileDirAndName(paramValue2)
    assert.Nil(t, err)
    splits := strings.Split(dir, string(os.PathSeparator))
    assert.Equal(t, splits[0], "D:")
    assert.Equal(t, splits[1], "TEST")
    assert.Equal(t, fileName, "test.json")
}

func TestGetContentTypeParam(t *testing.T) {
    headersParams := []string{"--Content-Type=\"application/json\"", "--X-Domain-Id=1232456789990998"}

    ok := getContentTypeParam(headersParams)
    assert.True(t, ok)
    headersParams2 := []string{"--X-Domain-Id=1232456789990998"}
    ok = getContentTypeParam(headersParams2)
    assert.False(t, ok)
}

func TestSetArray(t *testing.T) {
    ms1 := map[string]interface{}{
        "id":   "11",
        "type": 0,
    }
    ms2 := make([]interface{}, 0)
    ms2 = append(ms2, ms1)
    assert.Equal(t, ms2, setArray(ms2))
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
        Pattern:   "^[A-Z0-9]{20}$",
    }
    err = checkNotBodyParam("123", innerParam)
    assert.NotNil(t, err)
    err = checkNotBodyParam("8NVTMTXXXXXXXXRCKIOV", innerParam)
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
        ParamType: "integer",
        Maximum:   8,
        Minimum:   3,
    }
    err = checkNotBodyParam("1", innerParam)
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
    assert.NotNil(t, err)
}

func TestTransArrayQueryParam(t *testing.T) {
    innerParam := meta.InnerParam{
        ParamName: "a.b.[N]",
        Position:  paramPositionQuery,
        ParamType: "array<string>",
        MinItems:  0,
        MaxItems:  3,
    }
    paramKey, err := transArrayQueryParam("a.b.2", "Java", &innerParam)
    assert.Nil(t, err)
    assert.Equal(t, "a.b", paramKey)
    paramKey, err = transArrayQueryParam("a.b.4", "Java", &innerParam)
    assert.NotNil(t, err)
    assert.Equal(t, "a.b.4", paramKey)
    innerParam = meta.InnerParam{
        ParamName: "a.b.[N]",
        Position:  paramPositionQuery,
        ParamType: "array<number>",
        MinItems:  0,
        MaxItems:  3,
    }
    paramKey, err = transArrayQueryParam("a.b.2", "10.9", &innerParam)
    assert.Nil(t, err)
    assert.Equal(t, "a.b", paramKey)
    paramKey, err = transArrayQueryParam("a.b.4", "10.9", &innerParam)
    assert.NotNil(t, err)
    assert.Equal(t, "a.b.4", paramKey)
    innerParam = meta.InnerParam{
        ParamName: "a.[N]",
        Position:  paramPositionQuery,
        ParamType: "array<integer>",
        MinItems:  0,
        MaxItems:  3,
    }
    paramKey, err = transArrayQueryParam("a.2", "100", &innerParam)
    assert.Nil(t, err)
    assert.Equal(t, "a", paramKey)
    paramKey, err = transArrayQueryParam("a.4", "100", &innerParam)
    assert.NotNil(t, err)
    assert.Equal(t, "a.4", paramKey)
}

func TestGetInputJsonFile(t *testing.T) {
    ctx := &Context{options: []string{}}
    err := ctx.getInputJsonFile()
    assert.Nil(t, err)
    ctx.options = append(ctx.options, "--cli-jsonInput=aa.bb")
    err = ctx.getInputJsonFile()
    assert.NotNil(t, err)
}

func TestGetItemValueByName(t *testing.T) {
    var inputs []string
    value := getItemValueByName(inputs, paramPositionPath)
    assert.Equal(t, util.NullString, value)
    inputs = append(inputs, "--query=aabb")
    value = getItemValueByName(inputs, paramPositionQuery)
    assert.Equal(t, "aabb", value)
}

func TestProcessServiceCommand(t *testing.T) {
    InnerRequestFlag = true
    meta.SetDefaultPath()
    serviceCmd := []string{hCloud, "HWCloudCliTest", "CreateDbUser", paramHelp}
    write := new(bytes.Buffer)
    processServiceCommand(serviceCmd, write)
    assert.True(t, true)

    serviceCmd = []string{
        hCloud,
        "HWCloudCliTest",
        "ApiexplorerAuthFalse",
        "--Authorization=Basic xxxxxxxxxxxxxxxxxnMjM0",
        "--clientType=0",
        "--account=huuu@cooo",
        "--connect-timeout=5",
        "--read-timeout=13",
        "--cli-read-timeout=13",
    }
    processServiceCommand(serviceCmd, write)
    assert.True(t, true)

    serviceCmd = []string{
        hCloud,
        "HWCloudCliTest",
        "ApiexplorerAuthFalse",
        "--Authorization=Basic xxxxxxxxxxxxxxxxxnMjM0",
        "--clientType=0",
        "--account=huuu@cooo",
        "--connect-timeout=5",
        "--read-timeout=13",
        "--cli-connect-timeout=0",
    }
    processServiceCommand(serviceCmd, write)
    assert.True(t, true)
}

func TestSetCliIsMutual(t *testing.T) {
    cmd := []string{hCloud, "HWCloudCliTest", "CreateDbUser"}
    SetCliIsMutual(cmd)
    assert.False(t, config.IsMutual)

    cmd = []string{hCloud, "HWCloudCliTest", "CreateDbUser", "-y"}
    SetCliIsMutual(cmd)
    assert.True(t, config.IsMutual)

    cmd = []string{hCloud, "HWCloudCliTest", "CreateDbUser", "-Y"}
    SetCliIsMutual(cmd)
    assert.True(t, config.IsMutual)
}
