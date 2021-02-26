// Copyright (c) Huawei Technologies Co., Ltd. 2021-2021. All rights reserved.
package cli

import (
    "bytes"
    "github.com/c-bata/go-prompt"
    "github.com/stretchr/testify/assert"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "os"
    "runtime"
    "testing"
)

func TestPromptComplete(t *testing.T) {
    InnerRequestFlag = false
    _ = meta.SetDefaultPath()
    fileName := meta.GetMetadataPath() + meta.ServiceListCnFile
    if requestHeaderLang == requestHeaderEn {
        fileName = meta.GetMetadataPath() + meta.ServiceListEnFile
    }
    _ = os.Remove(fileName)
    document := prompt.Document{Text: util.NullString}
    complete := PromptComplete(document)
    expectedResult := []prompt.Suggest{
        {Text: autoCompleteOperate, Description: util.GetMessage(util.MSG_AUTO_COMPLETE_HELP_TIP)},
        {Text: configureOperate, Description: util.GetMessage(util.MSG_CONFIG_HELP_TIP)},
        {Text: logOperate, Description: util.GetMessage(util.MSG_LOG_HELP_TIP)},
        {Text: metaOperate, Description: util.GetMessage(util.MSG_META_USAGE_TIP)},
        {Text: updateOperate, Description: util.GetMessage(util.MSG_UPDATE_USAGE_TIP)},
        {Text: versionOperate, Description: util.GetMessage(util.MSG_VERSION_USAGE_TIP)},
    }
    assert.Equal(t, expectedResult, complete)
}

func TestPrintExitPromptMessage(t *testing.T) {
    write := new(bytes.Buffer)
    printExitPromptMessage(write)
    if runtime.GOOS == "windows" {
        assert.Equal(t, util.GetMessage(util.MSG_INTERACTIVE_WINDOWS_QUIT_TIPS)+"\n", write.String())
    } else if runtime.GOOS != "darwin" {
        assert.Equal(t, util.GetMessage(util.MSG_INTERACTIVE_LINUX_QUIT_TIPS)+"\n", write.String())
    }
}
