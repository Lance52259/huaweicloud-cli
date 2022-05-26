// Copyright (c) Huawei Technologies Co., Ltd. 2020-2022. All rights reserved.
package cli

import (
    "bytes"
    "fmt"
    "github.com/sirupsen/logrus"
    "github.com/stretchr/testify/assert"
    "hwcloudcli/config"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "io/ioutil"
    "math"
    "os"
    "path/filepath"
    "strings"
    "testing"
)

func TestMain(m *testing.M) {
    apiExplorerDomainValue := os.Getenv("Api_Url")
    apiExplorerBackupValue := os.Getenv("Api_Url_BackUp")
    depositoryUrlValue := os.Getenv("Depository")
    originRepoUrl = os.Getenv("originRepoUrl")
    config.DepositoryUrl = depositoryUrlValue
    config.ApiExplorerBackup = apiExplorerBackupValue
    config.ApiExplorerDomain = apiExplorerDomainValue
    config.ServicesUrl = config.ApiExplorerDomain + "/v4/products?online_cli=true"
    config.ServicesUrlBackup = config.ApiExplorerBackup + "/v4/products?online_cli=true"
    config.ApiListUrl = config.ApiExplorerDomain + "/v3/apis"
    config.ApiListUrlBackup = config.ApiExplorerBackup + "/v3/apis"
    config.ApiUrl = config.ApiExplorerDomain + "/v4/apis/detail"
    config.ApiUrlBackup = config.ApiExplorerBackup + "/v4/apis/detail"
    config.EndPointsUrl = config.ApiExplorerDomain + "/v1/groups"
    config.EndPointsUrlBackup = config.ApiExplorerBackup + "/v1/groups"
    config.VersionListUrl = config.ApiExplorerDomain + "/v2/versions"
    config.VersionListUrlBackup = config.ApiExplorerBackup + "/v2/versions"
    _ = meta.SetDefaultPath()
    saveTimeRecord(networkPromptType)
    exitCode := m.Run()
    os.Exit(exitCode)
}

func TestConstructCommand(t *testing.T) {
    command, _, err := getAndConstructCommandForTest(commonServiceCmd)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.Equal(t, "HWCloudCliTest", command.service)
    assert.Equal(t, "ImportApiIntoApiGroup/v1", command.operation)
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
                            "subnet_id": "157ee789-03ea-xxxx-xxxx-76c92660dd83"
                        },
                        {
                            "ip_address": "192.168.0.111",
                            "ipv6_bandwidth": "f4cef064-c176-xxxx-xxxx-f51c79507777",
                            "ipv6_enable": false,
                            "subnet_id": "157ee789-03ea-xxxx-xxxx-76c92660dd83"
                        }
                    ],
                    "responses": {
                        "qqqResponses1": {
                            "ip_address": "192.168.0.128",
                            "ipv6_bandwidth": "f4cef064-c176-xxxx-xxxx-f51c79506666",
                            "ipv6_enable": true,
                            "subnet_id": "157ee789-03ea-xxxx-xxxx-76c92660dd83"
                        },
                        "qqqResponses2": {
                            "ip_address": "192.168.0.128",
                            "ipv6_bandwidth": "f4cef064-c176-xxxx-xxxx-f51c79506666",
                            "ipv6_enable": false,
                            "subnet_id": "157ee789-xxxx-xxxx-a698-76c92660dd83"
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

    paramsForTestBuildBody = []string{
        "--paths.aaaPaths1.bbbPaths2.parameters.1.ip_address=192.168.0.128",
        "--paths.aaaPaths1.bbbPaths2.parameters.1.ipv6_bandwidth=f4cef064-c176-xxxx-xxxx-f51c79506666",
        "--paths.aaaPaths1.bbbPaths2.parameters.1.ipv6_enable=true",
        "--paths.aaaPaths1.bbbPaths2.parameters.1.subnet_id=157ee789-03ea-xxxx-xxxx-76c92660dd83",
        "--paths.aaaPaths1.bbbPaths2.parameters.2.ip_address=192.168.0.111",
        "--paths.aaaPaths1.bbbPaths2.parameters.2.ipv6_bandwidth=f4cef064-c176-xxxx-xxxx-f51c79507777",
        "--paths.aaaPaths1.bbbPaths2.parameters.2.ipv6_enable=false",
        "--paths.aaaPaths1.bbbPaths2.parameters.2.subnet_id=157ee789-03ea-xxxx-xxxx-76c92660dd83",
        "--paths.aaaPaths1.bbbPaths2.responses.qqqResponses1.ip_address=192.168.0.128",
        "--paths.aaaPaths1.bbbPaths2.responses.qqqResponses1.ipv6_bandwidth=f4cef064-c176-xxxx-xxxx-f51c79506666",
        "--paths.aaaPaths1.bbbPaths2.responses.qqqResponses1.ipv6_enable=true",
        "--paths.aaaPaths1.bbbPaths2.responses.qqqResponses1.subnet_id=157ee789-03ea-xxxx-xxxx-76c92660dd83",
        "--paths.aaaPaths1.bbbPaths2.responses.qqqResponses2.ip_address=192.168.0.128",
        "--paths.aaaPaths1.bbbPaths2.responses.qqqResponses2.ipv6_bandwidth=f4cef064-c176-xxxx-xxxx-f51c79506666",
        "--paths.aaaPaths1.bbbPaths2.responses.qqqResponses2.ipv6_enable=false",
        "--paths.aaaPaths1.bbbPaths2.responses.qqqResponses2.subnet_id=157ee789-xxxx-xxxx-a698-76c92660dd83",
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
)

func TestBuildBody(t *testing.T) {
    command := &Command{service: "HWCloudCliTest", operation: "ImportApiIntoApiGroup", isMultiple: false}
    userParams, err := parseInputParamToUserParams(command, append(paramsForTestBuildBody, "--cli-region=br-iaas-odin1"))
    assert.Nil(t, err)
    region, regionIndex, err := getRegionForYaml(command, userParams)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    err = constructCommand(command, region, regionIndex)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    bodyMap := make(map[string]interface{})
    err = util.ConvertStrToMap(buildBodyTemplateStr, &bodyMap)
    assert.Nil(t, err)

    templateMap := make(map[string]interface{})
    templateMap[paramPositionBody] = bodyMap
    delete(userParams, config.RegionWithCli)
    objMap, _ := buildBody(userParams, templateMap, command.definition.Params)
    objBodyStr, _ := util.ConvertMapToJsonStr(objMap)

    buildBodyTargetBody = strings.Replace(buildBodyTargetBody, util.NewlineSeparator, util.NullString, -1)
    buildBodyTargetBody = strings.Replace(buildBodyTargetBody, util.OneSpaceStr, util.NullString, -1)
    assert.Equal(t, buildBodyTargetBody, objBodyStr)
}

var doConfigureCmdExpect = `
KooCLI(Koo Command Line Interface) Version ` + util.CliVersion + ` Copyright(C) 2020-2022 www.huaweicloud.com

Description:
  查询指定配置项

Usage:
  hcloud configure show [--cli-profile=profileName --cli-output=table --cli-query=[name,mode,accessKeyId,secretAccessKey]]

Params:
  --cli-profile
    optional    string    指定配置项,缺省时使用默认配置项
  --cli-custom
    optional    bool      是否操作custom参数
  --cli-output
    optional    string    响应数据的输出格式[json|table|tsv]
  --cli-query
    optional    string    筛选响应数据的JMESPath路径
  --cli-output-num
    optional    string    table输出时,是否打印行号
`

func TestDoConfigureCmd(t *testing.T) {
    configPath := filepath.Join(meta.RootPath, "config.json")
    util.RemovePath(configPath)

    cmd := []string{util.CliShortName, "configure", "set", "--cli-profile=test", "--cli-access-key=testAK", "--cli-secret-key=testSK"}
    write.Reset()
    command, userParams, err := buildInputParamMapAndCommand(cmd)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    context := initializeCLIContext(command, write, userParams)
    doConfigureCmd(context)
    profile, err := getCurrentProfile(nil)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.NotNil(t, profile)
    conf, err := config.GetConfiguration()
    assert.Nil(t, err)
    if err != nil {
        return
    }

    expectProfile := config.Profile{
        ProfileName:      "test",
        AuthMode:         "AKSK",
        AccessKeyId:      "testAK",
        SecretAccessKey:  "testSK",
        SkipSecureVerify: config.TrueStr,
        ConnectTimeout:   5,
        ReadTimeout:      10}
    expectProfile.SetConfiguration(&conf)
    err = expectProfile.SetEncryptAkAndSk(config.AccessKeyWithCli, config.SecretKeyWithCli, []byte(expectProfile.AccessKeyId), []byte(expectProfile.SecretAccessKey))
    assert.Nil(t, err)
    if err != nil {
        return
    }
    expectProfile.SetConfiguration(nil)
    profile.SetConfiguration(nil)
    assert.Equal(t, expectProfile, profile)

    profile, err = getCurrentProfile(meta.UserParams{config.ProfileFieldWithCli: &meta.UserParamValue{Value: "test", IsCustom: false, IsEncrypt: false, HasParsed: true}})
    assert.Nil(t, err)
    if err == nil {
        profile.SetConfiguration(nil)
        assert.Equal(t, expectProfile, profile)
    }
    util.RemovePath(configPath)
}

func TestDoConfigureCmdDelete(t *testing.T) {
    write.Reset()
    configPath := filepath.Join(meta.RootPath, "config.json")
    cmd := []string{util.CliShortName, "configure", "set", "--cli-profile=test", "--cli-x-auth-token=1"}
    command, userParams, err := buildInputParamMapAndCommand(cmd)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    context := initializeCLIContext(command, write, userParams)
    doConfigureCmd(context)
    conf, err := config.GetConfiguration()
    assert.Nil(t, err)
    profile, err := getCurrentProfile(meta.UserParams{config.ProfileFieldWithCli: &meta.UserParamValue{Value: "test", IsCustom: false, IsEncrypt: false, HasParsed: true}})
    assert.Nil(t, err)
    expectProfile := config.Profile{ProfileName: "test", AuthMode: "token", XAuthToken: "1", ConnectTimeout: 5, ReadTimeout: 10, SkipSecureVerify: config.TrueStr}
    expectProfile.SetConfiguration(&conf)
    err = expectProfile.SetEncryptToken(config.XAuthTokenWithCli, []byte(expectProfile.XAuthToken))
    assert.Nil(t, err)
    expectProfile.SetConfiguration(nil)
    profile.SetConfiguration(nil)
    assert.Equal(t, expectProfile, profile)

    cmd = []string{util.CliShortName, "configure", "delete", "--cli-profile=test"}
    write.Reset()
    command, userParams, err = buildInputParamMapAndCommand(cmd)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    context = initializeCLIContext(command, write, userParams)
    doConfigureCmd(context)
    profile, err = getCurrentProfile(meta.UserParams{config.ProfileFieldWithCli: &meta.UserParamValue{Value: "test", IsCustom: false, IsEncrypt: false, HasParsed: true}})
    assert.NotNil(t, err)
    profile.SetConfiguration(nil)
    assert.Equal(t, config.Profile{}, profile)
    util.RemovePath(configPath)
}

func TestDoConfigureCmdHelp(t *testing.T) {
    cmd := []string{util.CliShortName, "configure"}
    write.Reset()
    command, userParams, err := buildInputParamMapAndCommand(cmd)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    context := initializeCLIContext(command, write, userParams)
    doConfigureCmd(context)
    expect := "配置管理,进行配置项添加、删除和修改等操作\n\nUsage:\n  hcloud configure <operation> --param1=value1 ..."
    assert.Contains(t, context.Write.(*bytes.Buffer).String(), expect)

    write.Reset()
    context.command.isHelp = true
    context.Write = write
    doConfigureCmd(context)
    assert.Contains(t, context.Write.(*bytes.Buffer).String(), expect)

    context.command.operation = "selp"
    context.command.isHelp = false
    write.Reset()
    context.Write = write
    doConfigureCmd(context)
    assert.Contains(t, context.Write.(*bytes.Buffer).String(), expect)

    context.command.operation = "show"
    context.command.isHelp = true
    write.Reset()
    context.Write = write
    doConfigureCmd(context)
    assert.Equal(t, doConfigureCmdExpect, context.Write.(*bytes.Buffer).String())
}

func TestDoLogCmd(t *testing.T) {
    logConfigPath := filepath.Join(meta.RootPath, util.CliLogConfigName)
    util.RemovePath(logConfigPath)
    cmd := []string{util.CliShortName, "log", "set", "--level=info", "--max-file-size=5", "--max-file-num=3", "--retention-period=30"}
    write.Reset()
    command, userParams, err := buildInputParamMapAndCommand(cmd)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    context := initializeCLIContext(command, write, userParams)
    doLogCmd(context)
    cliLogger, err := config.GetLogConfig()
    assert.Nil(t, err)
    assert.Equal(t, logrus.InfoLevel, cliLogger.LogLevel)
    assert.Equal(t, int64(5), cliLogger.MaxFileSize)
    assert.Equal(t, 3, cliLogger.MaxFileNum)
    assert.Equal(t, 30, cliLogger.LogRetentionPeriod)

    cmd = []string{util.CliShortName, "log", "show"}
    write.Reset()
    command, userParams, err = buildInputParamMapAndCommand(cmd)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    context = initializeCLIContext(command, write, userParams)
    doLogCmd(context)
    expect := `{
  "maxFileSize": 5,
  "maxFileNum": 3,
  "logLevel": "info",
  "logRetentionPeriod": 30
}
`
    assert.Equal(t, expect, context.Write.(*bytes.Buffer).String())
    util.RemovePath(logConfigPath)
}

func TestNotNeedPrintBody(t *testing.T) {
    result := notNeedPrintBody("obs", "GetObject")
    assert.True(t, result)
    result = notNeedPrintBody("obs", "AddResource")
    assert.False(t, result)
    result = notNeedPrintBody("HWCloudCliTest", "AddResource")
    assert.False(t, result)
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
    cmd := Command{operation: "KeystoneCreateUserTokenByPassword"}
    initIamOperation(&cmd)
    assert.NotNil(t, cmd.HandleAfterRequest)

    cmd = Command{operation: "KeystoneValidateToken"}
    initIamOperation(&cmd)
    assert.Nil(t, cmd.HandleAfterRequest)
}

func TestGetRegionForYaml(t *testing.T) {
    serviceCmd := []string{
        util.CliShortName,
        "HWCloudCliTest",
        "CreateDCSInstance",
        "--project_id=123",
        "--cli-region=br-iaas-odin1",
    }
    command, userParams, err := buildInputParamMapAndCommand(serviceCmd)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    region, _, err := getRegionForYaml(command, userParams)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.Equal(t, "br-iaas-odin1", region.Value)

    serviceCmd = []string{
        util.CliShortName,
        "HWCloudCliTest",
        "CreateDCSInstance",
        "--project_id=123",
        "--profile=123123123",
    }
    command, userParams, err = buildInputParamMapAndCommand(serviceCmd)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    region, _, err = getRegionForYaml(command, userParams)
    assert.NotNil(t, err)
    assert.Equal(t, util.NullString, region.Value)
}

func TestIsRegionValid(t *testing.T) {
    command := &Command{service: "HWCloudCliTest", operation: "CreateDCSInstance"}
    err := isRegionValid(command, "br-iaas-odin1", config.IndexInitValue)
    assert.Nil(t, err)
    err = isRegionValid(command, "test", config.IndexInitValue)
    assert.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_INPUT_VALID_REGION_FAILED,
        config.RegionWithCli, util.NewlineSeparator+"br-iaas-odin1")))
    command.service = "HWCloudCliTest123"
    err = isRegionValid(command, "br-iaas-odin1", config.IndexInitValue)
    assert.NotNil(t, err)
}

func TestCheckRegionValid(t *testing.T) {
    command := &Command{}
    endpoints := &meta.EndpointList{GroupList: []meta.EndpointDefinition{
        {Region: defaultRegionValue, Endpoint: "test.aa.com", GroupId: "xx"}, {Region: "bb", Endpoint: "test.bb.com", GroupId: "xxx"}}}
    valid := assignHostIfRegionValid(command, endpoints, defaultRegionValue)
    assert.True(t, valid)
    valid = assignHostIfRegionValid(command, endpoints, "ww")
    assert.False(t, valid)
    command.service = iamServer
    valid = assignHostIfRegionValid(command, endpoints, "bb")
    assert.True(t, valid)
    assert.Equal(t, "test.aa.com", command.host)
    valid = assignHostIfRegionValid(command, endpoints, "ww")
    assert.False(t, valid)
}

func TestOperatorMeta(t *testing.T) {
    write.Reset()
    paramMap := map[string][]string{
        "meta": {util.CliShortName, "meta"},
        "help": {util.CliShortName, "meta", paramHelp, clear},
        "a":    {util.CliShortName, "meta", "--a=", clear},
    }
    for _, value := range paramMap {
        write.Reset()
        command, userParams, err := buildInputParamMapAndCommand(value)
        assert.Nil(t, err)
        if err != nil {
            return
        }
        context := initializeCLIContext(command, write, userParams)
        operatorMeta(context)
        assert.Contains(t, context.Write.(*bytes.Buffer).String(), "Description:\n  清除本地缓存")
        assert.Contains(t, context.Write.(*bytes.Buffer).String(), "Usage:\n  hcloud meta --clear")
        assert.Contains(t, context.Write.(*bytes.Buffer).String(), "Params:\n  --clear")
        if !util.IsWindows() {
            assert.Contains(t, context.Write.(*bytes.Buffer).String(), "Operation:\n  meta")
        }
    }

    write.Reset()
    pathParams := []string{util.CliShortName, "meta", clear}
    command, userParams, err := buildInputParamMapAndCommand(pathParams)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    context := initializeCLIContext(command, write, userParams)
    operatorMeta(context)
    assert.Equal(t, util.NullString, context.Write.(*bytes.Buffer).String())
}

func TestDoAutoCompleteCmd(t *testing.T) {
    write.Reset()
    paramMap := map[string][]string{
        "meta": {util.CliShortName, autoCompleteOperate},
        "help": {util.CliShortName, autoCompleteOperate, paramHelp},
        "a":    {util.CliShortName, autoCompleteOperate, clear},
    }
    for _, value := range paramMap {
        command, userParams, err := buildInputParamMapAndCommand(value)
        assert.Nil(t, err)
        if err != nil {
            return
        }
        context := initializeCLIContext(command, write, userParams)
        doAutoCompleteCmd(context)
        assert.Contains(t, context.Write.(*bytes.Buffer).String(), "Description:\n  开启和关闭自动补全")
        assert.Contains(t, context.Write.(*bytes.Buffer).String(), "Usage:\n  hcloud auto-complete <operation>")
        if !util.IsWindows() {
            assert.Contains(t, context.Write.(*bytes.Buffer).String(), "Available Operations:\n  on\n  off\n")
        }
    }

    write.Reset()
    pathParams := []string{util.CliShortName, autoCompleteOperate, "on"}
    command, userParams, err := buildInputParamMapAndCommand(pathParams)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    context := initializeCLIContext(command, write, userParams)
    doAutoCompleteCmd(context)
    assert.Equal(t, util.NullString, write.String())

    context.Write.(*bytes.Buffer).Reset()
    context.command.operation = config.Off
    doAutoCompleteCmd(context)
    assert.Equal(t, util.NullString, context.Write.(*bytes.Buffer).String())

    context.Write.(*bytes.Buffer).Reset()
    context.command.operation = config.On
    context.command.isHelp = true
    doAutoCompleteCmd(context)
    assert.Contains(t, context.Write.(*bytes.Buffer).String(), "Description:\n  开启自动补全功能")
    assert.Contains(t, context.Write.(*bytes.Buffer).String(), "Usage:\n  hcloud auto-complete on")

    context.Write.(*bytes.Buffer).Reset()
    context.command.operation = config.Off
    doAutoCompleteCmd(context)
    assert.Contains(t, context.Write.(*bytes.Buffer).String(), "Description:\n  关闭自动补全功能")
    assert.Contains(t, context.Write.(*bytes.Buffer).String(), "Usage:\n  hcloud auto-complete off")
}

func TestObsReadFile(t *testing.T) {
    fileName := "Test.json"
    bodyByte := []byte("HUA WEI CLOUD CLI")
    filePath, err := os.Getwd()
    assert.Nil(t, err)
    if err != nil {
        return
    }
    err = ioutil.WriteFile(filepath.Join(filePath, fileName), bodyByte, 0600)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    cliContext := initializeNewCLIContext()
    cliContext.pathParams = meta.UserParams{objectName: &meta.UserParamValue{Value: "Test.json", IsCustom: false, IsEncrypt: false, HasParsed: true}}
    cliRequest := &meta.CLIRequest{Headers: meta.UserParams{}, Cookie: meta.UserParams{}}
    _ = obsReadFile(cliContext, cliRequest)
    util.RemovePath(filepath.Join(filePath, fileName))
    assert.Equal(t, bodyByte, cliRequest.Body)
    assert.Equal(t, tagApplicationJson, cliRequest.ContentType)
}

func TestGetFileDirAndName(t *testing.T) {
    paramValue := "test.json"
    filePathTemp, err := os.Getwd()
    assert.Nil(t, err)
    if err != nil {
        return
    }
    dir, fileName, err := getFileDirAndName(paramValue)
    assert.Nil(t, err)
    assert.Equal(t, filePathTemp, dir)
    assert.Equal(t, paramValue, fileName)

    paramValue2 := "D:/TEST/test.json"
    dir, fileName, err = getFileDirAndName(paramValue2)
    assert.Nil(t, err)
    splits := strings.Split(dir, string(os.PathSeparator))
    assert.Equal(t, "D:", splits[0])
    assert.Equal(t, "TEST", splits[1])
    assert.Equal(t, "test.json", fileName)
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
        Minimum:   math.MinInt64,
        Maximum:   math.MaxInt64,
    }
    err := transArrayQueryParam("a.b.2", "Java", &innerParam)
    assert.Nil(t, err)
    err = transArrayQueryParam("a.b.4", "Java", &innerParam)
    assert.NotNil(t, err)

    innerParam.ParamName = "a.b.[N]"
    innerParam.ParamType = string(arrayNumberType)
    err = transArrayQueryParam("a.b.2", "10.9", &innerParam)
    assert.Nil(t, err)
    err = transArrayQueryParam("a.b.4", "10.9", &innerParam)
    assert.NotNil(t, err)

    innerParam.ParamName = "a.[N]"
    innerParam.ParamType = string(arrayIntegerType)
    err = transArrayQueryParam("a.2", "100", &innerParam)
    assert.Nil(t, err)
    err = transArrayQueryParam("a.4", "100", &innerParam)
    assert.NotNil(t, err)
}

func TestProcessServiceCommand(t *testing.T) {
    serviceCmd := []string{util.CliShortName, "HWCloudCliTest", "CreateDbUser", paramHelp}
    write.Reset()
    command, userParams, err := buildInputParamMapAndCommand(serviceCmd)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    context := initializeCLIContext(command, write, userParams)
    processServiceCommand(context)
    assert.True(t, true)

    serviceCmd = []string{
        util.CliShortName,
        "HWCloudCliTest",
        "ApiexplorerAuthFalse",
        "--Authorization=Basic xxxxxxxxxxxxxxxxxnMjM0",
        "--clientType=0",
        "--account=huuu@cooo",
        "--connect-timeout=5",
        "--read-timeout=13",
        "--cli-read-timeout=13",
    }
    command, userParams, err = buildInputParamMapAndCommand(serviceCmd)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    context = initializeCLIContext(command, write, userParams)
    processServiceCommand(context)
    assert.True(t, true)

    context.Write.(*bytes.Buffer).Reset()
    delete(context.inputParams, config.ReadTimeoutWithCli)
    context.inputParams[config.ConnectTimeoutWithCli] = &meta.UserParamValue{Value: "0", IsCustom: false, IsEncrypt: false, HasParsed: true}
    processServiceCommand(context)
    assert.True(t, true)

    context.command.operation = util.NullString
    context.inputParams = meta.UserParams{}
    context.Write.(*bytes.Buffer).Reset()
    processServiceCommand(context)
    assert.True(t, true)
}

func TestRestoringEmptyValue(t *testing.T) {
    param := map[string]interface{}{
        "body": map[string]interface{}{
            "port": map[string]interface{}{
                "network_id": "a7d98f3c-b42f-460b-96a1-07601e145961",
                "binding:profile": map[string]interface{}{
                    "key": "$",
                },
            },
        },
    }
    expect := map[string]interface{}{
        "body": map[string]interface{}{
            "port": map[string]interface{}{
                "network_id": "a7d98f3c-b42f-460b-96a1-07601e145961",
                "binding:profile": map[string]interface{}{
                    "key": "",
                },
            },
        },
    }
    result := restoringEmptyValue(param)
    assert.Equal(t, expect, result)
    assert.Equal(t, expect, restoringEmptyValue(expect))
}

func TestGetRegionErrorMessage(t *testing.T) {
    endpoints := &meta.EndpointList{GroupList: []meta.EndpointDefinition{
        {Region: "aaa", GroupId: "xx", Endpoint: "test.aaa.com"}, {Region: "bbb", GroupId: "xxx", Endpoint: "test.bbb.com"}}}
    err := getRegionErrorMessage(endpoints, config.RegionInCommandMark)
    assert.NotNil(t, err)
    regionStr := "\naaa\nbbb"
    assert.Equal(t, util.UseError.FormatError(util.GetMessageWithTwoParam(util.MSG_INPUT_VALID_REGION_FAILED, config.Region, regionStr)), err)

    err = getRegionErrorMessage(endpoints, config.CliRegionInCommandMark)
    assert.NotNil(t, err)
    assert.Equal(t, util.UseError.FormatError(util.GetMessageWithTwoParam(util.MSG_INPUT_VALID_REGION_FAILED, config.RegionWithCli, regionStr)), err)
}

func TestTransformMap(t *testing.T) {
    inputMap := map[interface{}]interface{}{}
    outputMap := transformMap(inputMap)
    assert.Len(t, outputMap, 0)

    inputMap[1] = map[bool]interface{}{
        true: "ff", false: 3.3,
    }
    inputMap[true] = map[float64]interface{}{
        2.1: "ff",
    }
    outputMap = transformMap(inputMap)
    except := map[string]interface{}{
        "1":    map[bool]interface{}{true: "ff", false: 3.3,},
        "true": map[float64]interface{}{2.1: "ff",},
    }
    assert.Equal(t, except, outputMap)
}

func TestSetProfileFromConfig(t *testing.T) {
    prepareAkSkProfileForTest()
    context := initializeNewCLIContext()
    context.options[config.ProfileFieldWithCli] = &meta.UserParamValue{Value: "testTime01", HasParsed: true}
    tempProfile := &config.Profile{Region: defaultRegionValue, ProjectId: "xxx"}
    regionValue := &meta.UserParamValue{Value: defaultRegionValue, HasParsed: true}
    err := setProfileFromConfig(context, tempProfile, regionValue)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.Equal(t, "xxx", context.profile.ProjectId)
    assert.Equal(t, "testTime01", context.command.customProfile.ProfileName)

    deletePrepareAkSkProfileForTest()
}

func TestDoTemplate(t *testing.T) {
    context := initializeNewCLIContext()
    context.command.service = templateOperate
    context.command.operation = config.ListOperation
    context.inputParams["aa"] = &meta.UserParamValue{Value: "xx", HasParsed: true}
    doTemplate(context)
}

func TestNeedSkipParam(t *testing.T) {
    command := &Command{}
    flag := needSkipParam(command)
    assert.True(t, flag)
    command.service = "update"
    flag = needSkipParam(command)
    assert.True(t, flag)
    command.service = "configure"
    flag = needSkipParam(command)
    assert.False(t, flag)
    command.service = "ConfiGure"
    flag = needSkipParam(command)
    assert.False(t, flag)
}

func TestBuildSkipSecureVerify(t *testing.T) {
    command := &Command{isAutoComplete: true}
    inputCmd := meta.UserParams{
        config.ProfileField:     &meta.UserParamValue{Value: "profileName", HasParsed: true},
        config.SkipSecureVerify: &meta.UserParamValue{Value: "aa", HasParsed: true},
        config.SecretKey:        &meta.UserParamValue{Value: "secretKey", HasParsed: true},
    }
    err := buildSkipSecureVerify(inputCmd, command)
    assert.Nil(t, err)
    assert.Len(t, inputCmd, 3)
    assert.Nil(t, ClientSkipSecureVerify.skipSecureVerifyParam)
    assert.NotNil(t, ClientSkipSecureVerify.profileParam)
    assert.Nil(t, ClientSkipSecureVerify.cliProfileParam)
    command.isAutoComplete = false
    ClientSkipSecureVerify.profileParam = nil
    err = buildSkipSecureVerify(inputCmd, command)
    assert.NotNil(t, err)
    assert.Len(t, inputCmd, 2)
    assert.NotNil(t, ClientSkipSecureVerify.profileParam)
    assert.Nil(t, ClientSkipSecureVerify.cliProfileParam)
    ClientSkipSecureVerify = &SkipSecureVerify{}
}

func TestSetObjectParamValue(t *testing.T) {
    var aa interface{}
    value := &meta.UserParamValue{
        Value:     "[\"aa\"]",
        IsEncrypt: false,
    }
    upItem := map[string]interface{}{
        "start": aa,
    }
    setObjectParamValue("start", value, upItem)
    assert.EqualValues(t, []interface{}{"aa"}, upItem["start"])

    value = &meta.UserParamValue{
        Value:     "{\"aa\":\"ff\"}",
        IsEncrypt: false,
    }
    setObjectParamValue("start", value, upItem)
    actual := map[string]interface{}{
        "aa": "ff",
    }
    assert.EqualValues(t, actual, upItem["start"])

    value = &meta.UserParamValue{
        Value:     "123",
        IsEncrypt: false,
    }
    setObjectParamValue("start", value, upItem)
    assert.EqualValues(t, 123, upItem["start"])

    value = &meta.UserParamValue{
        Value:     "aa",
        IsEncrypt: false,
    }
    setObjectParamValue("start", value, upItem)
    assert.EqualValues(t, "aa", upItem["start"])

    mode := util.DryRunMode
    util.DryRunMode = true
    value = &meta.UserParamValue{
        Value:     "12345678",
        IsEncrypt: true,
    }
    setObjectParamValue("start", value, upItem)
    assert.EqualValues(t, util.AnonymousString, upItem["start"])
    util.DryRunMode = mode
}

func TestIsInternational(t *testing.T) {
    flag := isInternational()
    assert.False(t, flag)

    meta.Environment = meta.InternationalEnvironment
    flag = isInternational()
    assert.True(t, flag)

    meta.Environment = meta.G42GammaEnvironment
    flag = isInternational()
    assert.True(t, flag)

    meta.Environment = meta.BetaEnvironment
}
