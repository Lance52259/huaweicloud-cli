package cli

import (
    "github.com/stretchr/testify/assert"
    "hwcloudcli/meta"
    "sort"
    "testing"
)

func TestIsHelp(t *testing.T) {

    meta.SetDefaultPath()
    serviceCmd := []string{
        "hcloud",
        "ecs",
        "CreateServers",
    }
    isHelp := IsHelp(serviceCmd)
    assert.False(t, isHelp)

    serviceCmd = []string{
        "hcloud",
        "--help",
    }
    isHelp = IsHelp(serviceCmd)
    assert.True(t, isHelp)

    serviceCmd = []string{
        "hcloud",
    }
    isHelp = IsHelp(serviceCmd)
    assert.False(t, isHelp)

}

func TestOptionHelp(t *testing.T) {

    optionHelp()
    assert.True(t, true)
}

func TestPrintTip(t *testing.T) {
    printTip("test", "tips")
    assert.True(t, true)
}

func TestServiceSupport(t *testing.T) {
    InnerRequestFlag = true
    serviceSupport()
    assert.True(t, true)
}

func TestSystemHelp(t *testing.T) {

    SystemHelp(true)
    SystemHelp(false)
    assert.True(t, true)

}

func TestGetUsage(t *testing.T) {
    InnerRequestFlag = true
    serviceCmd := []string{
        "hcloud",
        "ecs",
        "ListServersDetails",
        "--access-key=TESTACCESSKEYIDNUM01",
        "--secret-key=TESTsecretKEYIDNUM01TESTsecretKEYIDNUM01",
        "--region=br-iaas-odin1",
        "--project_id=060576828680d5762f20c0134588f135",
        "--page=2",
        "--limit=5",
        "--profile=aoding",
    }
    _, _ = constructCommand(serviceCmd)

    paramsLib := ParamsLib
    sort.Sort(ParamSlice(paramsLib))
    // get params
    for index := 0; index < len(paramsLib); index++ {

        param := paramsLib[index]

        if isHiddenParam(param.ParamName) {
            continue
        }

        getUsage(&param)
    }
}

func TestGetRequired(t *testing.T) {
    param := meta.InnerParam{
        Required: false,
    }
    result := getRequired(&param)
    assert.Equal(t, "optional", result)

    param.Required = true
    result = getRequired(&param)
    assert.Equal(t, "required", result)
}

func TestIsHiddenParam(t *testing.T) {
    result := isHiddenParam("test")
    assert.False(t, result)
    result = isHiddenParam("X-Auth-Token")
    assert.True(t, result)
    result = isHiddenParam("authorization")
    assert.True(t, result)
}

func TestAssociationService(t *testing.T) {
    InnerRequestFlag = true
    meta.SetDefaultPath()
    serviceCmd := []string{
        "hcloud",
        "ecs",
        "List",
    }
    AssociationService(serviceCmd, "ecs", "List")

    serviceCmd = []string{
        "hcloud",
        "ecss",
        "help",
    }
    AssociationService(serviceCmd, "ecss", "help")
    assert.True(t, true)
}

func TestGetMinValue(t *testing.T) {
    result := getMinValue(1, 2)
    assert.Equal(t, 1, result)

    result = getMinValue(2, 1)
    assert.Equal(t, 1, result)

    result = getMinValue(2, 2)
    assert.Equal(t, 2, result)
}

func TestMetaCmdHelp(t *testing.T) {
    MetaCmdHelp()
    assert.True(t, true)
}

func TestWriteLocalCache(t *testing.T) {
    InnerRequestFlag = true
    meta.SetDefaultPath()
    fileName := meta.GetMetadataPath() + meta.ServiceListFile
    servicesFromRemote, globalService, err := getServicesFromRemote()
    assert.Nil(t, err)
    writeLocalCache(fileName, meta.FC_HELP, servicesFromRemote, globalService)

}

func TestGetServiceOperations(t *testing.T) {
    InnerRequestFlag = true
    meta.SetDefaultPath()
    service := "ECS"
    result, _, err := getServiceOperations(service)
    assert.NotNil(t, result)
    assert.Nil(t, err)
}

func TestGetApiDetailFromRemote(t *testing.T) {
    InnerRequestFlag = true
    meta.SetDefaultPath()
    services, _, _, err := getAllService()
    assert.NotNil(t, services)
    assert.Nil(t, err)

    operations, _, err := getServiceOperations(services[0])
    assert.NotNil(t, operations)
    assert.Nil(t, err)
    var serviceApi string
    for apiName, version := range operations.ApiList {
        if len(version) == 0 {
            serviceApi = apiName
        } else {
            serviceApi = apiName + refSeparator + version[0]
        }
        break
    }
    regionList, err := GetApiRegionList(services[0], serviceApi, operations.IsMultiple)
    assert.Nil(t, err)
    region := regionList.RegionList[0]

    apiDef, err := getProductTemplate(services[0], serviceApi, region, operations.IsMultiple)
    assert.NotNil(t, apiDef)
    assert.Nil(t, err)

    helpCmd := []string{hCloud, services[0], serviceApi, paramHelp}
    processServiceCommand(helpCmd)

}

func TestGetOperationsFromRemote(t *testing.T) {
    InnerRequestFlag = true
    meta.SetDefaultPath()
    remoteServices, _, err := getServicesFromRemote()
    assert.NotNil(t, remoteServices)
    assert.Nil(t, err)
    operations, err := getOperationsFromRemote(remoteServices[0])
    assert.Nil(t, err)
    assert.True(t, len(operations.ApiList) > 0)
}

func TestGetAllService(t *testing.T) {
    InnerRequestFlag = true
    meta.SetDefaultPath()
    services, _, _, err := getAllService()
    assert.NotNil(t, services)
    assert.Nil(t, err)
}

func TestGetProductTemplate(t *testing.T) {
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
    regionList, err := GetApiRegionList(services[0], api, operations.IsMultiple)
    assert.Nil(t, err)
    region := regionList.RegionList[0]

    contain, err := getProductTemplate(services[0], api, region, operations.IsMultiple)
    assert.Nil(t, err)
    assert.NotNil(t, contain)
}

func TestSetFormatLang(t *testing.T) {
    result := setFormatLang("cn")
    assert.Equal(t, "zh-cn", result)
    result = setFormatLang("en")
    assert.Equal(t, "en-us", result)
}

func TestUserParamSliceLess(t *testing.T) {
    paramCmd := []string{
        "--mapping.rules.1.local.1.user.name=LocalUser",
        "--mapping.rules.1.local.2.user.name=LocalUser",
        "--mapping.rules.1.remote.1.type=orgPersonType",
        "--test.rules.1.local.3.user.name=LocalUser",
        "--21.rules.1.local.5.user.name=LocalUser",
        "--22.rules.1.local1.4.user.name=LocalUser",
        "--mapping1.rules.1.local.7.user.name=LocalUser",
        "--mapping.rules.1.remote.8.user.name=LocalUser",
        "--mapping.rules.2.local.6.user.name=LocalUser",
        "--mapping.rules.1.local.14.user.name=LocalUser",
        "--mapping.rules.3.local.12.user.1=LocalUser",
        "--mapping.rules.3.local.12.user.1.1=LocalUser",
        "--mapping.rules.3.local.12.user.22=LocalUser",
    }

    expected := []string{
        "--21.rules.1.local.5.user.name=LocalUser",
        "--22.rules.1.local1.4.user.name=LocalUser",
        "--mapping.rules.1.local.1.user.name=LocalUser",
        "--mapping.rules.1.local.2.user.name=LocalUser",
        "--mapping.rules.1.local.14.user.name=LocalUser",
        "--mapping.rules.1.remote.1.type=orgPersonType",
        "--mapping.rules.1.remote.8.user.name=LocalUser",
        "--mapping.rules.2.local.6.user.name=LocalUser",
        "--mapping.rules.3.local.12.user.1=LocalUser",
        "--mapping.rules.3.local.12.user.1.1=LocalUser",
        "--mapping.rules.3.local.12.user.22=LocalUser",
        "--mapping1.rules.1.local.7.user.name=LocalUser",
        "--test.rules.1.local.3.user.name=LocalUser"}

    UserParamCmd := UserParamSlice(paramCmd)

    result := UserParamCmd.Len()
    assert.Equal(t, 13, result)

    flag := UserParamCmd.Less(2, 3)
    assert.True(t, flag)

    sort.Sort(UserParamCmd)

    assert.Equal(t, expected, paramCmd)
}
