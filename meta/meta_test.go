// Copyright (c) Huawei Technologies Co., Ltd. 2020-2022. All rights reserved.
package meta

import (
    "fmt"
    "github.com/stretchr/testify/assert"
    "hwcloudcli/util"
    "io/ioutil"
    "math"
    "os"
    "path/filepath"
    "testing"
)

func TestSetDefaultPath(t *testing.T) {
    err := SetDefaultPath()
    assert.Nil(t, err)
    assert.Contains(t, GetLogPath(), filepath.Join(util.Separator+util.CliShortName, "log"))
    assert.Contains(t, GetTemplateMetaPath(), filepath.Join(util.Separator+util.CliShortName, "metaRepo", "template"))
}

func TestClearMeta(t *testing.T) {
    err := SetDefaultPath()
    assert.Nil(t, err)
    ClearMeta()
    assert.True(t, true)
}

func TestSetMetaExpireTime(t *testing.T) {
    Environment = InternationalEnvironment
    SetMetaExpireTime()
    for key := range cliDataExpireTime {
        if key == ParamCacheType {
            assert.Equal(t, int64(math.MaxInt64), cliDataExpireTime[key])
        } else {
            assert.Equal(t, int64(60*60*24), cliDataExpireTime[key])
        }
    }

    Environment = BetaEnvironment
    for key := range cliDataExpireTime {
        cliDataExpireTime[key] = 60
    }
}

func TestSetCliName(t *testing.T) {
    Environment = G42GammaEnvironment
    SetCliName()
    assert.Equal(t, "g42", util.CliShortName)
    assert.Equal(t, "G42Cloud CLI", util.CliName)
    Environment = BetaEnvironment
    SetCliName()
    assert.Equal(t, "hcloud", util.CliShortName)
    assert.Equal(t, "KooCLI", util.CliName)
}

func TestRemoveTemplate(t *testing.T) {
    err := SetDefaultPath()
    assert.Nil(t, err)
    result := removeTemplate()
    assert.True(t, result)
}

func TestRemoveServiceTemplate(t *testing.T) {
    err := SetDefaultPath()
    assert.Nil(t, err)
    templatePath, err := ioutil.ReadDir(GetTemplateMetaPath())
    if err == nil && len(templatePath) > 0 {
        serviceDir := templatePath[0]
        servicePath, err := ioutil.ReadDir(filepath.Join(GetTemplateMetaPath(), serviceDir.Name()))
        if err == nil {
            apiPath := GetServicePath(serviceDir.Name())
            template := removeServiceTemplate(servicePath, apiPath)
            assert.True(t, template)
        }
    }
}

func TestRemoveDirIfEmpty(t *testing.T) {
    err := SetDefaultPath()
    assert.Nil(t, err)
    if err != nil {
        return
    }
    testPath := filepath.Join(RootPath, "test")
    util.RemovePath(testPath)
    err = util.MakeDirIfNotExist(testPath)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    filePath := filepath.Join(testPath, "test.txt")
    err = ioutil.WriteFile(filePath, []byte("test.txt"), 0600)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    removeDirIfEmpty(testPath)
    _, err = os.Stat(testPath)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    util.RemovePath(filePath)
    removeDirIfEmpty(testPath)
    _, err = os.Stat(testPath)
    assert.NotNil(t, err)
    if err != nil {
        assert.True(t, os.IsNotExist(err))
    }
}

func TestRefreshLocalCache(t *testing.T) {
    err := SetDefaultPath()
    assert.Nil(t, err)
    if err != nil {
        return
    }
    endpoints := &EndpointList{Service: "test", GroupList: []EndpointDefinition{{Region: "aa", GroupId: "xx", Endpoint: "test"}}}
    operations := &OperationList{ApiList: map[string]OperationDefinition{"aa": {Name: "AA", Versions: []string{"v2"}}}}
    dates := []CliData{operations, endpoints}
    var fileName string
    tempLang := util.RequestHeaderLang
    util.RequestHeaderLang = util.RequestHeaderCn
    for index, cacheType := range []CacheType{OperationCacheType, EndpointCacheType} {
        RefreshLocalCache("test", cacheType, dates[index])
        if index == 0 {
            apiListName := ApiListCnFile
            fileName = GetFullFileName("test", apiListName)
        } else {
            endpointsName := EndpointsCnFile
            fileName = GetFullFileName("test", endpointsName)
        }
        _, err = os.Stat(fileName)
        assert.Nil(t, err)
        if err != nil {
            return
        }
        util.RemovePath(fileName)
    }
    util.RemovePath(filepath.Dir(fileName))
    RefreshLocalCache("test", ParamCacheType, endpoints)
    yamlNameSuffix := util.LangCn
    if util.RequestHeaderLang == util.RequestHeaderEn {
        yamlNameSuffix = util.LangEn
    }
    fileName = GetFullFileName("test", fmt.Sprintf("%s_origin_%s.yaml", "operation", yamlNameSuffix))
    _, err = os.Stat(fileName)
    assert.NotNil(t, err)
    if err != nil {
        assert.True(t, os.IsNotExist(err))
    }
    util.RequestHeaderLang = tempLang
}

func TestIsBetaEnv(t *testing.T) {
    flag := IsBetaEnv()
    assert.True(t, flag)
    Environment = InternationalEnvironment
    flag = IsBetaEnv()
    assert.False(t, flag)
    Environment = BetaEnvironment
}
