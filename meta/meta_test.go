// Copyright (c) Huawei Technologies Co., Ltd. 2020-2020. All rights reserved.
package meta

import (
    "github.com/stretchr/testify/assert"
    "math"
    "testing"
)

func TestSetDefaultPath(t *testing.T) {

    SetDefaultPath()
    GetCustomMetaPath()
    GetTemplateMetaPath()
    assert.True(t, true)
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
