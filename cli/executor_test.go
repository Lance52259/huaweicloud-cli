// Copyright (c) Huawei Technologies Co., Ltd. 2020-2022. All rights reserved.
package cli

import (
    "bytes"
    "errors"
    "fmt"
    "github.com/sirupsen/logrus"
    "github.com/stretchr/testify/assert"
    "hwcloudcli/config"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "io"
    "io/ioutil"
    "math"
    "net/http"
    "os"
    "path/filepath"
    "strings"
    "sync"
    "testing"
    "time"
)

func TestMain(m *testing.M) {
    originRepoUrl = os.Getenv("originRepoUrl")
    defaultIamHost = os.Getenv("defaultIamHost")
    config.DepositoryUrl = os.Getenv("Depository")
    config.ApiExplorerDomain = os.Getenv("Api_Url")
    config.ApiExplorerBackup = os.Getenv("Api_Url_BackUp")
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
    _ = config.SetDefaultPathLanguageMataMode()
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
    command := &Command{service: "HWCloudCliTest", operation: "ImportApiIntoApiGroup/v1", isMultiple: true}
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

    buildBodyTargetBody = strings.ReplaceAll(buildBodyTargetBody, util.NewlineSeparator, util.NullString)
    buildBodyTargetBody = strings.ReplaceAll(buildBodyTargetBody, util.OneSpaceStr, util.NullString)
    assert.Equal(t, buildBodyTargetBody, objBodyStr)
}

var doConfigureCmdExpect = `
KooCLI(Koo Command Line Interface) Version ` + util.CliVersion + ` Copyright(C) 2020-2022 www.huaweicloud.com

Description:
  查询指定配置项

Usage:
  ` + util.CliShortName + ` configure show [--cli-profile=profileName --cli-output=table --cli-query=[name,mode,accessKeyId,secretAccessKey]]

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
    util.RemovePath(meta.ConfigPath)
    write.Reset()
    context := &Context{Write: write}
    doConfigureCmd(context)
    cmd := []string{util.CliShortName, "configure", "set", "--cli-profile=test", "--cli-access-key=testAK", "--cli-secret-key=testSK", "--aa=bb"}
    command, userParams, err := buildInputParamMapAndCommand(cmd)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    context = initializeCLIContext(command, write, userParams)
    doConfigureCmd(context)
    _, err = getCurrentProfile(nil)
    util.EqualError(t, err, "[USE_ERROR]配置文件不存在,请您执行`"+util.CliShortName+" configure init`初始化配置")
    delete(context.inputParams, "aa")
    context.command.operation = config.SetOperation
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
        SkipSecureVerify: util.TrueStr,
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
    util.RemovePath(meta.ConfigPath)
}

func TestDoConfigureCmdDelete(t *testing.T) {
    write.Reset()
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
    expectProfile := config.Profile{ProfileName: "test", AuthMode: "token", XAuthToken: "1", ConnectTimeout: 5, ReadTimeout: 10, SkipSecureVerify: util.TrueStr}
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
    util.RemovePath(meta.ConfigPath)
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
    expect := "配置管理,进行配置项添加、删除和修改等操作\n\nUsage:\n  " + util.CliShortName + " configure <operation> --param1=value1 ..."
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
    write.Reset()
    context := &Context{Write: write}
    context.command = nil
    doLogCmd(context)
    context.command = &Command{}
    context.command.operation = util.NullString
    doLogCmd(context)
    assert.Contains(t, write.String(), "Description:\n  配置或查看日志相关参数")
    context.command.isHelp = true
    doLogCmd(context)
    context.inputParams = meta.UserParams{"test": &meta.UserParamValue{Value: "test", HasParsed: true}}
    doLogCmd(context)
    cmd := []string{util.CliShortName, "log", "set", "--level=info", "--max-file-size=5", "--max-file-num=3", "--retention-period=30"}
    write.Reset()
    command, userParams, err := buildInputParamMapAndCommand(cmd)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    context = initializeCLIContext(command, write, userParams)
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
    result := constructUrl("https", "test.endpoint", "/v3/auth/tokens", "")
    assert.Equal(t, "https://test.endpoint/v3/auth/tokens", result)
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
    serviceCmd := []string{util.CliShortName, "HWCloudCliTest", "CreateDCSInstance", "--project_id=123", "--region=br-iaas-odin1"}
    command, userParams, err := buildInputParamMapAndCommand(serviceCmd)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    currentRegionValue, currentRegionKey, err := getRegionForYaml(command, userParams)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.Equal(t, "br-iaas-odin1", currentRegionValue.Value)
    assert.Equal(t, config.Region, currentRegionKey)

    userParams[config.RegionWithCli] = &meta.UserParamValue{Value: defaultRegionValue, HasParsed: true}
    currentRegionValue, currentRegionKey, err = getRegionForYaml(command, userParams)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.Equal(t, defaultRegionValue, currentRegionValue.Value)
    assert.Equal(t, config.RegionWithCli, currentRegionKey)

    delete(userParams, config.RegionWithCli)
    delete(userParams, config.Region)
    userParams[config.ProfileFieldWithCli] = &meta.UserParamValue{Value: "notExistForRegionTest", HasParsed: true}
    currentRegionValue, currentRegionKey, err = getRegionForYaml(command, userParams)
    assert.NotNil(t, err)
    assert.Equal(t, util.NullString, currentRegionValue.Value)
    assert.Equal(t, util.NullString, currentRegionKey)
}

func TestDoAutoCompleteCmd(t *testing.T) {
    write.Reset()
    context := &Context{Write: write}
    doAutoCompleteCmd(context)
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
        context = initializeCLIContext(command, write, userParams)
        doAutoCompleteCmd(context)
        assert.Contains(t, context.Write.(*bytes.Buffer).String(), "Description:\n  开启和关闭自动补全")
        assert.Contains(t, context.Write.(*bytes.Buffer).String(), "Usage:\n  "+util.CliShortName+" auto-complete <operation>")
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
    context = initializeCLIContext(command, write, userParams)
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
    assert.Contains(t, context.Write.(*bytes.Buffer).String(), "Usage:\n  "+util.CliShortName+" auto-complete on")

    context.Write.(*bytes.Buffer).Reset()
    context.command.operation = config.Off
    doAutoCompleteCmd(context)
    assert.Contains(t, context.Write.(*bytes.Buffer).String(), "Description:\n  关闭自动补全功能")
    assert.Contains(t, context.Write.(*bytes.Buffer).String(), "Usage:\n  "+util.CliShortName+" auto-complete off")

    context.Write.(*bytes.Buffer).Reset()
    context.command.isHelp = false
    context.inputParams = meta.UserParams{"test": &meta.UserParamValue{Value: "test", HasParsed: true}}
    doAutoCompleteCmd(context)
    assert.Equal(t, util.NullString, context.Write.(*bytes.Buffer).String())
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

func TestHandleIoUtilWriteFileForObs(t *testing.T) {
    err := handleIoUtilWriteFileForObs(nil, "test")
    assert.Nil(t, err)
    err = handleIoUtilWriteFileForObs(os.ErrPermission, "test")
    util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_SAVE_FILE_DIR_PERMISSION_ERROR, "test")))
    err = handleIoUtilWriteFileForObs(os.ErrNotExist, "test")
    util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_SAVE_FILE_DIR_NOT_EXIST_ERROR, "test")))
    err = handleIoUtilWriteFileForObs(errors.New(util.NoSpaceToWritStr), "test")
    util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_SAVE_FILE_DIR_NO_SPACE_ERROR, "test")))
    err = handleIoUtilWriteFileForObs(errors.New("error"), "test")
    util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_SAVE_FILE_FAILED, "error")))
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
    bodyMap := make([]interface{}, 0)
    assert.Equal(t, []interface{}{}, setArray(bodyMap))

    bodyMap = append(bodyMap, map[interface{}]interface{}{"id": "11", "type": 0})
    assert.Equal(t, []interface{}{map[string]interface{}{"id": "11", "type": 0}}, setArray(bodyMap))

    bodyMap[0] = []interface{}{"id"}
    assert.Equal(t, []interface{}{[]interface{}{"id"}}, setArray(bodyMap))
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

func TestTransformMap(t *testing.T) {
    outputMap := transformMap(nil)
    assert.Nil(t, outputMap)

    inputMap := map[interface{}]interface{}{}
    outputMap = transformMap(inputMap)
    assert.Len(t, outputMap, 0)
    inputMap["test"] = map[interface{}]interface{}{true: "test"}
    outputMap = transformMap(inputMap)
    assert.Equal(t, map[string]interface{}{"test": map[string]interface{}{"true": "test"}}, outputMap)

    inputMap["test"] = []interface{}{map[interface{}]interface{}{true: "test"}}
    outputMap = transformMap(inputMap)
    assert.Equal(t, map[string]interface{}{"test": []interface{}{map[string]interface{}{"true": "test"}}}, outputMap)
    delete(inputMap, "test")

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

func TestGetRequestTemplateBody(t *testing.T) {
    mapBody, err := getRequestTemplateBody(nil)
    assert.Nil(t, err)
    assert.Nil(t, mapBody)

    apiDefinition := &meta.ApiDefinition{Request: meta.CLIRequest{Body: util.NullString}}
    mapBody, err = getRequestTemplateBody(apiDefinition)
    assert.Nil(t, err)
    assert.Nil(t, mapBody)

    apiDefinition = &meta.ApiDefinition{Request: meta.CLIRequest{Body: "test"}}
    mapBody, err = getRequestTemplateBody(apiDefinition)
    assert.Contains(t, err.Error(), "invalid character")
    assert.Equal(t, map[string]interface{}{}, mapBody)

    apiDefinition = &meta.ApiDefinition{Request: meta.CLIRequest{Body: "{\"test\": \"test\"}"}}
    mapBody, err = getRequestTemplateBody(apiDefinition)
    assert.Nil(t, err)
    assert.Equal(t, map[string]interface{}{"body": map[string]interface{}{"test": "test"}}, mapBody)

    apiDefinition = &meta.ApiDefinition{Request: meta.CLIRequest{Body: map[interface{}]interface{}{"test": "test"}}}
    mapBody, err = getRequestTemplateBody(apiDefinition)
    assert.Nil(t, err)
    assert.Equal(t, map[string]interface{}{"body": map[string]interface{}{"test": "test"}}, mapBody)

    apiDefinition = &meta.ApiDefinition{Request: meta.CLIRequest{Body: []interface{}{"test"}}}
    mapBody, err = getRequestTemplateBody(apiDefinition)
    assert.Nil(t, err)
    assert.Equal(t, map[string]interface{}{"body": []interface{}{"test"}}, mapBody)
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

func TestNeedSkipParam(t *testing.T) {
    command := &Command{}
    assert.True(t, needSkipParam(command))
    command.service = updateOperate
    assert.True(t, needSkipParam(command))
    command.service = configureOperate
    assert.False(t, needSkipParam(command))
    command.service = "ConfiGure"
    assert.False(t, needSkipParam(command))
    command.service = metaOperate
    assert.False(t, needSkipParam(command))
    command.operation = config.ClearOperation
    assert.False(t, needSkipParam(command))
    command.operation = config.DownloadOperation
    assert.True(t, needSkipParam(command))
    command.isHelp = true
    assert.False(t, needSkipParam(command))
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

func TestOperatorMeta(t *testing.T) {
    operatorMeta(&Context{})
    write.Reset()
    paramMap := [][]string{{util.CliShortName, metaOperate}, {util.CliShortName, metaOperate, "--a=", clear},
        {util.CliShortName, metaOperate, paramHelp, clear}, {util.CliShortName, metaOperate, "test"},
        {util.CliShortName, metaOperate, clear}, {util.CliShortName, metaOperate, config.ClearOperation},
        {util.CliShortName, metaOperate, config.ClearOperation, paramHelp}, {util.CliShortName, metaOperate, config.DownloadOperation, paramHelp}}
    for index, value := range paramMap {
        write.Reset()
        command, userParams, err := buildInputParamMapAndCommand(value)
        assert.Nil(t, err)
        if err != nil {
            return
        }
        context := initializeCLIContext(command, write, userParams)
        operatorMeta(context)
        if index < 4 {
            assert.Contains(t, context.Write.(*bytes.Buffer).String(), "Description:\n  缓存文件管理,下载、清除元数据缓存文件")
            assert.Contains(t, context.Write.(*bytes.Buffer).String(), "Usage:\n  "+util.CliShortName+" meta <operation>")
            if util.IsWindows() {
                assert.Contains(t, context.Write.(*bytes.Buffer).String(), "Available Operations:\n")
            } else {
                assert.Contains(t, context.Write.(*bytes.Buffer).String(), "Available Operations:\n  clear\n  download\n")
            }
        } else if index == 4 || index == 5 {
            assert.Equal(t, util.NullString, context.Write.(*bytes.Buffer).String())
        } else if index == 6 {
            assert.Contains(t, context.Write.(*bytes.Buffer).String(), "Description:\n  清除本地元数据缓存")
            assert.Contains(t, context.Write.(*bytes.Buffer).String(), "Usage:\n  "+util.CliShortName+" meta clear")
        } else {
            assert.Contains(t, context.Write.(*bytes.Buffer).String(), "Description:\n  下载离线元数据包")
            assert.Contains(t, context.Write.(*bytes.Buffer).String(), "Usage:\n  "+util.CliShortName+" meta download [--cli-profile=profileName --cli-skip-secure-verify=false]")
        }
    }
}

func TestDoDownload(t *testing.T) {
    err := doDownload()
    assert.Nil(t, err)
    if err != nil {
        return
    }
}

func TestIsNeedDownload(t *testing.T) {
    config.IsMutual = true
    assert.True(t, isNeedDownload())
    assert.False(t, config.IsMutual)
}

func TestSpinnerDuringBusy(t *testing.T) {
    wg := &sync.WaitGroup{}
    wg.Add(1)
    sig := make(chan struct{})
    defer close(sig)
    go spinnerDuringBusy(sig, wg, util.GetMessage(util.MSG_OFFLINE_META_PACKAGE_DECOMPRESS_TIP))
    time.Sleep(3 * time.Second)
    sig <- struct{}{}
    wg.Wait()
    assert.True(t, true)
}

func TestFormatRequestData(t *testing.T) {
    _, err := formatRequestData(nil)
    assert.Nil(t, err)

    body, err := formatRequestData("test")
    assert.Equal(t, strings.NewReader("test"), body)
    assert.Nil(t, err)

    body, err = formatRequestData([]byte{'s'})
    assert.Equal(t, bytes.NewReader([]byte{'s'}), body)
    assert.Nil(t, err)

    body, err = formatRequestData(bytes.NewReader([]byte{'a', 'a'}))
    assert.Equal(t, bytes.NewReader([]byte{'a', 'a'}), body)
    assert.Nil(t, err)

    body, err = formatRequestData(1)
    assert.Nil(t, body)
    assert.EqualError(t, err, "invalid request data")
}

func TestGetContentType(t *testing.T) {
    response := &http.Response{Header: http.Header{}}
    contentType := getContentType(response)
    assert.Equal(t, util.NullString, contentType)
    response.Header["Content-Type"] = []string{"test"}
    contentType = getContentType(response)
    assert.Equal(t, "test", contentType)
}

func TestProcessResponse(t *testing.T) {
    context := &Context{command: &Command{Output: &util.OutputInfo{}}}
    processResponse(nil, context)
    response := &http.Response{Body: io.NopCloser(strings.NewReader(util.NullString))}
    processResponse(response, context)

    response.Header = http.Header{"Content-Type": []string{"application/xml"}}
    response.StatusCode = 203
    processResponse(response, context)
    response.Header.Del("Content-Type")
    response.StatusCode = 500
    processResponse(response, context)
    response.Header["X-Request-Id"] = []string{"test"}
    response.StatusCode = 700
    processResponse(response, context)
    response.Header["Content-Type"] = []string{"test"}
    processResponse(response, context)
}

func TestBuildCommand(t *testing.T) {
    command := &Command{}
    params := buildCommand(command, []string{})
    assert.Equal(t, []string{}, params)
    params = buildCommand(command, []string{util.CliShortName, "--help"})
    assert.Equal(t, []string{"--help"}, params)
    params = buildCommand(command, []string{util.CliShortName, "ecs", "--help"})
    assert.Equal(t, []string{"--help"}, params)
    assert.Equal(t, "ecs", command.service)
    assert.Equal(t, util.NullString, command.operation)
    params = buildCommand(command, []string{util.CliShortName, "ecs", "test", "--help"})
    assert.Equal(t, []string{"--help"}, params)
    assert.Equal(t, "ecs", command.service)
    assert.Equal(t, "test", command.operation)
}
