// Copyright (c) Huawei Technologies Co., Ltd. 2021-2021. All rights reserved.
package cli

import (
    "github.com/c-bata/go-prompt"
    "github.com/stretchr/testify/assert"
    "hwcloudcli/config"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "os"
    "path/filepath"
    "testing"
    "time"
)

func TestPromptComplete(t *testing.T) {
    _ = meta.SetDefaultPath()
    fileName := filepath.Join(meta.GetMetadataPath(), meta.ServiceListCnFile)
    if util.RequestHeaderLang == util.RequestHeaderEn {
        fileName = filepath.Join(meta.GetMetadataPath(), meta.ServiceListEnFile)
    }
    _ = os.Remove(fileName)
    document := prompt.Document{Text: util.NullString}
    complete := PromptComplete(document)
    assert.True(t, len(complete) >= 6)
}

func TestResetTimeoutMap(t *testing.T) {
    tempReadTimeout := config.TimeoutMap[config.ReadTimeout]
    tempConnectTimeout := config.TimeoutMap[config.ConnectTimeout]
    config.TimeoutMap[config.ReadTimeout] = 50 * time.Second
    config.TimeoutMap[config.ConnectTimeout] = 51 * time.Second
    resetTimeoutMap()
    assert.Equal(t, config.DefaultReadTimeout*time.Second, config.TimeoutMap[config.ReadTimeout])
    assert.Equal(t, config.DefaultConnectTimeout*time.Second, config.TimeoutMap[config.ConnectTimeout])
    config.TimeoutMap[config.ReadTimeout] = tempReadTimeout
    config.TimeoutMap[config.ConnectTimeout] = tempConnectTimeout
}
