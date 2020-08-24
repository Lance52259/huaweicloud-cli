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
}

func TestIsHelpTrue(t *testing.T) {

    meta.SetDefaultPath()
    serviceCmd := []string{
        "hcloud",
        "--help",
    }
    isHelp := IsHelp(serviceCmd)
    assert.True(t, isHelp)
}

func TestIsHelpFalse(t *testing.T) {

    meta.SetDefaultPath()
    serviceCmd := []string{
        "hcloud",
    }
    isHelp := IsHelp(serviceCmd)
    assert.False(t, isHelp)
}

func TestOptionHelp(t *testing.T) {

    optionHelp()
    assert.True(t, true)
}

func TestSystemHelp(t *testing.T) {

    SystemHelp(true)
    SystemHelp(false)
    assert.True(t, true)

}

func TestServiceSupport(t *testing.T) {
    InnerRequestFlag = true
    serviceSupport()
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

func TestAssociationService(t *testing.T) {
    InnerRequestFlag = true
    meta.SetDefaultPath()
    AssociationService("ecs", "List")
}

func TestAssociationServiceIsValidInput(t *testing.T) {
    InnerRequestFlag = true
    meta.SetDefaultPath()
    AssociationService("ecss", "help")
}

func TestGetAllService(t *testing.T) {
    InnerRequestFlag = true
    meta.SetDefaultPath()
    services, _, _, err := getAllService()
    assert.NotNil(t, services)
    assert.Nil(t, err)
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

func TestWriteLocalCache(t *testing.T) {
    InnerRequestFlag = true
    meta.SetDefaultPath()
    fileName := meta.GetMetadataPath() + meta.ServiceListFile
    servicesFromRemote, globalService, err := getServicesFromRemote()
    assert.Nil(t, err)
    writeLocalCache(fileName, meta.FC_HELP, servicesFromRemote, globalService)

}
