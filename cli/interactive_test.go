// Copyright (c) Huawei Technologies Co., Ltd. 2021-2021. All rights reserved.
package cli

import (
    "github.com/c-bata/go-prompt"
    "github.com/stretchr/testify/assert"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "os"
    "path/filepath"
    "testing"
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
