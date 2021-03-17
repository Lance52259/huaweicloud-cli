// Copyright (c) Huawei Technologies Co., Ltd. 2020-2020. All rights reserved.
package cli

import (
    "bytes"
    "github.com/stretchr/testify/assert"
    "hwcloudcli/config"
    "hwcloudcli/util"
    "os"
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
    str := "1234"
    result, err := calShaValue([]byte(str))
    assert.Nil(t, err)
    expectValue := "03ac674216f3e15c761ee1a5e255f067953623c8b388b4459e13f978d7c846f4"
    assert.Equal(t, expectValue, result)
}

func TestGetFileMode(t *testing.T) {
    result := getFileMode("hcloud.exe")
    assert.Equal(t, os.FileMode(0x1ed), result)
}

func TestUpdateCli(t *testing.T) {
    SetInnerRequestFlag()
    err := util.SetCliAbsPath()
    assert.Nil(t, err)
    tempIsMutual := config.IsMutual
    cmd := []string{"hcloud", "update"}
    config.IsMutual = true
    write := new(bytes.Buffer)
    updateCli(cmd, write)
    assert.Equal(t, util.NullString, write.String())
    config.IsMutual = tempIsMutual

}
