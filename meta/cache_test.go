// Copyright (c) Huawei Technologies Co., Ltd. 2020-2020. All rights reserved.
package meta

import (
    "encoding/json"
    "github.com/stretchr/testify/assert"
    "hwcloudcli/util"
    "io/ioutil"
    "os"
    "testing"
)

func TestNewFileCache(t *testing.T) {
    filePath := "service.json"
    fcType := ServiceCacheType
    fcData := &ServiceList{}
    fCache := NewFileCache(fcType, filePath, fcData, false)
    assert.Equal(t, ServiceCacheType, fCache.FcType)
    assert.Equal(t, filePath, fCache.filename)
    assert.Equal(t, fcData, fCache.Data)
    assert.False(t, fCache.LoadFlag)
    _ = os.Remove(filePath)
}

func TestFileCacheLoad(t *testing.T) {
    EnvType = BetaEnvironment
    SetMetaExpireTime()
    service := ServiceList{
        Description: "huawei cloud cli support open service",
        UpdateTime:  158,
        Items:       []string{"aom", "HWCloudCliTest", "evs"},
    }

    serviceBytes, err := json.MarshalIndent(service, util.NullString, util.Tabs)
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
    fcData := &ServiceList{}
    fCache := NewFileCache(fcType, filePath, fcData, false)
    err = fCache.Load()
    assert.Nil(t, err)

    serviceInfo, ok := fCache.Data.(*ServiceList)
    if !ok {
        _ = os.Remove(filePath)
        return
    }
    assert.Equal(t, "aom", serviceInfo.Items[0])
    assert.True(t, fCache.IsExpired())
    err = fCache.Write()
    assert.Nil(t, err)

    err = fCache.Load()
    assert.Nil(t, err)

    newServiceInfo, ok := fCache.Data.(*ServiceList)
    if ok {
        assert.Equal(t, "aom", newServiceInfo.Items[0])
        assert.False(t, fCache.IsExpired())
    }
    _ = os.Remove(filePath)
}

func TestFileCacheUpdateTime(t *testing.T) {
    EnvType = BetaEnvironment
    SetMetaExpireTime()
    operation := OperationList{
        Description: "huawei cloud cli support open service",
        UpdateTime:  158,
        IsMultiple:  false,
        ApiList:     map[string][]string{"CreateAmberServers": {"v1", "v2"}},
    }

    operationBytes, err := json.MarshalIndent(operation, util.NullString, util.Tabs)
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
    fcData := &OperationList{}
    fCache := NewFileCache(fcType, filePath, fcData, false)
    err = fCache.Load()
    assert.Nil(t, err)

    operationInfo, ok := fCache.Data.(*OperationList)
    if !ok {
        _ = os.Remove(filePath)
        return
    }
    assert.Equal(t, []string{"v1", "v2"}, operationInfo.ApiList["CreateAmberServers"])
    assert.True(t, fCache.IsExpired())
    err = fCache.Write()
    assert.Nil(t, err)

    err = fCache.Load()
    assert.Nil(t, err)

    newOperationInfo, ok := fCache.Data.(*OperationList)
    if ok {
        assert.Equal(t, []string{"v1", "v2"}, newOperationInfo.ApiList["CreateAmberServers"])
        assert.False(t, fCache.IsExpired())
    }
    _ = os.Remove(filePath)
}

func TestFileCacheIsExpired(t *testing.T) {
    EnvType = BetaEnvironment
    SetMetaExpireTime()
    regionTemp := ApiRegionList{
        Service:    "HWCloudCliTest",
        UpdateTime: 158,
        ApiName:    "CustomizedBody",
        RegionList: []string{"region01", "region02"},
    }

    regionBytes, err := json.MarshalIndent(regionTemp, util.NullString, util.Tabs)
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
    fcData := &ApiRegionList{}
    fCache := NewFileCache(fcType, filePath, fcData, false)

    err = fCache.Load()
    assert.Nil(t, err)

    regionInfo, ok := fCache.Data.(*ApiRegionList)
    if !ok {
        _ = os.Remove(filePath)
        return
    }
    assert.Equal(t, []string{"region01", "region02"}, regionInfo.RegionList)
    assert.True(t, fCache.IsExpired())
    err = fCache.Write()
    assert.Nil(t, err)

    err = fCache.Load()
    assert.Nil(t, err)

    newRegionInfo, ok := fCache.Data.(*ApiRegionList)
    if ok {
        assert.Equal(t, []string{"region01", "region02"}, newRegionInfo.RegionList)
        assert.False(t, fCache.IsExpired())
    }
    _ = os.Remove(filePath)
}

func TestFileCacheSetCacheData(t *testing.T) {
    EnvType = BetaEnvironment
    SetMetaExpireTime()
    apiDef := ApiDefinition{
        Description: "param detail",
        UpdateTime:  158,
    }

    apiDefBytes, err := json.MarshalIndent(apiDef, util.NullString, util.Tabs)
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
    fCache := NewFileCache(fcType, filePath, &apiDef, true)
    assert.True(t, fCache.LoadFlag)
    assert.Equal(t, &apiDef, fCache.Data)

    err = fCache.Load()
    assert.Nil(t, err)

    apiDefInfo, ok := fCache.Data.(*ApiDefinition)
    if !ok {
        _ = os.Remove(filePath)
        return
    }
    assert.Equal(t, "param detail", apiDefInfo.Description)
    assert.True(t, fCache.IsExpired())
    err = fCache.Write()
    assert.Nil(t, err)

    fCache = NewFileCache(fcType, filePath, &ApiDefinition{}, false)
    err = fCache.Load()
    assert.Nil(t, err)
    newApiDefInfo, ok := fCache.Data.(*ApiDefinition)
    if ok {
        assert.Equal(t, "param detail", newApiDefInfo.Description)
        assert.False(t, fCache.IsExpired())
    }
    _ = os.Remove(filePath)
}
