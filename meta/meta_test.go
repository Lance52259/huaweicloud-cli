// Copyright (c) Huawei Technologies Co., Ltd. 2020-2020. All rights reserved.
package meta

import (
    "github.com/stretchr/testify/assert"
    "io/ioutil"
    "math"
    "path/filepath"
    "strings"
    "testing"
)

func TestSetDefaultPath(t *testing.T) {
    err := SetDefaultPath()
    assert.Nil(t, err)
    assert.Contains(t, GetLogPath(), filepath.Join(".hcloud", "log"))
    assert.Contains(t, GetTemplateMetaPath(), filepath.Join(".hcloud", "metaRepo", "template"))
}

func TestClearMeta(t *testing.T) {
    SetDefaultPath()
    ClearMeta()
    assert.True(t, true)
}

func TestSetMetaExpireTime(t *testing.T) {
    SetMetaExpireTime()
    for key := range cliDataExpireTime {
        if EnvType == BetaEnvironment {
            assert.Equal(t, int64(60), cliDataExpireTime[key])
        } else {
            assert.Equal(t, math.MaxInt64, cliDataExpireTime[key])
        }
    }

}

func TestRemoveTemplate(t *testing.T) {
    SetDefaultPath()
    result := removeTemplate()
    assert.True(t, result)
}

func TestRemoveServiceTemplate(t *testing.T) {
    SetDefaultPath()
    templatePath, err := ioutil.ReadDir(GetTemplateMetaPath())
    if err == nil && len(templatePath) > 0 {
        serviceDir := templatePath[0]
        servicePath, err := ioutil.ReadDir(GetTemplateMetaPath() + serviceDir.Name())
        if err == nil {
            apiPath := GetServicePath(serviceDir.Name())
            template := removeServiceTemplate(servicePath, apiPath)
            assert.True(t, template)
        }
    }
}

func TestReplaceFilePath(t *testing.T) {
    SetDefaultPath()
    path := replaceFilePath(GetTemplateMetaPath())
    assert.True(t, strings.Contains(path, "{"))
    path = replaceFilePath("C:/aaa/ccc/bbb")
    assert.True(t, strings.Contains(path, "aaa"))
}
