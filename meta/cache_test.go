// Copyright (c) Huawei Technologies Co., Ltd. 2020-2022. All rights reserved.
package meta

import (
    "github.com/c-bata/go-prompt"
    "github.com/stretchr/testify/assert"
    "hwcloudcli/util"
    "io/ioutil"
    "testing"
)

var (
    operation = OperationList{
        UpdateTime: 158,
        IsMultiple: true,
        ApiList: map[string]OperationDefinition{
            "createamberservers": {
                Name:     "CreateAmberServers",
                Versions: []string{"v3", "v2", "v1"},
                Suggests: map[string]string{"v1": "v1 desc", "v2": "v2 desc", "v3": "v3 desc"},
            },
        },
    }
    endpointsTemp = EndpointList{
        Service:    "test",
        UpdateTime: 158,
        GroupList:  []EndpointDefinition{{Region: "aa", GroupId: "xx", Endpoint: "aa.xx.com"}, {Region: "bb", GroupId: "xxx", Endpoint: "bb.xxx.com"}},
    }
)

func TestNewFileCache(t *testing.T) {
    fcData := &ServiceList{}
    fCache := NewFileCache(ServiceCacheType, ServiceListFile, fcData, false)
    assert.Equal(t, ServiceCacheType, fCache.FcType)
    assert.Equal(t, ServiceListFile, fCache.filename)
    assert.Equal(t, fcData, fCache.Data)
    assert.False(t, fCache.LoadFlag)
}

func TestFileCacheLoad(t *testing.T) {
    service := ServiceList{
        Description: "huawei cloud cli support open service",
        UpdateTime:  158,
        Items: []ServiceDefinition{
            {Service: prompt.Suggest{Text: "HWCloudCliTest"}, Category: "Test", IsGlobal: false},
            {Service: prompt.Suggest{Text: "VPC"}, Category: "网络", IsGlobal: false},
            {Service: prompt.Suggest{Text: "IAM"}, Category: "管理与部署", IsGlobal: true},
        },
    }

    serviceBytes, err := util.ToDefaultStyleByte(service)
    assert.Nil(t, err)
    if err != nil {
        return
    }

    filePath := "service.json"
    err = ioutil.WriteFile(filePath, serviceBytes, 0600)
    assert.Nil(t, err)
    if err != nil {
        return
    }

    fCache := NewFileCache(ServiceCacheType, filePath, &ServiceList{}, false)
    err = fCache.Load()
    assert.Nil(t, err)

    serviceInfo, ok := fCache.Data.(*ServiceList)
    assert.True(t, ok)
    if !ok {
        util.RemovePath(filePath)
        return
    }
    assert.Equal(t, "HWCloudCliTest", serviceInfo.Items[0].Service.Text)
    assert.False(t, serviceInfo.Items[0].IsGlobal)
    assert.Equal(t, "Test", serviceInfo.Items[0].Category)
    assert.True(t, serviceInfo.Items[2].IsGlobal)
    assert.True(t, fCache.IsExpired())
    fCache.Write()

    err = fCache.Load()
    assert.Nil(t, err)

    newServiceInfo, ok := fCache.Data.(*ServiceList)
    assert.True(t, ok)
    if ok {
        assert.Equal(t, "HWCloudCliTest", newServiceInfo.Items[0].Service.Text)
        assert.False(t, newServiceInfo.Items[0].IsGlobal)
        assert.Equal(t, "Test", newServiceInfo.Items[0].Category)
        assert.True(t, newServiceInfo.Items[2].IsGlobal)
        assert.False(t, fCache.IsExpired())
    }
    util.RemovePath(filePath)
}

func TestFileCacheUpdateTime(t *testing.T) {
    operation := OperationList{
        UpdateTime: 158,
        ApiList: map[string]OperationDefinition{
            "createamberservers": {
                Name:     "CreateAmberServers",
                Versions: []string{"v3", "v2", "v1"},
                Suggests: map[string]string{"v1": "v1 desc", "v2": "v2 desc", "v3": "v3 desc"},
            }}}

    operationBytes, err := util.ToDefaultStyleByte(operation)
    assert.Nil(t, err)
    if err != nil {
        return
    }

    filePath := "operation.json"
    err = ioutil.WriteFile(filePath, operationBytes, 0600)
    assert.Nil(t, err)
    if err != nil {
        return
    }

    fcData := &OperationList{}
    fCache := NewFileCache(OperationCacheType, filePath, fcData, false)
    err = fCache.Load()
    assert.Nil(t, err)

    operationInfo, ok := fCache.Data.(*OperationList)
    assert.True(t, ok)
    if !ok {
        util.RemovePath(filePath)
        return
    }
    assert.Equal(t, []string{"v3", "v2", "v1"}, operationInfo.ApiList["createamberservers"].Versions)
    assert.True(t, fCache.IsExpired())
    fCache.Write()

    err = fCache.Load()
    assert.Nil(t, err)

    newOperationInfo, ok := fCache.Data.(*OperationList)
    assert.True(t, ok)
    if ok {
        assert.Equal(t, []string{"v3", "v2", "v1"}, newOperationInfo.ApiList["createamberservers"].Versions)
        assert.False(t, fCache.IsExpired())
    }
    util.RemovePath(filePath)
}

func TestFileCacheIsExpired(t *testing.T) {
    endpointsTemp := EndpointList{
        Service:    "test",
        UpdateTime: 158,
        GroupList:  []EndpointDefinition{{Region: "aa", GroupId: "xx", Endpoint: "aa.xx"}, {Region: "bb", GroupId: "xxx", Endpoint: "bb.xxx"}},
    }

    endpointsBytes, err := util.ToDefaultStyleByte(endpointsTemp)
    assert.Nil(t, err)
    if err != nil {
        return
    }

    filePath := "endpoints_cn.json"
    err = ioutil.WriteFile(filePath, endpointsBytes, 0600)
    assert.Nil(t, err)
    if err != nil {
        return
    }

    fCache := NewFileCache(EndpointCacheType, filePath, &EndpointList{}, false)
    err = fCache.Load()
    assert.Nil(t, err)

    endpointInfo, ok := fCache.Data.(*EndpointList)
    assert.True(t, ok)
    if !ok {
        util.RemovePath(filePath)
        return
    }
    assert.Equal(t, endpointsTemp.GroupList, endpointInfo.GroupList)
    assert.True(t, fCache.IsExpired())
    fCache.Write()

    err = fCache.Load()
    assert.Nil(t, err)

    endpointInfo, ok = fCache.Data.(*EndpointList)
    assert.True(t, ok)
    if ok {
        assert.Equal(t, endpointsTemp.GroupList, endpointInfo.GroupList)
        assert.False(t, fCache.IsExpired())
    }
    util.RemovePath(filePath)
}

func TestFileCacheSetCacheData(t *testing.T) {
    apiDef := ApiDefinition{
        Description: "param detail",
        UpdateTime:  158,
    }

    apiDefBytes, err := util.ToDefaultStyleByte(apiDef)
    assert.Nil(t, err)
    if err != nil {
        return
    }

    filePath := "apiDef.json"
    err = ioutil.WriteFile(filePath, apiDefBytes, 0600)
    assert.Nil(t, err)
    if err != nil {
        return
    }

    fCache := NewFileCache(ParamCacheType, filePath, &apiDef, true)
    assert.True(t, fCache.LoadFlag)
    assert.Equal(t, &apiDef, fCache.Data)

    err = fCache.Load()
    assert.Nil(t, err)

    apiDefInfo, ok := fCache.Data.(*ApiDefinition)
    assert.True(t, ok)
    if !ok {
        util.RemovePath(filePath)
        return
    }
    assert.Equal(t, "param detail", apiDefInfo.Description)
    assert.True(t, fCache.IsExpired())
    fCache.Write()

    fCache = NewFileCache(ParamCacheType, filePath, &ApiDefinition{}, false)
    err = fCache.Load()
    assert.Nil(t, err)
    newApiDefInfo, ok := fCache.Data.(*ApiDefinition)
    assert.True(t, ok)
    if ok {
        assert.Equal(t, "param detail", newApiDefInfo.Description)
        assert.False(t, fCache.IsExpired())
    }
    util.RemovePath(filePath)
}

func TestParse_OperationList(t *testing.T) {
    list := OperationList{UpdateTime: 11111111111}
    operationBytes, err := util.ToDefaultStyleByte(operation)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    updateTime, err := list.Parse(operationBytes)
    assert.Nil(t, err)
    assert.Equal(t, list.UpdateTime, updateTime)

    operationErr := `{"UpdateTime":158,"apiList":{"createamberservers":{"Name":"CreateAmberServers","Versions":["v3","v2","v1"]}}}`
    _, err = list.Parse([]byte(operationErr))
    assert.EqualError(t, err, "API metadata format is invalid")

    operationErr = `{"UpdateTime":158}`
    list = OperationList{UpdateTime: 11111111111}
    _, err = list.Parse([]byte(operationErr))
    assert.EqualError(t, err, "no APIs available in the metadata file")
}

func TestParse_EndpointList(t *testing.T) {
    list := EndpointList{UpdateTime: 11111111111}
    endpointsBytes, err := util.ToDefaultStyleByte(endpointsTemp)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    updateTime, err := list.Parse(endpointsBytes)
    assert.Nil(t, err)
    assert.Equal(t, list.UpdateTime, updateTime)

    endpointErr := `{"UpdateTime":158}`
    list = EndpointList{UpdateTime: 11111111111}
    _, err = list.Parse([]byte(endpointErr))
    assert.EqualError(t, err, "no endpoint available in the metadata file")
}
