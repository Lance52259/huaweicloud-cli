package cli

import (
    "github.com/stretchr/testify/assert"
    "hwcloudcli/config"
    "hwcloudcli/meta"
    "sort"
    "testing"
)

func TestIsHelp(t *testing.T) {

    meta.SetDefaultPath()
    serviceCmd := []string{
        "hcloud",
        "HWCloudCliTest",
        "AddResource",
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
        "HWCloudCliTest",
        "CreateDCSInstance/v1",
        "--project_id=06057688bxxxxxxxxxxfc01fb35c740d",
        "--mountain=HuaShan",
        "--cli-region=br-iaas-odin1",
        "--marker=dea077a2-2454-4830-96b8-4bcf29bbc04f",
        "--capacity=1",
        "--cli-access-key=TESTACCESSKEYIDNUM01",
        "--cli-secret-key=TESTsecretKEYIDNUM01TESTsecretKEYIDNUM01",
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
        "HWCloudCliTest",
        "Add",
    }
    AssociationService(serviceCmd, "HWCloudCliTest", "Add")

    serviceCmd = []string{
        "hcloud",
        "HWCloudCliTest",
        "help",
    }
    AssociationService(serviceCmd, "HWCloudCliTest", "help")

    serviceCmd = []string{
        "hcloud",
        "HWCloudCliTests",
        "help",
    }
    AssociationService(serviceCmd, "HWCloudCliTests", "help")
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
    servicesFromRemote, globalService, err := getServicesFromRemote(config.ServicesUrl)
    assert.Nil(t, err)
    writeLocalCache(fileName, meta.ServiceCacheType, servicesFromRemote, globalService)

}

func TestGetServiceOperations(t *testing.T) {
    InnerRequestFlag = true
    meta.SetDefaultPath()
    service := "HWCloudCliTest"
    result, _, err := getServiceOperations(service)
    assert.NotNil(t, result)
    assert.Nil(t, err)
}

func TestGetApiDetailFromRemote(t *testing.T) {
    InnerRequestFlag = true
    meta.SetDefaultPath()

    operations, _, err := getServiceOperations("HWCloudCliTest")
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
    regionList, err := GetApiRegionList("HWCloudCliTest", serviceApi, operations.IsMultiple)
    assert.Nil(t, err)
    region := regionList.RegionList[0]

    apiDef, err := getProductTemplate("HWCloudCliTest", serviceApi, region, operations.IsMultiple)
    assert.NotNil(t, apiDef)
    assert.Nil(t, err)

    helpCmd := []string{hCloud, "HWCloudCliTest", serviceApi, paramHelp}
    processServiceCommand(helpCmd)

}

func TestGetOperationsFromRemote(t *testing.T) {
    InnerRequestFlag = true
    meta.SetDefaultPath()
    operations, err := getOperationsFromRemote("HWCloudCliTest", config.ApiListUrl)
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
    operations, _, err := getServiceOperations("HWCloudCliTest")
    assert.Nil(t, err)
    regionList, err := GetApiRegionList("HWCloudCliTest", "CreateDCSInstance/v1", operations.IsMultiple)
    assert.Nil(t, err)
    region := regionList.RegionList[0]

    contain, err := getProductTemplate("HWCloudCliTest", "CreateDCSInstance/v1", region, operations.IsMultiple)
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
