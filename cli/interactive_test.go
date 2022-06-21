// Copyright (c) Huawei Technologies Co., Ltd. 2021-2022. All rights reserved.
package cli

import (
    "errors"
    "github.com/c-bata/go-prompt"
    "github.com/stretchr/testify/assert"
    "hwcloudcli/config"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "path/filepath"
    "testing"
    "time"
)

func TestPromptComplete(t *testing.T) {
    fileName := filepath.Join(meta.GetMetadataPath(), meta.ServiceListCnFile)
    if util.RequestHeaderLang == util.RequestHeaderEn {
        fileName = filepath.Join(meta.GetMetadataPath(), meta.ServiceListEnFile)
    }
    util.RemovePath(fileName)
    document := prompt.Document{Text: util.NullString}
    isNeedPrint := prompt.IsNeedPrint
    prompt.IsNeedPrint = true
    complete := PromptComplete(document)
    assert.True(t, len(complete) >= 6)
    assert.False(t, prompt.IsNeedPrint)
    prompt.IsNeedPrint = isNeedPrint

    document.Text = "con"
    isControlC := prompt.IsControlC
    prompt.IsControlC = true
    complete = PromptComplete(document)
    assert.True(t, len(complete) >= 6)
    assert.False(t, prompt.IsControlC)
    prompt.IsControlC = isControlC

    previousTextLen = len(document.Text) + 1
    complete = PromptComplete(document)
    assert.Nil(t, complete)

    previousText = document.Text
    previousBeforeCursor = "c"
    complete = PromptComplete(document)
    assert.Nil(t, complete)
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

func TestPrintSplitError(t *testing.T) {
    printSplitError(errors.New("EOF found when expecting closing quote"))
    printSplitError(errors.New("error"))
}

func TestExecutor(t *testing.T) {
    Executor("configure list --help")
    assert.True(t, true)
}
