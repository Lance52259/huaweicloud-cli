// Copyright (c) Huawei Technologies Co., Ltd. 2021-2021. All rights reserved.
package cli

import (
    "bytes"
    "github.com/c-bata/go-prompt"
    "github.com/stretchr/testify/assert"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "os"
    "path/filepath"
    "runtime"
    "testing"
)

func TestPromptComplete(t *testing.T) {
    _ = meta.SetDefaultPath()
    fileName := filepath.Join(meta.GetMetadataPath(), meta.ServiceListCnFile)
    if requestHeaderLang == requestHeaderEn {
        fileName = filepath.Join(meta.GetMetadataPath(), meta.ServiceListEnFile)
    }
    _ = os.Remove(fileName)
    document := prompt.Document{Text: util.NullString}
    complete := PromptComplete(document)
    assert.True(t, len(complete) >= 6)
}

func TestPrintExitPromptMessage(t *testing.T) {
    write := new(bytes.Buffer)
    printExitPromptMessage(write)
    if runtime.GOOS == "windows" {
        assert.Equal(t, util.NullString, write.String())
    } else {
        assert.Equal(t, util.GetMessage(util.MSG_INTERACTIVE_LINUX_OR_MAC_QUIT_TIPS)+"\n", write.String())
    }

}
