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
    fcType := FC_HELP
    fCache := NewFileCache(fcType, filePath)
    assert.Equal(t, FC_HELP, fCache.FcType)
    assert.Equal(t, filePath, fCache.filename)
}

func TestLoadFCache(t *testing.T) {

    EnvType = "beta"
    SetMetaExpireTime()
    service := ItemList{
        Description: "huawei cloud cli support open service",
        UpdateTime:  158,
        Items:       []string{"aom", "ecs", "evs"},
    }

    serviceBytes, err := json.MarshalIndent(service, "", "\t")
    assert.Nil(t, err)

    filePath := "service.json"
    err = ioutil.WriteFile(filePath, serviceBytes, 0600)
    assert.Nil(t, err)

    fcType := FC_HELP
    fCache := NewFileCache(fcType, filePath)

    err = fCache.load()
    assert.Nil(t, err)

    helpInfo := fCache.Data.(*ItemList)
    assert.Equal(t, "aom", helpInfo.Items[0])
    assert.Equal(t, true, fCache.IsExpired())

    err = fCache.UpdateTime()
    assert.Nil(t, err)

    err = fCache.load()
    assert.Nil(t, err)

    newHelpInfo := fCache.Data.(*ItemList)
    assert.Equal(t, "aom", newHelpInfo.Items[0])
    assert.Equal(t, false, fCache.IsExpired())

    _ = os.Remove(filePath)
}

func TestLoadEndpointCache(t *testing.T) {

    EnvType = "beta"
    SetMetaExpireTime()
    iamHost := ServiceEndpointInfo{
        Service: "iam",
        GroupInfo: []ServiceGroupInfo{
            {
                Region:   "cn-north-1",
                GroupId:  "123",
                Endpoint: "iam.cn-north-1.myhuaweicloud.com",
            },
            {
                Region:   "cn-north-2",
                GroupId:  "456",
                Endpoint: "iam.cn-north-2.myhuaweicloud.com",
            },
        },
        UpdateTime: 0,
    }

    hostBytes, err := json.MarshalIndent(iamHost, "", "\t")
    assert.Nil(t, err)

    filePath := "host.json"
    err = ioutil.WriteFile(filePath, hostBytes, 0600)
    assert.Nil(t, err)

    fcType := FC_HOST
    fCache := NewFileCache(fcType, filePath)

    err = fCache.load()
    assert.Nil(t, err)

    HostInfo := fCache.Data.(*ServiceEndpointInfo)
    assert.Equal(t, "iam", HostInfo.Service)
    assert.Equal(t, true, fCache.IsExpired())

    err = fCache.UpdateTime()
    assert.Nil(t, err)
    err = fCache.load()
    assert.Nil(t, err)

    newHostInfo := fCache.Data.(*ServiceEndpointInfo)
    assert.Equal(t, "iam", newHostInfo.Service)
    assert.Equal(t, false, fCache.IsExpired())

    _ = os.Remove(filePath)
}

func TestGetEndpointCache(t *testing.T) {

    SetDefaultPath()
    _, err := GetEndpointCache("test")
    assert.NotNil(t, err)
}

func TestGetTemplateCache(t *testing.T) {

    SetDefaultPath()
    ClearMeta()
    apiFile := GetFullFileName("ecs", "CreateServers"+".yaml")
    _, err := GetTemplateCache(apiFile, FC_API)
    assert.NotNil(t, err)

    fileName := GetFullFileName("ecs", ApiListFile)
    _, err = GetTemplateCache(fileName, FC_HELP)
    assert.NotNil(t, err)
}
