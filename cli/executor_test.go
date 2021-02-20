// Copyright (c) Huawei Technologies Co., Ltd. 2020-2021. All rights reserved.
package cli

import (
    "github.com/c-bata/go-prompt"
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

func TestCheckServiceCommand(t *testing.T) {
    write.Reset()
    InnerRequestFlag = true
    serviceCmd := []string{"hcloud", "--cli-profile"}
    command := &Command{}
    flag := checkServiceAndOperation(serviceCmd, command, write)
    assert.False(t, flag)
    assert.False(t, command.isMultiple)

    serviceCmd = []string{"hcloud", "asdf"}
    command.isMultiple = false
    flag = checkServiceAndOperation(serviceCmd, command, write)
    assert.False(t, flag)
    assert.False(t, command.isMultiple)

    serviceCmd = []string{"hcloud", "HWCloudCliTest"}
    command.isMultiple = false
    flag = checkServiceAndOperation(serviceCmd, command, write)
    assert.False(t, flag)
    assert.False(t, command.isMultiple)

    serviceCmd = []string{"hcloud", "HWCloudCliTest", "--help"}
    command.isMultiple = false
    flag = checkServiceAndOperation(serviceCmd, command, write)
    assert.False(t, flag)
    assert.False(t, command.isMultiple)

    serviceCmd = []string{"hcloud", "HWCloudCliTest", "BindServerVirtualIp"}
    command.isMultiple = false
    flag = checkServiceAndOperation(serviceCmd, command, write)
    assert.False(t, flag)
    assert.False(t, command.isMultiple)

    serviceCmd = []string{"hcloud", "HWCloudCliTest", "AddResource"}
    command.isMultiple = false
    flag = checkServiceAndOperation(serviceCmd, command, write)
    assert.True(t, flag)
    assert.True(t, command.isMultiple)

    serviceCmd = []string{"hcloud", "HWCloudCliTest", "--output=json"}
    command.isMultiple = false
    flag = checkServiceAndOperation(serviceCmd, command, write)
    assert.False(t, flag)
    assert.False(t, command.isMultiple)
}

func TestConstructCommand(t *testing.T) {
    InnerRequestFlag = true
    _ = meta.SetDefaultPath()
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
    command := &Command{service: "HWCloudCliTest", operation: "CreateAmberServers", isMultiple: false}
    _, _, err := constructCommand(serviceCmd, command)
    assert.Nil(t, err)
    assert.Equal(t, "HWCloudCliTest", command.service)
    assert.Equal(t, "CreateAmberServers", command.operation)
    assert.Equal(t, service, command.commandType)
    assert.False(t, command.isHelp)
}

var (
    buildBodyTemplateStr = `{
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

    buildBodyTargetBody = `{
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
)

func TestBuildBody(t *testing.T) {
    SetInnerRequestFlag()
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
    command := &Command{service: "HWCloudCliTest", operation: "ImportApiIntoApiGroup", isMultiple: false}
    _, _, err := constructCommand(append(params, "--cli-region=br-iaas-odin1"), command)
    assert.Nil(t, err)

    bodyMap := make(map[string]interface{})
    err = util.ConvertStrToMap(buildBodyTemplateStr, &bodyMap)
    assert.Nil(t, err)

    templateMap := make(map[string]interface{})
    templateMap[paramPositionBody] = bodyMap

    objMap, _ := buildBody(params[3:], templateMap)
    objBodyStr, _ := util.ConvertMapToJsonStr(objMap)

    buildBodyTargetBody = strings.Replace(buildBodyTargetBody, util.NewlineSeparator, util.NullString, -1)
    buildBodyTargetBody = strings.Replace(buildBodyTargetBody, util.OneSpaceStr, util.NullString, -1)
    assert.Equal(t, buildBodyTargetBody, objBodyStr)
}

var doConfigureCmdExpect = `
HCloud (Huawei Cloud CLI) Version ` + config.GetVersion() + ` Copyright(C) 2020 www.huaweicloud.com

Description:
  打印特定profile信息

Usage:
  hcloud configure show --profile=profileName [--output-cols=name,mode,accessKeyId,secretAccessKey]

Params:
  --profile <cli-profile>
    required    string    指定profile
  --output-rows <cli-output-rows>
    optional    string    表格化输出时,指定需要打印的层级
  --output-cols <cli-output-cols>
    optional    string    表格化输出时,指定需要打印的字段
  --output-num <cli-output-num>
    optional    string    表格化输出时,是否打印行号
`

func TestDoConfigureCmd(t *testing.T) {
    SetInnerRequestFlag()
    _ = meta.SetDefaultPath()
    configPath := meta.GetRootPath() + "config.json"
    _ = os.Remove(configPath)

    targetProfile := config.Profile{ProfileName: "test", AuthMode: "AKSK", AccessKeyId: "TESTACCESSKEYIDNUM01",
        SecretAccessKey: "TESTsecretKEYIDNUM01TESTsecretKEYIDNUM01", ConnectTimeout: 5, ReadTimeout: 10}
    cmd := []string{"hcloud", "configure", "set", "--cli-profile=test", "--cli-access-key=TESTACCESSKEYIDNUM01", "--cli-secret-key=TESTsecretKEYIDNUM01TESTsecretKEYIDNUM01"}
    write.Reset()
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
    err = targetProfile.SetEncryptToken(targetProfile.XAuthToken)
    assert.Nil(t, err)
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
    expet := "配置管理,进行profile配置添加、删除和修改等操作\n\nUsage:\n  hcloud configure <operation> --param1=value1 ..."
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
    assert.Equal(t, doConfigureCmdExpect, write.String())

    _ = os.Remove(configPath)
}

func TestDoLogCmd(t *testing.T) {
    SetInnerRequestFlag()
    _ = meta.SetDefaultPath()
    logConfigPath := meta.GetRootPath() + util.CliLogConfigName
    _ = os.Remove(logConfigPath)
    cmd := []string{"hcloud", "log", "set", "--level=info", "--max-file-size=5", "--max-file-num=3", "--retention-period=30"}
    write.Reset()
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
    expect := `{
  "maxFileSize": 5,
  "maxFileNum": 3,
  "logLevel": "info",
  "logRetentionPeriod": 30
}
`
    assert.Equal(t, expect, write.String())
    _ = os.Remove(logConfigPath)
}

func TestParseCliInputParam(t *testing.T) {
    cmd := []string{"hcloud", "configure", "set", "--profile=test", "--mode=token", "--X-Auth-Token=1"}
    targetMap := make(map[string]string)
    targetMap[config.XAuthToken] = "1"
    targetMap[config.Mode] = "token"
    targetMap[config.ProfileField] = "test"

    paramMap := parseInputParamToMap(cmd[3:])
    assert.Equal(t, targetMap, paramMap)

    cmd = []string{"hcloud", "configure", "set", "--cli-mode=token", "--cli-x-auth-token=1"}
    paramMap = parseInputParamToMap(cmd[3:])
    assert.Equal(t, map[string]string{config.ModeWithCli: "token", config.XAuthTokenWithCli: "1"}, paramMap)
}

func TestCreateUserProfile(t *testing.T) {
    cliContext := &Context{}
    inputParam := []string{"hcloud", "HWCloudCliTest", "--offset=1", "--cli-domain=xxx", "--cli-username=x", "--cli-password=xx", "--cli-region=x", "--project_id=xxx"}
    cliContext.inputParams = inputParam
    profile := &config.Profile{Region: "x", ProjectId: "xxx"}
    err := createAndSetUserProfile(cliContext, profile)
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
    _ = meta.SetDefaultPath()
    standardService, category, result := isServiceValid("hwcloudclitest")
    assert.Equal(t, "HWCloudCliTest", standardService)
    assert.Equal(t, "测试", category)
    assert.Nil(t, result)

    standardService, category, result = isServiceValid("HWCloUDCliTest")
    assert.Equal(t, "HWCloudCliTest", standardService)
    assert.Equal(t, "测试", category)
    assert.Nil(t, result)

    standardService, category, result = isServiceValid("hwCloudCliTest")
    assert.Equal(t, "HWCloudCliTest", standardService)
    assert.Equal(t, "测试", category)
    assert.Nil(t, result)

    standardService, category, result = isServiceValid("HWCloudCliTest")
    assert.Equal(t, "HWCloudCliTest", standardService)
    assert.Equal(t, "测试", category)
    assert.Nil(t, result)

    standardService, category, result = isServiceValid("test")
    assert.Equal(t, "", category)
    assert.Equal(t, "test", standardService)
    assert.NotNil(t, result)
}

func TestCheckServiceValid(t *testing.T) {
    serviceDefinition :=
        []meta.ServiceDefinition{
            {Service: prompt.Suggest{Text: "HWCloudCliTest"}, Category: "Test", IsGlobal: false},
            {Service: prompt.Suggest{Text: "VPC"}, Category: "网络", IsGlobal: false},
            {Service: prompt.Suggest{Text: "IAM"}, Category: "管理与部署", IsGlobal: true},
        }
    tempGlobal := config.IsGlobalService
    standardService, category, valid := checkServiceValid("hwcloudclitest", serviceDefinition)
    assert.Equal(t, "HWCloudCliTest", standardService)
    assert.Equal(t, "Test", category)
    assert.True(t, valid)
    assert.False(t, config.IsGlobalService)
    standardService, category, valid = checkServiceValid("hwcloud", serviceDefinition)
    assert.Equal(t, util.NullString, standardService)
    assert.Equal(t, util.NullString, category)
    assert.False(t, valid)
    assert.False(t, config.IsGlobalService)
    standardService, category, valid = checkServiceValid("IAM", serviceDefinition)
    assert.Equal(t, "IAM", standardService)
    assert.Equal(t, "管理与部署", category)
    assert.True(t, valid)
    assert.True(t, config.IsGlobalService)
    config.IsGlobalService = tempGlobal
}

func TestIsOperationValid(t *testing.T) {
    InnerRequestFlag = true
    _ = meta.SetDefaultPath()
    command := &Command{service: "HWCloudCliTest"}
    operationList, err := isOperationValid(command, "CreateDCSInstance")
    assert.Nil(t, err)
    assert.Equal(t, "CreateDCSInstance", strings.Split(command.operation, "/")[0])
    assert.True(t, operationList.IsMultiple)
    operationList, err = isOperationValid(command, "CreatedCSInstance")
    assert.Nil(t, err)
    assert.Equal(t, "CreateDCSInstance", strings.Split(command.operation, "/")[0])
    assert.True(t, operationList.IsMultiple)
    operationList, err = isOperationValid(command, "crEAtedCSInstance")
    assert.Nil(t, err)
    assert.Equal(t, "CreateDCSInstance", strings.Split(command.operation, "/")[0])
    assert.True(t, operationList.IsMultiple)
    operationList, err = isOperationValid(command, "CREATEDCSINSTANCE")
    assert.Nil(t, err)
    assert.Equal(t, "CreateDCSInstance", strings.Split(command.operation, "/")[0])
    assert.True(t, operationList.IsMultiple)
    operationList, err = isOperationValid(command, "CreateDCSInstanceTEST")
    assert.NotNil(t, err)
    assert.NotEqual(t, "CreateDCSInstanceTEST", strings.Split(command.operation, "/")[0])
    assert.True(t, operationList.IsMultiple)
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
    command := &Command{service: "HWCloudCliTest", operation: "CreateDCSInstance"}
    err := checkRegion(command, "br-iaas-odin1", config.IndexInitValue)
    assert.Nil(t, err)
    command.service = "HWCloudCliTest123"
    err = checkRegion(command, "br-iaas-odin1", config.IndexInitValue)
    assert.NotNil(t, err)
}

func TestOperatorMeta(t *testing.T) {
    write.Reset()
    paramMap := map[string][]string{
        "meta": []string{"hcloud", "meta"},
        "help": []string{"hcloud", "meta", "--help", "--clear"},
        "a":    []string{"hcloud", "meta", "--a", "--clear"},
    }
    for _, value := range paramMap {
        write.Reset()
        operatorMeta(value, write)
        assert.Contains(t, write.String(), "Description:\n  清除本地缓存")
        assert.Contains(t, write.String(), "Usage:\n  hcloud meta --clear")
        assert.Contains(t, write.String(), "Params:\n  --clear")
        if !util.IsWindows() {
            assert.Contains(t, write.String(), "Operation:\n  meta")
        }
    }

    write.Reset()
    pathParams := []string{"hcloud", "meta", "--clear"}
    operatorMeta(pathParams, write)
    assert.Equal(t, util.NullString, write.String())
}

func TestDoAutoCompleteCmd(t *testing.T) {
    write.Reset()
    paramMap := map[string][]string{
        "meta": []string{"hcloud", "auto-complete"},
        "help": []string{"hcloud", "auto-complete", "--help"},
        "a":    []string{"hcloud", "auto-complete", "--clear"},
    }
    for _, value := range paramMap {
        write.Reset()
        doAutoCompleteCmd(value, write)
        assert.Contains(t, write.String(), "Description:\n  命令行自动补全开关,包含自动补全的开启和关闭")
        assert.Contains(t, write.String(), "Usage:\n  hcloud auto-complete <operation>")
        if !util.IsWindows() {
            assert.Contains(t, write.String(), "Available Operations:\n  on\n  off\n")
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
    assert.Contains(t, write.String(), "Description:\n  开启自动补全功能")
    assert.Contains(t, write.String(), "Usage:\n  hcloud auto-complete on")

    write.Reset()
    pathParams = []string{"hcloud", "auto-complete", "off", "--help"}
    doAutoCompleteCmd(pathParams, write)
    assert.Contains(t, write.String(), "Description:\n  关闭自动补全功能")
    assert.Contains(t, write.String(), "Usage:\n  hcloud auto-complete off")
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

func TestApiContainParamIgnoreCase(t *testing.T) {
    InnerRequestFlag = true
    _ = meta.SetDefaultPath()
    operations, _, err := getServiceOperations("HWCloudCliTest")

    assert.Nil(t, err)
    assert.NotNil(t, operations)
    if err != nil || operations == nil {
        return
    }
    var api string
    for operation := range operations.ApiList {
        api = operation
        break
    }
    standApi, definition := apiContainParamIgnoreCase(api, operations)
    assert.Equal(t, api, strings.ToLower(standApi))
    assert.NotNil(t, definition)
    assert.NotNil(t, definition.RegionVersionMap)
    versionList, ok := definition.RegionVersionMap["br-iaas-odin1"]
    assert.True(t, ok)
    api += util.RefSeparator + versionList[len(versionList)-1]
    standApi, definition = apiContainParamIgnoreCase(api, operations)
    assert.Equal(t, api, strings.ToLower(standApi))
    assert.NotNil(t, definition)
    assert.NotNil(t, definition.RegionVersionMap)
}

func TestGetFileDirAndName(t *testing.T) {
    paramValue := "test.json"
    filePathTemp, _ := os.Getwd()
    dir, fileName, err := getFileDirAndName(paramValue)
    assert.Nil(t, err)
    assert.Equal(t, dir, filePathTemp)
    assert.Equal(t, fileName, paramValue)

    paramValue2 := "D:/TEST/test.json"
    dir, fileName, err = getFileDirAndName(paramValue2)
    assert.Nil(t, err)
    splits := strings.Split(dir, string(os.PathSeparator))
    assert.Equal(t, splits[0], "D:")
    assert.Equal(t, splits[1], "TEST")
    assert.Equal(t, fileName, "test.json")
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

func TestProcessServiceCommand(t *testing.T) {
    InnerRequestFlag = true
    _ = meta.SetDefaultPath()
    serviceCmd := []string{util.HCloud, "HWCloudCliTest", "CreateDbUser", paramHelp}
    write.Reset()
    processServiceCommand(serviceCmd, write)
    assert.True(t, true)

    serviceCmd = []string{
        util.HCloud,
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
        util.HCloud,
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
    processServiceCommand([]string{util.HCloud, "HWCloudCliTest"}, write)
    assert.True(t, true)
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

func TestAddApiVersionInfo(t *testing.T) {
    command := &Command{
        service:   "HWCloudCliTest",
        operation: "apiTest",
        operationDefinition: meta.OperationDefinition{
            Name:             "apiTest",
            Versions:         []string{"v1", "v0"},
            RegionVersionMap: map[string][]string{"cn-xx-2": {"v1", "v0"}},
        },
        isMultiple: false,
    }
    addApiVersionInfo(command, "cn-xx-2")
    assert.Equal(t, "apiTest/v1", command.operation)
    command.operation = "apiTest"
    addApiVersionInfo(command, "")
    assert.Equal(t, "apiTest/v1", command.operation)
    command.operationDefinition.RegionVersionMap = map[string][]string{"cn-xx-2": {""}}
    command.operation = "apiTest"
    addApiVersionInfo(command, "cn-xx-2")
    assert.Equal(t, "apiTest/", command.operation)
}
