// Copyright (c) Huawei Technologies Co., Ltd. 2020-2024. All rights reserved.
package util

import (
	"errors"
	"fmt"
	"github.com/stretchr/testify/assert"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRemovePath(t *testing.T) {
	err := MakeDirIfNotExist(testPath)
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
	if err != nil {
		assert.True(t, os.IsNotExist(err))
	}
}

func TestRenamePath(t *testing.T) {
	newTestPath := "newTest"
	err := MakeDirIfNotExist(testPath)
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
	err = RenamePath(testPath, newTestPath)
	assert.Nil(t, err)
	if err != nil {
		return
	}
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
	err := createFileForTest(fileName, CliShortName)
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
	assert.Equal(t, "test.json", fileName)
	splits := strings.Split(dir, string(os.PathSeparator))
	assert.Len(t, splits, 2)
	if len(splits) == 2 {
		assert.Equal(t, "D:", splits[0])
		assert.Equal(t, "TEST", splits[1])
	}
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

func TestDownloadRspFileToLocal(t *testing.T) {
	fileName := "TestDownloadFileToLocal.txt"
	RemovePath(fileName)
	err := createFileForTest(fileName, CliShortName)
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
	err = DownloadRspFileToLocal(copyFileName, fileReader)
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
	err = DownloadRspFileToLocal(copyFileName, fileReader)
	EqualError(t, err, fmt.Sprint(UseError, GetMessage(MSG_INVALID_PARAMETER)))
}

func TestMakeDirIfNotExist(t *testing.T) {
	curDir := "TestMKDir"
	_, err := os.Stat(curDir)
	assert.True(t, os.IsNotExist(err))

	err = MakeDirIfNotExist(curDir)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	_, err = os.Stat(curDir)
	assert.False(t, os.IsNotExist(err))
	if err == nil || !os.IsNotExist(err) {
		RemovePath(curDir)
	}
}

func TestHandleError(t *testing.T) {
	errMsg := HandleMakeDirError(os.ErrPermission)
	assert.Equal(t, GetMessage(MSG_FILE_PERMISSION_ERROR), errMsg)

	errMsg = HandleMakeDirError(errors.New(NoSpaceToWritStr))
	assert.Equal(t, GetMessage(MSG_DIR_NO_SPACE_ERROR), errMsg)

	errMsg = HandleMakeDirError(errors.New("test"))
	assert.Equal(t, "test", errMsg)
}

func TestReadMetadataFileWithLock(t *testing.T) {
	textByte, err := ReadMetadataFileWithLock(path)
	EqualError(t, err, GetMessage(MSG_FILE_NOT_EXIST_ERROR))
	assert.Nil(t, textByte)

	err = os.WriteFile(path, []byte(text), 0600)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	textByte, err = ReadMetadataFileWithLock(path)
	assert.Nil(t, err)
	assert.Equal(t, text, string(textByte))
	RemovePath(path)
}

func TestHandleOsStatError(t *testing.T) {
	errMsg := HandleStatErr(os.ErrPermission)
	assert.Equal(t, GetMessage(MSG_FILE_PERMISSION_ERROR), errMsg)
	errMsg = HandleStatErr(os.ErrNotExist)
	assert.Equal(t, GetMessage(MSG_FILE_NOT_EXIST_ERROR), errMsg)
	errMsg = HandleStatErr(errors.New("error"))
	assert.Equal(t, "error", errMsg)
}

func TestHandleOpenFileOrWriteFileByNoStatError(t *testing.T) {
	errMsg := HandleOpenFileOrWriteFileByNoStatError(os.ErrPermission)
	assert.Equal(t, GetMessage(MSG_FILE_PERMISSION_ERROR), errMsg)

	errMsg = HandleOpenFileOrWriteFileByNoStatError(os.ErrNotExist)
	assert.Equal(t, GetMessage(MSG_DIR_NOT_EXIST_ERROR), errMsg)

	errMsg = HandleOpenFileOrWriteFileByNoStatError(errors.New(NoSpaceToWritStr))
	assert.Equal(t, GetMessage(MSG_DIR_NO_SPACE_ERROR), errMsg)

	errMsg = HandleOpenFileOrWriteFileByNoStatError(errors.New("error"))
	assert.Equal(t, "error", errMsg)
}

func TestHandleWriteOrCopyToOpenFileByNoStatError(t *testing.T) {
	errMsg := HandleWriteOrCopyToOpenFileByNoStatError(os.ErrPermission)
	assert.Equal(t, GetMessage(MSG_FILE_PERMISSION_ERROR), errMsg)

	errMsg = HandleWriteOrCopyToOpenFileByNoStatError(os.ErrNotExist)
	assert.Equal(t, GetMessage(MSG_FILE_NOT_EXIST_ERROR), errMsg)

	errMsg = HandleWriteOrCopyToOpenFileByNoStatError(errors.New(NoSpaceToWritStr))
	assert.Equal(t, GetMessage(MSG_DIR_NO_SPACE_ERROR), errMsg)

	errMsg = HandleWriteOrCopyToOpenFileByNoStatError(errors.New("error"))
	assert.Equal(t, "error", errMsg)
}

func TestHandleOsStatParamFileError(t *testing.T) {
	errMsg := handleStatParamFileErr(os.ErrPermission)
	assert.Equal(t, GetMessage(MSG_FILE_PERMISSION_ERROR), errMsg)
	errMsg = handleStatParamFileErr(os.ErrNotExist)
	assert.Equal(t, GetMessage(MSG_PARAM_FILE_CANNOT_FIND_ERROR), errMsg)
}

func TestHandleOsOpenError(t *testing.T) {
	errMsg := HandleOpenOrReadAfterOsStatErr(os.ErrPermission)
	assert.Equal(t, GetMessage(MSG_FILE_PERMISSION_ERROR), errMsg)
	errMsg = HandleOpenOrReadAfterOsStatErr(errors.New("error"))
	assert.Equal(t, "error", errMsg)
}

func TestHandleRemoveAfterOsStatErr(t *testing.T) {
	errMsg := HandleRemoveAfterOsStatErr(os.ErrPermission)
	assert.Equal(t, GetMessage(MSG_FILE_PERMISSION_ERROR), errMsg)
	errMsg = HandleRemoveAfterOsStatErr(errors.New("error"))
	assert.Equal(t, "error", errMsg)
}

func TestHandleOpenOrReadByNoStatError(t *testing.T) {
	errMsg := HandleOpenOrReadByNoStatError(os.ErrPermission)
	assert.Equal(t, GetMessage(MSG_FILE_PERMISSION_ERROR), errMsg)

	errMsg = HandleOpenOrReadByNoStatError(os.ErrNotExist)
	assert.Equal(t, GetMessage(MSG_FILE_NOT_EXIST_ERROR), errMsg)

	errMsg = HandleOpenOrReadByNoStatError(errors.New("error"))
	assert.Equal(t, "error", errMsg)
}

func TestHandleRenameAfterSaveErr(t *testing.T) {
	errMsg := HandleRenameAfterSaveErr(os.ErrPermission)
	assert.Equal(t, GetMessage(MSG_FILE_PERMISSION_ERROR), errMsg)
	errMsg = HandleRenameAfterSaveErr(errors.New("error"))
	assert.Equal(t, "error", errMsg)
}

func TestWriteFileWithLock(t *testing.T) {
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		err := os.RemoveAll(path)
		assert.Nil(t, err)
	}
	err := WriteFileWithLock(path, []byte(text))
	assert.Nil(t, err)
	defer RemovePath(path)
	textByte, err := os.ReadFile(path)
	assert.Nil(t, err)
	assert.Equal(t, text, string(textByte))

	text = "hello cli"
	err = WriteFileWithLock(path, []byte(text))
	assert.Nil(t, err)
	textByte, err = os.ReadFile(path)
	assert.Nil(t, err)
	assert.Equal(t, text, string(textByte))

	path = filepath.Join("test", path)
	err = WriteFileWithLock(path, []byte(text))
	EqualError(t, err, GetMessage(MSG_DIR_NOT_EXIST_ERROR))
}

func TestCopyFile(t *testing.T) {
	homePath, err := GetHomePath()
	assert.Nil(t, err)
	pathSrc := filepath.Join(homePath, "test3.txt")
	pathDst := filepath.Join(homePath, "test4.txt")
	err = CopyFile(pathSrc, pathDst)
	assert.NotNil(t, err)
	if err != nil {
		EqualError(t, err, GetMessage(MSG_FILE_NOT_EXIST_ERROR))
	}
	err = createFileForTest(pathSrc, "test3")
	assert.Nil(t, err)
	if err != nil {
		return
	}
	err = CopyFile(pathSrc, pathDst)
	assert.Nil(t, err)
	if err != nil {
		RemovePath(pathSrc)
		return
	}
	result, err := os.ReadFile(pathDst)
	assert.Nil(t, err)
	if err != nil {
		RemovePath(pathDst, pathSrc)
		return
	}
	assert.Equal(t, "test3\n", string(result))
	RemovePath(pathDst, pathSrc)
}

func TestGetDownloadPath(t *testing.T) {
	currentPath, err := os.Getwd()
	assert.Nil(t, err)
	if err != nil {
		return
	}

	path, err := GetDownloadPath(NullString, NullString, ".zip")
	assert.Nil(t, err)
	assert.Regexp(t, "-\\d{14}.zip", filepath.Base(path))
	assert.Equal(t, currentPath, filepath.Dir(path))

	tempPath := filepath.Join(currentPath, "abc")
	path, err = GetDownloadPath(tempPath, "template", ".tar.gz")
	assert.Nil(t, err)
	assert.Regexp(t, "template-\\d{14}[.zip,.tar.gz]", filepath.Base(path))
	assert.Equal(t, tempPath, filepath.Dir(path))

	path, err = GetDownloadPath(tempPath, "download", ".json")
	assert.Nil(t, err)
	assert.Regexp(t, "download-[0-9]{14}.json", filepath.Base(path))
	assert.Equal(t, tempPath, filepath.Dir(path))
}
