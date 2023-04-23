// Copyright (c) Huawei Technologies Co., Ltd. 2020-2022. All rights reserved.
package config

import (
	"github.com/stretchr/testify/assert"
	"hwcloudcli/meta"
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
	util.RemovePath(meta.RootFolderPath)
}

func TestLoadCipherKey(t *testing.T) {
	var ck CipherKey
	util.RemovePath(meta.CipherFilePath, meta.RootFolderPath)
	c, err := LoadCipherKey()
	assert.Nil(t, err)
	ck.CreateTime = c.CreateTime
	ck.roots = c.roots
	ck.CryptComponent = c.CryptComponent
	assert.Equal(t, ck, c)
	util.RemovePath(meta.CipherFilePath, meta.RootFolderPath)
}

func TestGetCipherKeyRoots(t *testing.T) {
	var ck CipherKey
	c, err := LoadCipherKey()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.NotNil(t, c)
	err = getCipherKeyRoots(meta.CipherFilePath, &ck)
	assert.Nil(t, err)
	ck.CreateTime = c.CreateTime
	ck.roots = c.roots
	ck.CryptComponent = c.CryptComponent

	assert.Equal(t, ck, c)
	util.RemovePath(meta.CipherFilePath, meta.RootFolderPath)
}

func TestReadRootKeys(t *testing.T) {
	c, _ := LoadCipherKey()
	result, err := readRootKeys(c)
	assert.Nil(t, err)
	assert.NotNil(t, result)
	util.RemovePath(meta.CipherFilePath, meta.RootFolderPath)
}

func TestSaveCipherKey(t *testing.T) {
	c, _ := createCipherKey()
	_, err := os.Stat(meta.CipherFilePath)
	if err != nil {
		assert.True(t, os.IsNotExist(err))
	}
	err = saveCipherKey(c)
	assert.Nil(t, err)
	_, err = os.Stat(meta.CipherFilePath)
	if err == nil {
		assert.False(t, os.IsNotExist(err))
	}
	util.RemovePath(meta.CipherFilePath, meta.RootFolderPath)
}

func TestCreateRootCipher(t *testing.T) {
	paths, _, err := createRootCipher()
	assert.Nil(t, err)
	pathList := strings.Split(strings.TrimSuffix(paths.String(), util.Semicolon), util.Semicolon)
	var fullPath string
	for _, path := range pathList {
		fullPath = filepath.Join(meta.RootFolderPath, path)
		_, err = os.Stat(fullPath)
		if err == nil {
			assert.False(t, os.IsNotExist(err))
		}
	}
	util.RemovePath(meta.RootFolderPath)

}

func TestCreateRootFile(t *testing.T) {
	_, err := os.Stat(meta.RootFolderPath)
	if err == nil {
		util.RemovePath(meta.RootFolderPath)
	}
	err = util.MakeDirIfNotExist(meta.RootFolderPath)
	if err == nil {
		err = createRootFile(meta.RootFolderPath, "test", "newFile", util.NullString)

		assert.Nil(t, err)
		fullPath := filepath.Join(meta.RootFolderPath, "test", "newFile")
		_, err = os.Stat(fullPath)
		if err == nil {
			assert.False(t, os.IsNotExist(err))
		}
		util.RemovePath(meta.RootFolderPath)
	}
}

func TestUpdateCipher(t *testing.T) {
	util.SetCliLoggerFormat("configure", SetOperation)
	var ck CipherKey
	util.RemovePath(meta.CipherFilePath, meta.RootFolderPath, meta.ConfigPath)
	configuration, err := CreateConfiguration()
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
	util.RemovePath(meta.CipherFilePath)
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
	util.RemovePath(meta.CipherFilePath, meta.RootFolderPath, meta.ConfigPath)
}

func TestResetRootKey(t *testing.T) {
	cOld, err := LoadCipherKey()
	assert.Nil(t, err)
	assert.NotNil(t, cOld)
	cNew, err := resetRootKey()
	assert.Nil(t, err)
	assert.NotNil(t, cNew)
	assert.NotEqual(t, cOld.CryptComponent, cNew.CryptComponent)
	util.RemovePath(meta.CipherFilePath, meta.RootFolderPath, rootFolderBak, cipherFileBak)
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
	util.RemovePath(meta.CipherFilePath, meta.RootFolderPath)
}
