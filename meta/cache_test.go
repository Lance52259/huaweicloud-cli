/*
Copyright (c) Huawei Technologies Co., Ltd. 2020-2020. All rights reserved.
*/
package meta

import (
    "encoding/json"
    "github.com/stretchr/testify/assert"
    "io/ioutil"
    "os"
    "testing"
)

func TestNewFileCache(t *testing.T) {

    filePath := "service.json"
    fcType := ServiceCacheType
    fCache := NewFileCache(fcType, filePath)
    assert.Equal(t, ServiceCacheType, fCache.FcType)
    assert.Equal(t, filePath, fCache.filename)
    _ = os.Remove(filePath)
}

func TestFileCacheLoad(t *testing.T) {
    EnvType = "beta"
    SetMetaExpireTime()
    service := ServiceList{
        Description: "huawei cloud cli support open service",
        UpdateTime:  158,
        Items:       []string{"aom", "HWCloudCliTest", "evs"},
    }

    serviceBytes, err := json.MarshalIndent(service, "", "\t")
    if err != nil {
        return
    }
    assert.Nil(t, err)

    filePath := "service.json"
    err = ioutil.WriteFile(filePath, serviceBytes, 0600)
    if err != nil {
        return
    }
    assert.Nil(t, err)

    fcType := ServiceCacheType
    fCache := NewFileCache(fcType, filePath)

    err = fCache.load()
    assert.Nil(t, err)

    serviceInfo, ok := fCache.Data.(*ServiceList)
    if !ok {
        _ = os.Remove(filePath)
        return
    }
    assert.Equal(t, "aom", serviceInfo.Items[0])
    assert.True(t, fCache.IsExpired())
    err = fCache.UpdateTime()
    assert.Nil(t, err)

    err = fCache.load()
    assert.Nil(t, err)

    newServiceInfo, ok := fCache.Data.(*ServiceList)
    if ok {
        assert.Equal(t, "aom", newServiceInfo.Items[0])
        assert.False(t, fCache.IsExpired())
    }
    _ = os.Remove(filePath)
}

func TestFileCacheUpdateTime(t *testing.T) {
    EnvType = "beta"
    SetMetaExpireTime()
    operation := OperationList{
        Description: "huawei cloud cli support open service",
        UpdateTime:  158,
        IsMultiple:  false,
        ApiList:     map[string][]string{"CreateAmberServers": {"v1", "v2"}},
    }

    operationBytes, err := json.MarshalIndent(operation, "", "\t")
    if err != nil {
        return
    }
    assert.Nil(t, err)

    filePath := "operation.json"
    err = ioutil.WriteFile(filePath, operationBytes, 0600)
    if err != nil {
        return
    }
    assert.Nil(t, err)

    fcType := OperationCacheType
    fCache := NewFileCache(fcType, filePath)

    err = fCache.load()
    assert.Nil(t, err)

    operationInfo, ok := fCache.Data.(*OperationList)
    if !ok {
        _ = os.Remove(filePath)
        return
    }
    assert.Equal(t, []string{"v1", "v2"}, operationInfo.ApiList["CreateAmberServers"])
    assert.True(t, fCache.IsExpired())
    err = fCache.UpdateTime()
    assert.Nil(t, err)

    err = fCache.load()
    assert.Nil(t, err)

    newOperationInfo, ok := fCache.Data.(*OperationList)
    if ok {
        assert.Equal(t, []string{"v1", "v2"}, newOperationInfo.ApiList["CreateAmberServers"])
        assert.False(t, fCache.IsExpired())
    }
    _ = os.Remove(filePath)
}

func TestFileCacheIsExpired(t *testing.T) {
    EnvType = "beta"
    SetMetaExpireTime()
    regionTemp := ApiRegionList{
        Service:    "HWCloudCliTest",
        UpdateTime: 158,
        ApiName:    "CustomizedBody",
        RegionList: []string{"region01", "region02"},
    }

    regionBytes, err := json.MarshalIndent(regionTemp, "", "\t")
    if err != nil {
        return
    }
    assert.Nil(t, err)

    filePath := "regionList.json"
    err = ioutil.WriteFile(filePath, regionBytes, 0600)
    if err != nil {
        return
    }
    assert.Nil(t, err)

    fcType := RegionCacheType
    fCache := NewFileCache(fcType, filePath)

    err = fCache.load()
    assert.Nil(t, err)

    regionInfo, ok := fCache.Data.(*ApiRegionList)
    if !ok {
        _ = os.Remove(filePath)
        return
    }
    assert.Equal(t, []string{"region01", "region02"}, regionInfo.RegionList)
    assert.True(t, fCache.IsExpired())
    err = fCache.UpdateTime()
    assert.Nil(t, err)

    err = fCache.load()
    assert.Nil(t, err)

    newRegionInfo, ok := fCache.Data.(*ApiRegionList)
    if ok {
        assert.Equal(t, []string{"region01", "region02"}, newRegionInfo.RegionList)
        assert.False(t, fCache.IsExpired())
    }
    _ = os.Remove(filePath)
}

func TestFileCacheSetCacheData(t *testing.T) {
    EnvType = "beta"
    SetMetaExpireTime()
    apiDef := ApiDefinition{
        Description: "param detail",
        UpdateTime:  158,
    }

    apiDefBytes, err := json.MarshalIndent(apiDef, "", "\t")
    if err != nil {
        return
    }
    assert.Nil(t, err)

    filePath := "apiDef.json"
    err = ioutil.WriteFile(filePath, apiDefBytes, 0600)
    if err != nil {
        return
    }
    assert.Nil(t, err)

    fcType := ParamCacheType
    fCache := NewFileCache(fcType, filePath)

    err = fCache.load()
    assert.Nil(t, err)

    apiDefInfo, ok := fCache.Data.(*ApiDefinition)
    if !ok {
        _ = os.Remove(filePath)
        return
    }
    assert.Equal(t, "param detail", apiDefInfo.Description)
    assert.True(t, fCache.IsExpired())
    err = fCache.UpdateTime()
    assert.Nil(t, err)

    fCache.SetCacheData(&apiDef)
    assert.True(t, fCache.LoadFlag)
    assert.Equal(t, &apiDef, fCache.Data)

    err = fCache.load()
    assert.Nil(t, err)

    newApiDefInfo, ok := fCache.Data.(*ApiDefinition)
    if ok {
        assert.Equal(t, "param detail", newApiDefInfo.Description)
        assert.False(t, fCache.IsExpired())
    }
    _ = os.Remove(filePath)
}

func TestGetTemplateCache(t *testing.T) {
    SetDefaultPath()
    ClearMeta()
    apiFile := GetFullFileName("HWCloudCliTest", "CreateServers"+".yaml")
    _, err := GetTemplateCache(apiFile, ParamCacheType)
    assert.NotNil(t, err)

    fileName := GetFullFileName("HWCloudCliTest", ApiListFile)
    _, err = GetTemplateCache(fileName, ServiceCacheType)
    assert.NotNil(t, err)
}
