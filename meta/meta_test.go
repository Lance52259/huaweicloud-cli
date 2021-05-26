// Copyright (c) Huawei Technologies Co., Ltd. 2020-2021. All rights reserved.
package meta

import (
    "github.com/stretchr/testify/assert"
    "io/ioutil"
    "math"
    "path/filepath"
    "testing"
)

func TestSetDefaultPath(t *testing.T) {
    err := SetDefaultPath()
    assert.Nil(t, err)
    assert.Contains(t, GetLogPath(), filepath.Join(".hcloud", "log"))
    assert.Contains(t, GetTemplateMetaPath(), filepath.Join(".hcloud", "metaRepo", "template"))
}

func TestClearMeta(t *testing.T) {
    err := SetDefaultPath()
    assert.Nil(t, err)
    ClearMeta()
    assert.True(t, true)
}

func TestSetMetaExpireTime(t *testing.T) {
    EnvType = "prod"
    SetMetaExpireTime()
    for key := range cliDataExpireTime {
        if key == ParamCacheType {
            assert.Equal(t, int64(math.MaxInt64), cliDataExpireTime[key])
        } else {
            assert.Equal(t, int64(60*60*24), cliDataExpireTime[key])
        }
    }

    EnvType = BetaEnvironment
    for key := range cliDataExpireTime {
        cliDataExpireTime[key] = 60
    }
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
