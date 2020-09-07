package cli

import (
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

    inputCommandStr1 := []string{"hcloud", "--debug", "--region=XXX", "ecs", "ShowServer", "--server_id=XXXX"}
    commandStr1 := preProcessCommand(inputCommandStr1)
    assert.Equal(t, []string{"hcloud", "ecs", "ShowServer", "--debug", "--region=XXX", "--server_id=XXXX"}, commandStr1)

    inputCommandStr2 := []string{"hcloud", "--debug", "--region=XXX", "--output=XXX", "ecs", "ShowServer", "--server_id=XXXX"}
    commandStr2 := preProcessCommand(inputCommandStr2)
    assert.Equal(t, []string{"hcloud", "ecs", "ShowServer", "--output=XXX", "--debug", "--region=XXX", "--server_id=XXXX"}, commandStr2)

    inputCommandStr3 := []string{"hcloud", "--debug", "--region=XXX", "--project-id=XXX"}
    commandStr3 := preProcessCommand(inputCommandStr3)
    assert.Equal(t, []string{"hcloud", "--debug", "--region=XXX", "--project-id=XXX"}, commandStr3)
}

func TestCheckParamFormat(t *testing.T) {

    var param string
    var result bool
    param = "--region=cn-north-1"
    result = checkParamFormat(param)
    assert.True(t, result)

    param = "--help"
    result = checkParamFormat(param)
    assert.True(t, result)

    param = "--region="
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

    params := []string{"hcloud", "configure", "set", "--region=XXX", "--project-id=XXX"}
    result, err := hasDuplicateParam(params)
    expected := []string{"hcloud", "configure", "set", "--project-id=XXX", "--region=XXX"}
    assert.Nil(t, err)
    assert.Equal(t, expected, result)
    params = []string{"hcloud", "configure", "set", "--region=region2", "--project-id=project", "--region=region1"}
    result, err = hasDuplicateParam(params)
    expected = []string{"hcloud", "configure", "set", "--project-id=project", "--region=region1", "--region=region2"}
    assert.NotNil(t, err)
    assert.Equal(t, expected, result)
    params = []string{"hcloud", "configure", "set", "--region=region1", "--project-id=project", "--region=region1"}
    result, err = hasDuplicateParam(params)
    expected = []string{"hcloud", "configure", "set", "--project-id=project", "--region=region1"}
    assert.Nil(t, err)
    assert.Equal(t, expected, result)
}

func TestRemoveDuplicateParam(t *testing.T) {
    params := []string{"--region=region1", "--region=region1", "--region=region2", "--project-id=project", "--region=region1"}
    param := "--region=region1"
    params = removeDuplicateParam(params, param)
    expected := []string{"--region=region2", "--project-id=project", "--region=region1"}
    assert.Equal(t, expected, params)

    params = []string{"--region=region1", "--region=region1", "--region=region2", "--project-id=project", "--region=region1"}
    param = "--region=region2"
    params = removeDuplicateParam(params, param)
    expected = []string{"--region=region1", "--region=region1", "--project-id=project", "--region=region1", "--region=region2"}
    assert.Equal(t, expected, params)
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

    inputParams = []string{"hcloud", "configure", "set", "--profile=test", "--output=table"}
    commandParams = getCommandParams(inputParams)
    assert.Equal(t, []string{"--profile=test", "--output=table"}, commandParams)

    inputParams = []string{"hcloud", "ecs", "ListServersDetails", "--page=2", "--profile=test", "--output=table"}
    commandParams = getCommandParams(inputParams)
    assert.Equal(t, []string{"--page=2", "--profile=test", "--output=table"}, commandParams)

    inputParams = []string{"hcloud", "ecs", "NovaListAvailabilityZones"}
    commandParams = getCommandParams(inputParams)
    assert.Equal(t, 0, len(commandParams))
}

func TestCheckServiceCommand(t *testing.T) {
    InnerRequestFlag = true
    serviceCmd := []string{"hcloud", "--profile"}
    flag, isMultiple := checkServiceAndOperation(serviceCmd)
    assert.False(t, flag)
    assert.False(t, isMultiple)

    serviceCmd = []string{"hcloud", "asdf"}
    flag, isMultiple = checkServiceAndOperation(serviceCmd)
    assert.False(t, flag)
    assert.False(t, isMultiple)

    serviceCmd = []string{"hcloud", "ecs"}
    flag, isMultiple = checkServiceAndOperation(serviceCmd)
    assert.False(t, flag)
    assert.False(t, isMultiple)

    serviceCmd = []string{"hcloud", "ecs", "--help"}
    flag, isMultiple = checkServiceAndOperation(serviceCmd)
    assert.False(t, flag)
    assert.False(t, isMultiple)

    serviceCmd = []string{"hcloud", "ecs", "BindServerVirtualIp"}
    flag, isMultiple = checkServiceAndOperation(serviceCmd)
    assert.False(t, flag)
    assert.False(t, isMultiple)

    serviceCmd = []string{"hcloud", "ecs", "CreateServers"}
    flag, isMultiple = checkServiceAndOperation(serviceCmd)
    assert.True(t, flag)
    assert.False(t, isMultiple)

    serviceCmd = []string{"hcloud", "ecs", "--output=json"}
    flag, isMultiple = checkServiceAndOperation(serviceCmd)
    assert.False(t, flag)
    assert.False(t, isMultiple)
}

func TestConstructCommand(t *testing.T) {

    meta.SetDefaultPath()
    serviceCmd := []string{
        "hcloud",
        "ecs",
        "CreateServers",
        "--availability_zone=br-iaas-odin1a",
        "--flavor-ref=c3.small.1",
        "--image-ref=8e52e33d-1f2f-4d65-XXXX-c42cc420edc1",
        "--name=hcloudTest6",
        "--vpc-id=e142a9da-c2db-4cba-9a15-ab425748c2ff",
        "--nics.1.subnet-id=423ef46d-6eac-4cfa-9c78-cea28204a108",
        "--root_volume.volumetype=SATA",
        "--region=br-iaas-odin1",
    }

    command, err := constructCommand(serviceCmd)
    assert.Nil(t, err)
    assert.Equal(t, "ecs", command.service)
    assert.Equal(t, "CreateServers", command.operation)
    assert.Equal(t, "ecs"+string(os.PathSeparator)+"CreateServers.yaml", command.defFile)
    assert.Equal(t, service, command.commandType)
    assert.False(t, command.isHelp)
}

func TestCheckRequiredParam(t *testing.T) {
    SetInnerRequestFlag()
    meta.SetDefaultPath()
    serviceCmd := []string{
        "hcloud",
        "ecs",
        "NovaShowVersion",
        "--api_version=v2",
        "--region=br-iaas-odin1",
    }

    command, err := constructCommand(serviceCmd)
    assert.Nil(t, err)
    inputParams := getCommandParams(serviceCmd)
    err = checkRequiredParam(&command, inputParams)
    assert.Nil(t, err)

    serviceCmd = []string{
        "hcloud",
        "ecs",
        "CreateServers",
        "--project_id=123",
        "--server.availability_zone=br-iaas-odin1a",
        "--server.flavorRef=c3.small.1",
        "--server.imageRef=8e52e33d-1f2f-4d65-XXXX-c42cc420edc1",
        "--server.name=hcloudTest6",
        "--server.nics.s1.subnet_id=423ef46d-6eac-4cfa-9c78-cea28204a108",
        "--server.vpcid=e142a9da-c2db-4cba-9a15-ab425748c2ff",
        "--server.root_volume.volumetype=SATA",
        "--region=br-iaas-odin1",
    }

    command, err = constructCommand(serviceCmd)
    assert.Nil(t, err)
    inputParams = getCommandParams(serviceCmd)
    err = checkRequiredParam(&command, inputParams)
    if err != nil {
        assert.Equal(t, "缺少必填参数: server.nics.[N].subnet_id", err.Error())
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
    assert.Equal(t, config.NullString, dstParam)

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
    innerParam := meta.InnerParam{ParamName: "external_fields.{*}", Alias: "external_fields.{*}", Required: false,
        Position: paramPositionBody, ParamType: "object", Usage: "根据用户自定义数据类型,填入相应的数值。"}
    var err error
    for index := 0; index < len(params); index++ {
        input := params[index]
        inputKey, inputValue := getParamDetail(input)
        upItem[inputKey] = config.NullString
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
    serviceCmd := []string{
        "--debug",
    }
    util.SetCLIWorkMode(serviceCmd)
    templateStr := `{
    "server": {
        "adminPass": "",
        "availability_zone": "",
        "count": "",
        "data_volumes": [
            {
                "cluster_id": "",
                "cluster_type": "",
                "data_image_id": "",
                "extendparam": {
                    "resourceSpecCode": "",
                    "resourceType": "",
                    "snapshotId": ""
                },
                "hw:passthrough": "",
                "metadata": {
                    "__system__cmkid": "",
                    "__system__encrypted": ""
                },
                "multiattach": "",
                "shareable": "",
                "size": "",
                "volumetype": ""
            }
        ],
        "description": "",
        "extendparam": {
            "chargingMode": "",
            "enterprise_project_id": "",
            "isAutoPay": "",
            "isAutoRenew": "",
            "marketType": "",
            "periodNum": "",
            "periodType": "",
            "regionID": "",
            "spotPrice": "",
            "support_auto_recovery": ""
        },
        "flavorRef": "",
        "imageRef": "",
        "isAutoRename": "",
        "key_name": "",
        "metadata": {
            "": ""
        },
        "name": "",
        "nics": [
            {
                "ip_address": "",
                "ipv6_bandwidth": "",
                "ipv6_enable": "",
                "subnet_id": ""
            }
        ],
        "os:scheduler_hints": {
            "group": ""
        },
        "publicip": {
            "eip": {
                "bandwidth": {
                    "chargemode": "",
                    "id": "",
                    "sharetype": "",
                    "size": ""
                },
                "extendparam": {
                    "chargingMode": ""
                },
                "iptype": ""
            },
            "id": ""
        },
        "root_volume": {
            "extendparam": {
                "resourceSpecCode": "",
                "resourceType": "",
                "snapshotId": ""
            },
            "hw:passthrough": "",
            "size": "",
            "volumetype": ""
        },
        "security_groups": [
            {
                "id": ""
            }
        ],
        "server_tags": [
            {
                "key": "",
                "value": ""
            }
        ],
        "tags": [
            ""
        ],
        "user_data": "",
        "vpcid": ""
    }
}`

    targetBody := `{
    "body": {
        "server": {
            "availability_zone": "br-iaas-odin1a",
            "data_volumes": [
                {
                    "cluster_id": "1",
                    "extendparam": {
                        "resourceSpecCode": "002"
                    },
                    "size": 120,
                    "volumetype": "SSD"
                },
                {
                    "extendparam": {
                        "resourceSpecCode": "003"
                    },
                    "size": 150,
                    "volumetype": "SSD"
                }
            ],
            "flavorRef": "c3.small.123",
            "imageRef": "48e05eef-5029-44cc-a20b-4858eaeb3c8a",
            "metadata": {
                "testkey1": "testvalue1",
                "testkey2": "testvalue2"
            },
            "name": "test",
            "nics": [
                {
                    "subnet_id": "423ef46d-6eac-4cfa-9c78-cea28204a108"
                },
                {
                    "subnet_id": "192.168.0.1"
                }
            ],
            "publicip": {
                "eip": {
                    "bandwidth": {
                        "id": "10",
                        "sharetype": "PER"
                    }
                },
                "id": "008"
            },
            "root_volume": {
                "extendparam": {
                    "resourceSpecCode": "001"
                },
                "volumetype": "SSD"
            },
            "security_groups": [
                {
                    "id": "12"
                },
                {
                    "id": "34"
                }
            ],
            "tags": [
                "test",
                "dev"
            ],
            "vpcid": "e142a9da-c2db-4cba-9a15-ab425748c2ff"
        }
    }
}`

    params := []string{
        "hcloud",
        "ecs",
        "CreateServers",
        "--server.availability_zone=br-iaas-odin1a",
        "--server.flavorRef=c3.small.123",
        "--server.imageRef=48e05eef-5029-44cc-a20b-4858eaeb3c8a",
        "--server.name=test",
        "--server.vpcid=e142a9da-c2db-4cba-9a15-ab425748c2ff",
        "--server.nics.1.subnet_id=423ef46d-6eac-4cfa-9c78-cea28204a108",
        "--server.security_groups.1.id=12",
        "--server.security_groups.2.id=34",
        "--server.nics.2.subnet_id=192.168.0.1",
        "--server.root_volume.extendparam.resourceSpecCode=001",
        "--server.root_volume.volumetype=SSD",
        "--server.data_volumes.1.size=120",
        "--server.data_volumes.1.cluster_id=1",
        "--server.data_volumes.1.volumetype=SSD",
        "--server.data_volumes.1.extendparam.resourceSpecCode=002",
        "--server.data_volumes.2.size=150",
        "--server.data_volumes.2.volumetype=SSD",
        "--server.data_volumes.2.extendparam.resourceSpecCode=003",
        "--server.publicip.id=008",
        "--server.publicip.eip.bandwidth.id=10",
        "--server.publicip.eip.bandwidth.sharetype=PER",
        "--server.tags.1=test",
        "--server.tags.2=dev",
        "--server.metadata.testkey1=testvalue1",
        "--server.metadata.testkey2=testvalue2",
    }

    _, err := constructCommand(append(params, "--region=br-iaas-odin1"))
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

    targetBody = strings.Replace(targetBody, util.NewlineSeparator, config.NullString, -1)
    targetBody = strings.Replace(targetBody, config.OneSpaceStr, config.NullString, -1)
    assert.Equal(t, targetBody, objBodyStr)
}

func TestDoConfigureCmd(t *testing.T) {
    SetInnerRequestFlag()
    meta.SetDefaultPath()
    configPath := meta.GetRootPath() + "config.json"
    _ = os.Remove(configPath)

    targetProfile := config.Profile{ProfileName: "test", AuthMode: "AKSK", AccessKeyId: "TESTACCESSKEYIDNUM01",
        SecretAccessKey: "TESTsecretKEYIDNUM01TESTsecretKEYIDNUM01", OutputFormat: config.JsonFormat}
    cmd := []string{"hcloud", "configure", "set", "--profile=test", "--access-key=TESTACCESSKEYIDNUM01", "--secret-key=TESTsecretKEYIDNUM01TESTsecretKEYIDNUM01"}
    doConfigureCmd(cmd)

    profile, err := getCurrentProfile(nil)
    assert.Nil(t, err)
    cipherKey, err := config.LoadCipherKey()
    assert.Nil(t, err)
    conf, err := config.LoadConfiguration(cipherKey)
    assert.Nil(t, err)

    targetProfile.SetConfiguration(&conf)
    err = targetProfile.SetEncryptAkAndSk(targetProfile.AccessKeyId, targetProfile.SecretAccessKey)
    assert.Nil(t, err)
    targetProfile.SetConfiguration(nil)
    profile.SetConfiguration(nil)
    assert.Equal(t, targetProfile, profile)

    param := []string{"--profile=test"}
    profile, err = getCurrentProfile(param)
    assert.Nil(t, err)
    profile.SetConfiguration(nil)
    assert.Equal(t, targetProfile, profile)

    cmd = []string{"hcloud", "configure", "delete", "--profile=test"}
    doConfigureCmd(cmd)
    profile, err = getCurrentProfile(param)
    assert.NotNil(t, err)

    profile.SetConfiguration(nil)
    assert.Equal(t, config.Profile{}, profile)

    targetProfile = config.Profile{ProfileName: "test", AuthMode: "token", XAuthToken: "1", OutputFormat: config.JsonFormat}
    cmd = []string{"hcloud", "configure", "set", "--profile=test", "--X-Auth-Token=1"}
    doConfigureCmd(cmd)
    conf, err = config.LoadConfiguration(cipherKey)
    assert.Nil(t, err)
    param = []string{"--profile=test"}
    profile, err = getCurrentProfile(param)
    assert.Nil(t, err)
    targetProfile.SetConfiguration(&conf)
    targetProfile.SetEncryptToken(targetProfile.XAuthToken)
    targetProfile.SetConfiguration(nil)
    profile.SetConfiguration(nil)
    assert.Equal(t, targetProfile, profile)

    cmd = []string{"hcloud", "configure", "delete", "--profile=test"}
    doConfigureCmd(cmd)
    profile, err = getCurrentProfile(param)
    assert.NotNil(t, err)
    profile.SetConfiguration(nil)
    assert.Equal(t, config.Profile{}, profile)

    cmd = []string{"hcloud", "configure", config.InitOperation, "--help"}
    doConfigureCmd(cmd)

    cmd = []string{"hcloud", "configure", "set", "--help"}
    doConfigureCmd(cmd)

    cmd = []string{"hcloud", "configure", "list", "--help"}
    doConfigureCmd(cmd)

    cmd = []string{"hcloud", "configure", "show", "--help"}
    doConfigureCmd(cmd)

    cmd = []string{"hcloud", "configure", "delete", "--help"}
    doConfigureCmd(cmd)

    _ = os.Remove(configPath)
}

func TestParseCliInputParam(t *testing.T) {
    cmd := []string{"hcloud", "configure", "set", "--profile=test", "--mode=token", "--X-Auth-Token=1"}
    targetMap := make(map[string]string)
    targetMap[config.XAuthToken] = "1"
    targetMap[config.Mode] = "token"
    targetMap[config.ProfileField] = "test"

    paramMap, err := parseCliInputParam(cmd)
    assert.Nil(t, err)
    assert.Equal(t, targetMap, paramMap)

    cmd = []string{"hcloud", "configure", "set", "--profile=", "--mode=token", "--X-Auth-Token=1"}
    paramMap, err = parseCliInputParam(cmd)
    assert.NotNil(t, err)
    assert.Nil(t, paramMap)

}

func TestGetParamMapAndCheck(t *testing.T) {
    cmd := []string{"hcloud", "configure", "set", "--profile=test", "--mode=token", "--X-Auth-Token=1"}
    operation := "set"
    targetMap := make(map[string]string)
    targetMap[config.XAuthToken] = "1"
    targetMap[config.Mode] = "token"
    targetMap[config.ProfileField] = "test"

    paramMap, err := getParamMapAndCheck(operation, cmd)
    assert.Nil(t, err)
    assert.Equal(t, targetMap, paramMap)

    cmd = []string{"hcloud", "configure", "set", "--profile=test", "--mode=token", "--X-Auth-Token=1", "--region"}
    paramMap, err = getParamMapAndCheck(operation, cmd)
    assert.NotNil(t, err)
    assert.Nil(t, paramMap)

    cmd = []string{"hcloud", "configure"}
    paramMap, _ = getParamMapAndCheck(operation, cmd)
    assert.Nil(t, paramMap)
}

func TestProcessSingleSystemCommand(t *testing.T) {
    cmd := []string{"hcloud", "history"}
    processSingleSystemCommand(cmd)

    cmd = []string{"hcloud", "history", "--help"}
    processSingleSystemCommand(cmd)

    cmd = []string{"hcloud", "update", "--help"}
    processSingleSystemCommand(cmd)

    cmd = []string{"hcloud", "login", "--username=xxx", "--password=xxx", "--domain=xxx", "--region=xxx"}
    processSingleSystemCommand(cmd)

    cmd = []string{"hcloud", "login", "--help"}
    processSingleSystemCommand(cmd)

    cmd = []string{"hcloud", "meta", "--help"}
    processSingleSystemCommand(cmd)

    assert.True(t, true)
}

func TestCheckConfigureInput(t *testing.T) {
    cmd := []string{"hcloud", "configure"}
    result := checkConfigureInput(cmd)
    assert.False(t, result)

    cmd = []string{"hcloud", "configure", "set"}
    result = checkConfigureInput(cmd)
    assert.True(t, result)

    cmd = []string{"hcloud", "configure", "create"}
    result = checkConfigureInput(cmd)
    assert.False(t, result)

    cmd = []string{"hcloud", "configure", "--help"}
    result = checkConfigureInput(cmd)
    assert.False(t, result)
}

func TestTransformParam(t *testing.T) {
    key := "username"
    value := "xxxx"

    objParam, paramPosition, err := transformParam(key, value)
    assert.Nil(t, err)
    expectParam := "--" + key + "=" + value
    assert.Equal(t, expectParam, objParam)
    assert.Equal(t, option, paramPosition)
}

func TestCreateAndSetAnonymousProfile(t *testing.T) {
    cliContext := &Context{}
    option := []string{"--profile=test"}
    authParam := []string{"--access-key=TESTACCESSKEYIDNUM01", "--secret-key=TESTsecretKEYIDNUM01TESTsecretKEYIDNUM01"}
    cliContext.options = option
    cliContext.authParams = authParam

    err := createAndSetAnonymousProfile(cliContext)
    assert.NotNil(t, err)

    expectProfile := &config.Profile{
        AuthMode:        meta.AkSk,
        OutputFormat:    config.RawFormat,
        AccessKeyId:     "x",
        SecretAccessKey: "xxx",
    }

    cliContext.options = []string{}
    err = createAndSetAnonymousProfile(cliContext)
    assert.Nil(t, err)
    assert.Equal(t, expectProfile.AuthMode, cliContext.profile.AuthMode)
    assert.Equal(t, expectProfile.OutputFormat, cliContext.profile.OutputFormat)
}

func TestCreateUserProfile(t *testing.T) {
    cliContext := &Context{}
    intputParam := []string{"hcloud", "ecs", "--offset=1", "--domain=xxx", "--username=x", "--password=xx", "--region=x", "--project_id=xxx"}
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

func TestIsAliasRepeat(t *testing.T) {
    params := []meta.InnerParam{{ParamName: "region", Alias: "region"}, {ParamName: "availability_zone", Alias: "region"}}

    err := isAliasRepeat(params)
    assert.NotNil(t, err)

    params = []meta.InnerParam{{ParamName: "region", Alias: "region"}, {ParamName: "availability_zone", Alias: "availability_zone"}}
    err = isAliasRepeat(params)
    assert.Nil(t, err)
}

func TestReplaceParamAlias(t *testing.T) {
    serverName := "server.Name"
    serverNameAlias := "name"
    customMeta := []meta.InnerParam{{ParamName: serverName, Alias: serverNameAlias}, {ParamName: "server.availability_zone", Alias: "zone"}}
    param := meta.InnerParam{ParamName: serverName}
    replaceParamAlias(customMeta, serverName, &param)

    assert.Equal(t, serverNameAlias, param.Alias)
}

func TestNeedPrintBody(t *testing.T) {
    result := needPrintBody("obs", "GetObject")
    assert.False(t, result)

    result = needPrintBody("ecs", "CreateServers")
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
    result, stardardService := isServiceValid("ecs")
    assert.Equal(t, "ECS", stardardService)
    assert.True(t, result)

    result, stardardService = isServiceValid("eCs")
    assert.Equal(t, "ECS", stardardService)
    assert.True(t, result)

    result, stardardService = isServiceValid("Ecs")
    assert.Equal(t, "ECS", stardardService)
    assert.True(t, result)

    result, stardardService = isServiceValid("ECS")
    assert.Equal(t, "ECS", stardardService)
    assert.True(t, result)

    result, stardardService = isServiceValid("test")
    assert.Equal(t, "test", stardardService)
    assert.False(t, result)
}

func TestIsOperationValid(t *testing.T) {
    InnerRequestFlag = true
    meta.SetDefaultPath()
    result, isMultiple, stardardOperation := isOperationValid("ECS", "CreateServers")
    assert.Equal(t, "CreateServers", strings.Split(stardardOperation, "/")[0])
    assert.True(t, result)
    assert.False(t, isMultiple)
    result, isMultiple, stardardOperation = isOperationValid("ECS", "createservers")
    assert.Equal(t, "CreateServers", strings.Split(stardardOperation, "/")[0])
    assert.True(t, result)
    assert.False(t, isMultiple)
    result, isMultiple, stardardOperation = isOperationValid("ECS", "crEateServers")
    assert.Equal(t, "CreateServers", strings.Split(stardardOperation, "/")[0])
    assert.True(t, result)
    assert.False(t, isMultiple)
    result, isMultiple, stardardOperation = isOperationValid("ECS", "CREATESERVERS")
    assert.Equal(t, "CreateServers", strings.Split(stardardOperation, "/")[0])
    assert.True(t, result)
    assert.False(t, isMultiple)
    result, isMultiple, stardardOperation = isOperationValid("ECS", "CreateServer")
    assert.Equal(t, "CreateServer", strings.Split(stardardOperation, "/")[0])
    assert.False(t, result)
    assert.False(t, isMultiple)
}

func TestGetRegionForYaml(t *testing.T) {
    serviceCmd := []string{
        "hcloud",
        "ecs",
        "CreateServers",
        "--project_id=123",
        "--region=br-iaas-odin1",
    }
    region := getRegionForYaml(serviceCmd, "ecs")
    assert.Equal(t, "br-iaas-odin1", region)

    serviceCmd = []string{
        "hcloud",
        "ecs",
        "CreateServers",
        "--project_id=123",
    }
    region = getRegionForYaml(serviceCmd, "ecs")
    assert.Equal(t, config.NullString, region)
}

func TestCheckRegion(t *testing.T) {
    var command Command
    command.service = "ecs"
    err := checkRegion(command, "br-iaas-odin1")
    assert.Nil(t, err)
}

func TestSetApiDefinitionOutputWhenTable(t *testing.T) {
    apiDef := meta.ApiDefinition{}
    var cliContext Context
    cliContext.inputParams = []string{"--region=cn-north-7", "--output-cols=Name,CreationDate", "--output-rows=ListAllMyBucketsResult.Buckets.Bucket[0]"}
    setApiDefinitionOutputWhenTable(&cliContext, &apiDef)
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
    columns := []util.Column{}
    columns = append(append(append(columns, column1), column2), column3)
    assert.Equal(t, columns, apiDef.Output.TableFormat.Columns)
}

func TestIsMetaCmdValid(t *testing.T) {
    pathParams := []string{"hcloud", "meta"}
    result := isMetaCmdValid(pathParams)
    assert.True(t, result)
    pathParams = []string{"hcloud", "meta", "--help", "--clear"}
    result = isMetaCmdValid(pathParams)
    assert.True(t, result)
    pathParams = []string{"hcloud", "meta", "--a", "--clear"}
    result = isMetaCmdValid(pathParams)
    assert.False(t, result)
}

func TestObsReadFile(t *testing.T) {
    fileName := "Test.json"
    fileContent := "HUA WEI CLOUD CLI"
    bodyByte := []byte(fileContent)
    filePath, _ := os.Getwd()
    _ = ioutil.WriteFile(filePath+string(os.PathSeparator)+fileName, bodyByte, 0600)
    cliContext := &Context{}
    pathParams := []string{"--objectName=Test.json"}
    cliContext.pathParams = pathParams;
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
    services, _, _, err := getAllService()
    assert.NotNil(t, services)
    assert.Nil(t, err)
    operations, _, err := getServiceOperations(services[0])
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
    serviceCmd := []string{
        "hcloud",
        "ecs",
        "CreateServers",
        "--debug",
    }

    expectServiceCmd := []string{
        "hcloud",
        "ecs",
        "CreateServers",
    }

    serviceCmd = removeSystemParam(serviceCmd)

    assert.Equal(t, expectServiceCmd, serviceCmd)

    serviceCmd = []string{
        "hcloud",
        "configure",
        "set",
        "-y",
    }

    expectServiceCmd = []string{
        "hcloud",
        "configure",
        "set",
    }

    serviceCmd = removeSystemParam(serviceCmd)

    assert.Equal(t, expectServiceCmd, serviceCmd)
}

func TestProcessMultiLevelSystemCommand(t *testing.T) {
    InnerRequestFlag = true
    meta.SetDefaultPath()
    err := config.SetLanguage()
    assert.Nil(t, err)
    multiLevelCmd := []string{"hcloud", "configure", "list"}
    processMultiLevelSystemCommand(multiLevelCmd)
    multiLevelCmd = []string{"hcloud", "auto-complete"}
    processMultiLevelSystemCommand(multiLevelCmd)
}

func TestIsInParamWhitelist(t *testing.T) {
    InnerRequestFlag = true
    meta.SetDefaultPath()
    err := config.SetLanguage()
    assert.Nil(t, err)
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
    ok := checkNotBodyParam("123", innerParam)
    assert.True(t, ok)
    innerParam = meta.InnerParam{
        Position:  paramPositionQuery,
        ParamType: "string",
        Pattern:   config.AccessKeyRegexp,
    }
    ok = checkNotBodyParam("123", innerParam)
    assert.False(t, ok)
    ok = checkNotBodyParam("8NVTMTXXXXXXXXRCKIOV", innerParam)
    assert.True(t, ok)
    enum := []interface{}{"aaa", "bbb", "ccc"}
    innerParam = meta.InnerParam{
        Position:  paramPositionQuery,
        ParamType: "string",
        EnumValue: enum,
    }
    ok = checkNotBodyParam("123", innerParam)
    assert.False(t, ok)
    ok = checkNotBodyParam("aaa", innerParam)
    assert.True(t, ok)
    innerParam = meta.InnerParam{
        Position:  paramPositionQuery,
        ParamType: "integer",
        Maximum:   8,
        Minimum:   3,
    }
    ok = checkNotBodyParam("1", innerParam)
    assert.False(t, ok)
    ok = checkNotBodyParam("5", innerParam)
    assert.True(t, ok)
    innerParam = meta.InnerParam{
        Position:  paramPositionQuery,
        ParamType: "number",
        Maximum:   8.8,
        Minimum:   3.3,
    }
    ok = checkNotBodyParam("1.1", innerParam)
    assert.False(t, ok)
    ok = checkNotBodyParam("5.5", innerParam)
    assert.True(t, ok)
    innerParam = meta.InnerParam{
        Position:  paramPositionQuery,
        ParamType: "boolean",
    }
    ok = checkNotBodyParam("abc", innerParam)
    assert.False(t, ok)
    ok = checkNotBodyParam("false", innerParam)
    assert.True(t, ok)
    ok = checkNotBodyParam("1.1", innerParam)
    assert.False(t, ok)
    ok = checkNotBodyParam("1", innerParam)
    assert.True(t, ok)
}

func TestTransArrayQueryParam(t *testing.T) {
    innerParam := meta.InnerParam{
        Alias:     "a.b.[N]",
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
        Alias:     "a.b.[N]",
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
        Alias:     "a.[N]",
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
    paramSlice := []string{}
    file, err := getInputJsonFile(paramSlice)
    assert.Nil(t, file)
    assert.Nil(t, err)
    paramSlice = append(paramSlice, "--jsonInput=aa.bb")
    file, err = getInputJsonFile(paramSlice)
    assert.Nil(t, file)
    assert.NotNil(t, err)
}

func TestGetItemValueByName(t *testing.T) {
    inputs := []string{}
    value := getItemValueByName(inputs, paramPositionPath)
    assert.Equal(t, config.NullString, value)
    inputs = append(inputs, "--query=aabb")
    value = getItemValueByName(inputs, paramPositionQuery)
    assert.Equal(t, "aabb", value)
}

func TestProcessServiceCommand(t *testing.T) {
    InnerRequestFlag = true
    meta.SetDefaultPath()
    serviceCmd := []string{hCloud, "HWCloudCliTest", "CreateDbUser", paramHelp}
    processServiceCommand(serviceCmd)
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
