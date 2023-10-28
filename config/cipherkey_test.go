// Copyright (c) Huawei Technologies Co., Ltd. 2020-2023. All rights reserved.
package config

import (
	"fmt"
	"github.com/stretchr/testify/assert"
	"hwcloudcli/common"
	"hwcloudcli/util"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCreateCipherKey(t *testing.T) {
	var ck CipherKey
	c, err := createCipherKey()
	assert.Nil(t, err)
	ck.CreateTime = c.CreateTime
	ck.roots = c.roots
	ck.CryptComponent = c.CryptComponent
	assert.Equal(t, ck, c)
	util.RemovePath(common.RootFolderPath)
}

func TestLoadCipherKey(t *testing.T) {
	var ck CipherKey
	util.RemovePath(common.CipherFilePath, common.RootFolderPath)
	c, err := LoadCipherKey()
	assert.Nil(t, err)
	ck.CreateTime = c.CreateTime
	ck.roots = c.roots
	ck.CryptComponent = c.CryptComponent
	assert.Equal(t, ck, c)
	util.RemovePath(common.CipherFilePath, common.RootFolderPath)
}

func createFileForTest(name string, fileContent string) error {
	f, err := os.OpenFile(name, os.O_RDWR|os.O_CREATE|os.O_TRUNC, 0600)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = f.WriteString(fmt.Sprintf("%s\n", fileContent))
	return err
}

func TestGetCipherKeyRoots(t *testing.T) {
	var ck CipherKey
	c, err := LoadCipherKey()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.NotNil(t, c)
	err = getCipherKeyRoots("test", &ck)
	assert.NotNil(t, err)
	if err != nil {
		assert.Contains(t, err.Error(), util.GetMessageWithOneParam(util.MSG_CONFIG_DESTROYED_ERROR, util.CliShortName))
	}

	err = createFileForTest("test", "test content")
	assert.Nil(t, err)
	if err != nil {
		return
	}

	err = getCipherKeyRoots("test", &ck)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_FORMAT_DESTROYED_ERROR, util.CliShortName)))

	err = getCipherKeyRoots(common.CipherFilePath, &ck)
	assert.Nil(t, err)
	ck.CreateTime = c.CreateTime
	ck.roots = c.roots
	ck.CryptComponent = c.CryptComponent
	assert.Equal(t, ck, c)
	util.RemovePath("test")
	util.RemovePath(common.CipherFilePath, common.RootFolderPath)
}

func TestReadRootKeys(t *testing.T) {
	c, err := LoadCipherKey()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	result, err := readRootKeys(c)
	assert.Nil(t, err)
	assert.NotNil(t, result)

	splitP := strings.Split(c.CryptComponent, util.Semicolon)
	if len(splitP) != 3 {
		return
	}
	splitC := strings.Split(splitP[0], util.RefSeparator)
	if len(splitC) != 2 {
		return
	}
	joined := filepath.Join(common.RootFolderPath, splitC[0], splitC[1])
	util.RemovePath(joined)
	err = os.WriteFile(joined, []byte("data"), 0400)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	_, err = readRootKeys(c)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_TAMPER_ERROR, util.CliShortName)))
	util.RemovePath(common.CipherFilePath, common.RootFolderPath)
}

func TestSaveCipherKey(t *testing.T) {
	c, _ := createCipherKey()
	_, err := os.Stat(common.CipherFilePath)
	if err != nil {
		assert.True(t, os.IsNotExist(err))
	}
	err = saveCipherKey(c)
	assert.Nil(t, err)
	_, err = os.Stat(common.CipherFilePath)
	if err == nil {
		assert.False(t, os.IsNotExist(err))
	}
	err = saveCipherKey(c)
	if util.IsWindows() {
		util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_SAVE_FILE_ERROR,
			util.GetMessageWithTwoParam(util.MSG_WRITE_FILE_ERROR, common.CipherFilePath, util.GetMessage(util.MSG_FILE_PERMISSION_ERROR)))))
	}
	util.RemovePath(common.CipherFilePath, common.RootFolderPath)
}

func TestCreateRootCipher(t *testing.T) {
	paths, _, err := createRootCipher()
	assert.Nil(t, err)
	pathList := strings.Split(strings.TrimSuffix(paths.String(), util.Semicolon), util.Semicolon)
	var fullPath string
	for _, path := range pathList {
		fullPath = filepath.Join(common.RootFolderPath, path)
		_, err = os.Stat(fullPath)
		if err == nil {
			assert.False(t, os.IsNotExist(err))
		}
	}
	util.RemovePath(common.RootFolderPath)

}

func TestCreateRootFile(t *testing.T) {
	_, err := os.Stat(common.RootFolderPath)
	if err == nil {
		util.RemovePath(common.RootFolderPath)
	}
	err = util.MakeDirIfNotExist(common.RootFolderPath)
	if err == nil {
		err = createRootFile(common.RootFolderPath, "test", "newFile", util.NullString)

		assert.Nil(t, err)
		fullPath := filepath.Join(common.RootFolderPath, "test", "newFile")
		_, err = os.Stat(fullPath)
		if err == nil {
			assert.False(t, os.IsNotExist(err))
		}
		util.RemovePath(common.RootFolderPath)
	}
}

func TestUpdateCipher(t *testing.T) {
	util.SetCliLoggerFormat("configure", SetOperation)
	var ck CipherKey
	util.RemovePath(common.CipherFilePath, common.RootFolderPath, common.ConfigPath)
	configuration, err := createConfigurationByDea(util.IntlDea)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	conf := &Conf{Configuration: configuration}
	ck, err = createCipherKey()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	ck.CreateTime = 159
	err = saveCipherKey(ck)
	assert.Nil(t, err)
	UpdateCipher(conf)
	util.RemovePath(common.CipherFilePath)
	ck, err = createCipherKey()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	ck.CreateTime = 159
	err = saveCipherKey(ck)
	assert.Nil(t, err)
	err = saveConfiguration(configuration)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	UpdateCipher(conf)
	util.RemovePath(common.CipherFilePath, common.RootFolderPath, common.ConfigPath)
}

func TestResetRootKey(t *testing.T) {
	cOld, err := LoadCipherKey()
	assert.Nil(t, err)
	assert.NotNil(t, cOld)
	cNew, err := resetRootKey()
	assert.Nil(t, err)
	assert.NotNil(t, cNew)
	assert.NotEqual(t, cOld.CryptComponent, cNew.CryptComponent)
	util.RemovePath(common.CipherFilePath, common.RootFolderPath, rootFolderBak, cipherFileBak)
}

func TestRollback(t *testing.T) {
	cOld, err := LoadCipherKey()
	assert.Nil(t, err)
	assert.NotNil(t, cOld)
	rollback()
	cNew, err := LoadCipherKey()
	assert.Nil(t, err)
	assert.NotNil(t, cNew)
	assert.NotEqual(t, cOld.CryptComponent, cNew.CryptComponent)
	util.RemovePath(common.CipherFilePath, common.RootFolderPath)
}

func TestHandleReadRootFilesErr(t *testing.T) {
	errMsg := handleReadRootFilesErr(os.ErrPermission)
	assert.Equal(t, util.GetMessageWithTwoParam(util.MSG_READ_FOLDER_IN_ROOT_PATH_ERROR, common.RootFolderPath, util.GetMessage(util.MSG_FILE_PERMISSION_ERROR)), errMsg)
	errMsg = handleReadRootFilesErr(os.ErrNotExist)
	assert.Equal(t, util.GetMessageWithOneParam(util.MSG_CONFIG_DESTROYED_ERROR, util.CliShortName), errMsg)
}

func TestHandleCipherFileErr(t *testing.T) {
	errMsg := handleCipherFileErr(os.ErrPermission)
	assert.Equal(t, util.GetMessageWithTwoParam(util.MSG_READ_FILE_ERROR, common.CipherFilePath, util.GetMessage(util.MSG_FILE_PERMISSION_ERROR)), errMsg)
	errMsg = handleCipherFileErr(os.ErrNotExist)
	assert.Equal(t, util.GetMessageWithOneParam(util.MSG_CONFIG_DESTROYED_ERROR, util.CliShortName), errMsg)
}
