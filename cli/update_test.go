// Copyright (c) Huawei Technologies Co., Ltd. 2020-2022. All rights reserved.
package cli

import (
    "bytes"
    "errors"
    "fmt"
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
    systemType, fileType, contentType := getDownloadParam()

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
    result := getFileMode(util.CliShortName + ".exe")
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
    util.RemovePath(filepath.Join(meta.RootPath, meta.TimeRecordFile))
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

func TestUpdateOperationHelp(t *testing.T) {
    write.Reset()
    context := initializeNewCLIContext()
    context.command.service = versionOperate
    context.Write = write
    updateOperationHelp(context)
    result := context.Write.(*bytes.Buffer).String()
    assert.Contains(t, result, "Copyright(C) 2020-2022")
    assert.Contains(t, result, "将"+util.CliName+"更新到最新版本")
    assert.Contains(t, result, util.CliShortName+" update [--cli-profile=profileName --cli-skip-secure-verify=false]")
    assert.Contains(t, result, "--cli-skip-secure-verify")
    assert.Contains(t, result, "--cli-profile")
    assert.Contains(t, result, "--cli-read-timeout")
    assert.Contains(t, result, "--cli-connect-timeout")
}

func TestDecompressFile(t *testing.T) {
    for _, fileType := range []string{"zip", "tar.gz"} {
        tempPath, err := getZipOrTarGzForTest(fileType)
        assert.Nil(t, err)
        if err != nil {
            return
        }
        if fileType == "zip" {
            err = decompressZipFile(tempPath, false)
        } else {
            err = decompressTarGzFile(tempPath, false)
        }
        assert.Nil(t, err)
        removeTempCompressedPackage(tempPath)
    }
}

func TestCheckUpdateCmdParam(t *testing.T) {
    context := Context{command: &Command{isHelp: true}, Write: new(bytes.Buffer)}
    result := checkUpdateCmdParam(&context)
    assert.True(t, result)

    context.command.isHelp = false
    context.command.operation = config.SetOperation
    result = checkUpdateCmdParam(&context)
    assert.True(t, result)

    context.command.operation = util.NullString
    context.command.service = updateOperate
    context.inputParams = meta.UserParams{
        config.Lang: &meta.UserParamValue{Value: util.FalseStr, HasParsed: true},
    }
    result = checkUpdateCmdParam(&context)
    assert.True(t, result)

    context.inputParams = meta.UserParams{
        config.ReadTimeout: &meta.UserParamValue{Value: "5", HasParsed: true},
    }
    result = checkUpdateCmdParam(&context)
    assert.False(t, result)
}

func TestHandleIoUtilWriteFileForTempPath(t *testing.T) {
    tempPath, err := handleIoUtilWriteFileForTempPath(nil, "tempPath", "tempDir", true)
    assert.Nil(t, err)
    assert.Equal(t, "tempPath", tempPath)

    tempPath, err = handleIoUtilWriteFileForTempPath(os.ErrPermission, "tempPath", "tempDir", true)
    util.EqualError(t, err, fmt.Sprint(util.CliError, util.GetMessageWithOneParam(util.MSG_UPDATE_FAILED_PERMISSION_ERROR, "tempDir")))
    assert.Equal(t, util.NullString, tempPath)

    tempPath, err = handleIoUtilWriteFileForTempPath(os.ErrPermission, "tempPath", "tempDir", false)
    util.EqualError(t, err, fmt.Sprint(util.CliError, util.GetMessageWithOneParam(util.MSG_OFFLINE_META_PACKAGE_WRITE_PERMISSION_ERROR, "tempDir")))
    assert.Equal(t, util.NullString, tempPath)

    tempPath, err = handleIoUtilWriteFileForTempPath(errors.New(util.NoSpaceToWritStr), "tempPath", "tempDir", true)
    util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_UPDATE_FAILED_NO_SPACE_ERROR, "tempDir")))
    assert.Equal(t, util.NullString, tempPath)

    tempPath, err = handleIoUtilWriteFileForTempPath(errors.New(util.NoSpaceToWritStr), "tempPath", "tempDir", false)
    util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_OFFLINE_META_PACKAGE_WRITE_NO_SPACE_ERROR, "tempDir")))
    assert.Equal(t, util.NullString, tempPath)

    tempPath, err = handleIoUtilWriteFileForTempPath(errors.New("error"), "tempPath", "tempDir", true)
    util.EqualError(t, err, fmt.Sprint(util.CliError, util.GetMessageWithOneParam(util.MSG_UPDATE_FAILED_WRITE_ERROR, "error")))
    assert.Equal(t, util.NullString, tempPath)

    tempPath, err = handleIoUtilWriteFileForTempPath(errors.New("error"), "tempPath", "tempDir", false)
    util.EqualError(t, err, fmt.Sprint(util.CliError, util.GetMessageWithOneParam(util.MSG_OFFLINE_META_PACKAGE_WRITE_ERROR, "error")))
    assert.Equal(t, util.NullString, tempPath)
}
