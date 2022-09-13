// Copyright (c) Huawei Technologies Co., Ltd. 2020-2022. All rights reserved.
package config

import (
	"errors"
	"fmt"
	"github.com/stretchr/testify/assert"
	"hwcloudcli/meta"
	"hwcloudcli/util"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCreateCipherKey(t *testing.T) {
	var cipher CipherKey
	cipherKey, err := createCipherKey()
	assert.Nil(t, err)
	cipher.CreateTime = cipherKey.CreateTime
	cipher.roots = cipherKey.roots
	cipher.CryptComponent = cipherKey.CryptComponent
	assert.Equal(t, cipher, cipherKey)
	util.RemovePath(meta.RootKeyPath)
}

func TestLoadCipherKey(t *testing.T) {
	var cipher CipherKey
	util.RemovePath(meta.RootsFilePath, meta.RootKeyPath)
	cipherKey, err := LoadCipherKey()
	assert.Nil(t, err)
	cipher.CreateTime = cipherKey.CreateTime
	cipher.roots = cipherKey.roots
	cipher.CryptComponent = cipherKey.CryptComponent
	assert.Equal(t, cipher, cipherKey)
	util.RemovePath(meta.RootsFilePath, meta.RootKeyPath)
}

func TestGetCipherKey(t *testing.T) {
	var cipher CipherKey
	cipherKey, err := LoadCipherKey()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.NotNil(t, cipherKey)
	cipherKey, err = getCipherKey()
	assert.Nil(t, err)
	cipher.CreateTime = cipherKey.CreateTime
	cipher.roots = cipherKey.roots
	cipher.CryptComponent = cipherKey.CryptComponent

	assert.Equal(t, cipher, cipherKey)
	util.RemovePath(meta.RootsFilePath, meta.RootKeyPath)
}

func TestCheckGetCipherKeyError(t *testing.T) {
	util.EqualError(t, checkGetCipherKeyError(os.ErrPermission), fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_READ_CONFIG_OTHER_FILE_DIR_PERMISSION_ERROR, meta.RootPath)))
	util.EqualError(t, checkGetCipherKeyError(errors.New("error")), fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_CONFIGURATION_NOT_EXIST_ERROR, util.CliShortName)))
}

func TestCheckRemoveRootKeyPathError(t *testing.T) {
	util.EqualError(t, checkRemoveRootKeyPathError(os.ErrPermission), fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_SAVE_CONFIG_CONFIGURATION_DIR_PERMISSION_ERROR, meta.RootPath)))
	util.EqualError(t, checkRemoveRootKeyPathError(errors.New("error")), fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_SAVE_CONFIG_CONFIGURATION_DIR_DELETE_ERROR, "error")))
}

func TestCheckGetCipherBytesErrorError(t *testing.T) {
	util.EqualError(t, checkGetCipherBytesError(os.ErrPermission), fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_SAVE_CONFIG_CONFIGURATION_DIR_PERMISSION_ERROR, meta.RootPath)))
	util.EqualError(t, checkGetCipherBytesError(errors.New("error")), fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_SAVE_CONFIG_CONFIGURATION_DIR_DELETE_ERROR, "error")))
}

func TestReadRootKeys(t *testing.T) {
	cipherKey, _ := LoadCipherKey()
	result, err := readRootKeys(cipherKey)
	assert.Nil(t, err)
	assert.NotNil(t, result)
	util.RemovePath(meta.RootsFilePath, meta.RootKeyPath)
}

func TestSaveCipherKey(t *testing.T) {
	cipherKey, _ := createCipherKey()
	_, err := os.Stat(meta.RootsFilePath)
	if err != nil {
		assert.True(t, os.IsNotExist(err))
	}
	err = saveCipherKey(cipherKey)
	assert.Nil(t, err)
	_, err = os.Stat(meta.RootsFilePath)
	if err == nil {
		assert.False(t, os.IsNotExist(err))
	}
	util.RemovePath(meta.RootsFilePath, meta.RootKeyPath)
}

func TestCreateRootCipher(t *testing.T) {
	paths, _, err := createRootCipher()
	assert.Nil(t, err)
	pathList := strings.Split(strings.TrimSuffix(paths.String(), util.Semicolon), util.Semicolon)
	var fullPath string
	for _, path := range pathList {
		fullPath = filepath.Join(meta.RootKeyPath, path)
		_, err = os.Stat(fullPath)
		if err == nil {
			assert.False(t, os.IsNotExist(err))
		}
	}
	util.RemovePath(meta.RootKeyPath)

}

func TestCreateRootFile(t *testing.T) {
	_, err := os.Stat(meta.RootKeyPath)
	if err == nil {
		util.RemovePath(meta.RootKeyPath)
	}
	err = util.MakeDirIfNotExist(meta.RootKeyPath)
	if err == nil {
		err = createRootFile(meta.RootKeyPath, "test", "newFile", util.NullString)

		assert.Nil(t, err)
		fullPath := filepath.Join(meta.RootKeyPath, "test", "newFile")
		_, err = os.Stat(fullPath)
		if err == nil {
			assert.False(t, os.IsNotExist(err))
		}
		util.RemovePath(meta.RootKeyPath)
	}
}

func TestUpdateCipher(t *testing.T) {
	util.SetCliLoggerFormat("configure", SetOperation)
	var cipher CipherKey
	util.RemovePath(meta.RootsFilePath, meta.RootKeyPath, meta.ConfigPath)
	configuration, err := CreateConfiguration()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	conf := &Conf{Configuration: configuration}
	cipher, err = createCipherKey()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	cipher.CreateTime = 159
	err = saveCipherKey(cipher)
	assert.Nil(t, err)
	UpdateCipher(conf)
	util.RemovePath(meta.RootsFilePath)
	cipher, err = createCipherKey()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	cipher.CreateTime = 159
	err = saveCipherKey(cipher)
	assert.Nil(t, err)
	err = saveConfiguration(configuration)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	UpdateCipher(conf)
	util.RemovePath(meta.RootsFilePath, meta.RootKeyPath, meta.ConfigPath)
}

func TestResetRootKey(t *testing.T) {
	cipherOld, err := LoadCipherKey()
	assert.Nil(t, err)
	assert.NotNil(t, cipherOld)
	cipherNew, err := resetRootKey()
	assert.Nil(t, err)
	assert.NotNil(t, cipherNew)
	assert.NotEqual(t, cipherOld.CryptComponent, cipherNew.CryptComponent)
	util.RemovePath(meta.RootsFilePath, meta.RootKeyPath, "root_bak", "cipher_bak.json")
}

func TestRollback(t *testing.T) {
	cipherOld, err := LoadCipherKey()
	assert.Nil(t, err)
	assert.NotNil(t, cipherOld)
	rollback()
	cipherNew, err := LoadCipherKey()
	assert.Nil(t, err)
	assert.NotNil(t, cipherNew)
	assert.NotEqual(t, cipherOld.CryptComponent, cipherNew.CryptComponent)
	util.RemovePath(meta.RootsFilePath, meta.RootKeyPath)
}
