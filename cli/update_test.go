// Copyright (c) Huawei Technologies Co., Ltd. 2020-2022. All rights reserved.
package cli

import (
    "bytes"
    "github.com/stretchr/testify/assert"
    "hwcloudcli/config"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "os"
    "path/filepath"
    "runtime"
    "testing"
)

func TestGetUpdateParam(t *testing.T) {
    systemType, fileType, contentType := getUpdateParam()

    if runtime.GOOS == "windows" {
        assert.Equal(t, "windows", systemType)
        assert.Equal(t, "zip", fileType)
        assert.Equal(t, "application/zip", contentType)
    } else if runtime.GOOS == "darwin" {
        assert.Equal(t, "mac", systemType)
        assert.Equal(t, "tar.gz", fileType)
        assert.Equal(t, "application/gzip", contentType)
    } else {
        assert.Equal(t, "linux", systemType)
        assert.Equal(t, "tar.gz", fileType)
        assert.Equal(t, "application/gzip", contentType)
    }
}

func TestCalShaValue(t *testing.T) {
    result, err := calShaValue([]byte("1234"))
    assert.Nil(t, err)
    expectValue := "03ac674216f3e15c761ee1a5e255f067953623c8b388b4459e13f978d7c846f4"
    assert.Equal(t, expectValue, result)
}

func TestGetFileMode(t *testing.T) {
    result := getFileMode("hcloud.exe")
    assert.Equal(t, os.FileMode(0x1ed), result)
}

func TestUpdateCli(t *testing.T) {
    err := util.SetCliAbsPath()
    assert.Nil(t, err)
    tempIsMutual := config.IsMutual
    config.IsMutual = true
    write := new(bytes.Buffer)
    context := initializeNewCLIContext()
    context.Write = write
    context.command.service = updateOperate
    updateCli(context)
    assert.Equal(t, util.NullString, context.Write.(*bytes.Buffer).String())
    config.IsMutual = tempIsMutual
}

func TestPromptUpdate(t *testing.T) {
    util.RemovePath(filepath.Join(meta.GetRootPath(), meta.TimeRecordFile))
    saveTimeRecord(networkPromptType)
    timeMessage, err := getTimeRecordMessage()
    assert.Nil(t, err)
    assert.Equal(t, "0001-01-01 00:00:00 +0000 UTC", timeMessage.PromptUpdate.String())
    promptUpdate()
    timeMessage, err = getTimeRecordMessage()
    assert.Nil(t, err)
    if err == nil {
        assert.NotEqual(t, "0001-01-01 00:00:00 +0000 UTC", timeMessage.PromptUpdate.String())
    }
}

func TestMakeTempPath(t *testing.T) {
    tempPath := makeTempPath()
    assert.NotNil(t, tempPath)
    removeTempPath(tempPath)
}
