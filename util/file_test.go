// Copyright (c) Huawei Technologies Co., Ltd. 2020-2022. All rights reserved.
package util

import (
    "errors"
    "fmt"
    "github.com/stretchr/testify/assert"
    "os"
    "strings"
    "testing"
)

func TestRemovePath(t *testing.T) {
    err := os.Mkdir(testPath, 0777)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    _, err = os.Stat(testPath)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    RemovePath(testPath)
    _, err = os.Stat(testPath)
    assert.NotNil(t, err)
    if err == nil {
        return
    }
    assert.True(t, os.IsNotExist(err))
}

func TestRenamePath(t *testing.T) {
    newTestPath := "newTest"
    err := os.Mkdir(testPath, 0777)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    _, err = os.Stat(testPath)
    assert.Nil(t, err)
    if err != nil {
        RemovePath(testPath)
        return
    }
    _, err = os.Stat(newTestPath)
    assert.NotNil(t, err)
    if err == nil {
        RemovePath(testPath)
        return
    }
    assert.True(t, os.IsNotExist(err))
    RenamePath(testPath, newTestPath)
    _, err = os.Stat(testPath)
    assert.NotNil(t, err)
    if err == nil {
        RemovePath(testPath)
        return
    }
    assert.True(t, os.IsNotExist(err))
    _, err = os.Stat(newTestPath)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    RemovePath(newTestPath)
}

func TestIsPathExist(t *testing.T) {
    fileName := "TestIsPathExist.txt"
    RemovePath(fileName)
    assert.False(t, IsPathExist(fileName))
    err := createFile(fileName, CliShortName)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.True(t, IsPathExist(fileName))
    RemovePath(fileName)
}

func TestGetFileDirAndName(t *testing.T) {
    paramValue := "test.json"
    filePathTemp, err := os.Getwd()
    assert.Nil(t, err)
    if err != nil {
        return
    }
    dir, fileName, err := GetFileDirAndName(paramValue)
    assert.Nil(t, err)
    assert.Equal(t, filePathTemp, dir)
    assert.Equal(t, paramValue, fileName)

    paramValue2 := "D:/TEST/test.json"
    dir, fileName, err = GetFileDirAndName(paramValue2)
    assert.Nil(t, err)
    splits := strings.Split(dir, string(os.PathSeparator))
    assert.Equal(t, "D:", splits[0])
    assert.Equal(t, "TEST", splits[1])
    assert.Equal(t, "test.json", fileName)
}

func TestHandleDownloadFile(t *testing.T) {
    err := HandleDownloadFile(nil, "test")
    assert.Nil(t, err)
    err = HandleDownloadFile(os.ErrPermission, "test")
    EqualError(t, err, fmt.Sprint(UseError, GetMessageWithOneParam(MSG_SAVE_FILE_DIR_PERMISSION_ERROR, "test")))
    err = HandleDownloadFile(os.ErrNotExist, "test")
    EqualError(t, err, fmt.Sprint(UseError, GetMessageWithOneParam(MSG_SAVE_FILE_DIR_NOT_EXIST_ERROR, "test")))
    err = HandleDownloadFile(errors.New(NoSpaceToWritStr), "test")
    EqualError(t, err, fmt.Sprint(UseError, GetMessageWithOneParam(MSG_SAVE_FILE_DIR_NO_SPACE_ERROR, "test")))
    err = HandleDownloadFile(errors.New("error"), "test")
    EqualError(t, err, fmt.Sprint(UseError, GetMessageWithOneParam(MSG_SAVE_FILE_FAILED, "error")))
}

func TestReadUserConfirm(t *testing.T) {
    flag, err := ReadUserConfirm()
    assert.NotNil(t, err)
    assert.False(t, flag)
}

func TestReadPlainTextInput(t *testing.T) {
    flag, err := ReadPlainTextInput()
    assert.NotNil(t, err)
    assert.Equal(t, NullString, flag)
}

func TestDownloadFileToLocal(t *testing.T) {
    fileName := "TestDownloadFileToLocal.txt"
    RemovePath(fileName)
    err := createFile(fileName, CliShortName)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    fileReader, err := os.Open(fileName)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    copyFileName := "TestDownloadFileToLocal1.txt"
    defer func() {
        if err := fileReader.Close(); err != nil {
            return
        }
        RemovePath(fileName, copyFileName)
    }()
    err = DownloadFileToLocal(copyFileName, fileReader)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    copyFileInfo, err := os.Stat(copyFileName)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.NotZero(t, copyFileInfo.Size())
    err = DownloadFileToLocal(copyFileName, fileReader)
    EqualError(t, err, fmt.Sprint(UseError, GetMessage(MSG_INVALID_PARAMETER)))

}
