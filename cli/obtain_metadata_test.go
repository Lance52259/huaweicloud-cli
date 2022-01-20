// Copyright (c) Huawei Technologies Co., Ltd. 2021-2022. All rights reserved.
package cli

import (
    "github.com/stretchr/testify/assert"
    "hwcloudcli/config"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "testing"
)

func buildCommandForTest() *Command {
    profile := &config.Profile{AccessKeyId: "testak", SecretAccessKey: "testsk", Region: "cn-north-7"}
    return &Command{customProfile: profile}
}
func TestGetAllService(t *testing.T) {
    SetInnerFlag()
    assert.Nil(t, meta.SetDefaultPath())
    services, _, err := getAllService(false)
    assert.NotNil(t, services)
    assert.Nil(t, err)
}

func TestGetServiceOperations(t *testing.T) {
    SetInnerFlag()
    assert.Nil(t, meta.SetDefaultPath())
    testCommand := buildCommandForTest()
    testCommand.service = "HWCloudCliTest"
    result, _, err := getServiceOperations(testCommand)
    assert.NotNil(t, result)
    assert.Nil(t, err)
}

func TestGetApiDetailFromRemote(t *testing.T) {
    SetInnerFlag()
    url := "https://apiexplorer.cn-north-7.myhuaweicloud.com/v3/apis/detail"
    command := &Command{service: "HWCloudCliTest", operation: "ApiexplorerAuthFalse/v1", isMultiple: true}
    result, err := getApiDetailFromRemote(command, url, []string{"ApiexplorerAuthFalse", "v1"}, &meta.UserParamValue{Value: util.NullString, HasParsed: true})
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.Len(t, result.Params, 4)
    assert.Equal(t, "x-apiexplorer-auth=false 无需鉴权", result.Description)
    assert.Equal(t, ":8443/HWCloudCliTest/v1/usg/acs/auth/account", result.Request.Path)
    assert.Equal(t, "hwcloudclitest.br-iaas-odin1.huaweicloud.com", result.Request.Host)
}

func TestGetProductTemplate(t *testing.T) {
    SetInnerFlag()
    assert.Nil(t, meta.SetDefaultPath())
    command := &Command{service: "HWCloudCliTest", operation: "CreateDCSInstance/v1", isAutoComplete: false}
    operations, _, err := getServiceOperations(command)
    assert.Nil(t, err)
    regionList, _, err := getApiRegionList(command)
    assert.Nil(t, err)
    region := &meta.UserParamValue{Value: regionList.RegionList[0], HasParsed: true}
    command.isMultiple = operations.IsMultiple
    command.definition, err = getProductTemplate(command, region)
    assert.Nil(t, err)
    assert.NotNil(t, command.definition)
}

func TestGetOperationsFromRemote(t *testing.T) {
    SetInnerFlag()
    assert.Nil(t, meta.SetDefaultPath())
    testCommand := buildCommandForTest()
    testCommand.service = "HWCloudCliTest"
    operations, err := getOperationsFromRemote(testCommand, config.ApiListUrl)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.True(t, len(operations.ApiList) > 0)
}

func TestGetApiRegionList(t *testing.T) {
    SetInnerFlag()
    assert.Nil(t, meta.SetDefaultPath())
    command := &Command{service: "HWCloudCliTest", operation: "importapiintoapigroup/v1", isAutoComplete: false}
    operations, _, err := getServiceOperations(command)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    standardOperation, _, opeErr := apiContainParamIgnoreCase(command.operation, operations)
    assert.Nil(t, opeErr)
    if opeErr != nil {
        return
    }
    assert.True(t, standardOperation != util.NullString)
    if standardOperation == util.NullString {
        return
    }
    command.operation = standardOperation
    contain, _, err := getApiRegionList(command)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.NotNil(t, contain)
}

func TestGetApiRegionListFromRemote(t *testing.T) {
    SetInnerFlag()
    requestUrl := "https://apiexplorer.cn-north-7.myhuaweicloud.com/v4/regions"
    operation := []string{"ApiexplorerAuthFalse", "v1"}
    testCommand := buildCommandForTest()
    testCommand.service = "HWCloudCliTest"
    regionList, err := getApiRegionListFromRemote(testCommand, requestUrl, operation)
    assert.Nil(t, err)
    assert.Contains(t, regionList.RegionList, "br-iaas-odin1")
}
