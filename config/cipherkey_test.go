// Copyright (c) Huawei Technologies Co., Ltd. 2020-2021. All rights reserved.
package config

import (
    "github.com/sirupsen/logrus"
    "github.com/stretchr/testify/assert"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "os"
    "path/filepath"
    "strings"
    "testing"
)

func TestCreateCipherKey(t *testing.T) {
    err := meta.SetDefaultPath()
    assert.Nil(t, err)
    var cipher CipherKey

    cipherKey, err := createCipherKey()
    assert.Nil(t, err)
    cipher.CreateTime = cipherKey.CreateTime
    cipher.roots = cipherKey.roots
    cipher.CryptComponent = cipherKey.CryptComponent

    assert.Equal(t, cipher, cipherKey)
    cipherRoot := filepath.Join(meta.GetRootPath(), cipherRoot)
    util.RemovePath(cipherRoot)
}

func TestLoadCipherKey(t *testing.T) {
    err := meta.SetDefaultPath()
    assert.Nil(t, err)
    var cipher CipherKey

    cipherFile := filepath.Join(meta.GetRootPath(), cipherFile)
    cipherRoot := filepath.Join(meta.GetRootPath(), cipherRoot)
    if IsPathExist(cipherFile, cipherRoot) {
        util.RemovePath(cipherFile, cipherRoot)
    }

    cipherKey, err := LoadCipherKey()
    assert.Nil(t, err)
    cipher.CreateTime = cipherKey.CreateTime
    cipher.roots = cipherKey.roots
    cipher.CryptComponent = cipherKey.CryptComponent

    assert.Equal(t, cipher, cipherKey)
    util.RemovePath(cipherFile, cipherRoot)
}

func TestGetCipherKey(t *testing.T) {
    err := meta.SetDefaultPath()
    assert.Nil(t, err)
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
    cipherPath := filepath.Join(meta.GetRootPath(), cipherFile)
    cipherRoot := filepath.Join(meta.GetRootPath(), cipherRoot)
    util.RemovePath(cipherPath, cipherRoot)
}

func TestReadRootKeys(t *testing.T) {
    err := meta.SetDefaultPath()
    assert.Nil(t, err)
    cipherKey, _ := LoadCipherKey()

    result, err := readRootKeys(cipherKey)
    assert.Nil(t, err)
    assert.NotNil(t, result)
    configPath := filepath.Join(meta.GetRootPath(), cipherFile)
    cipherRoot := filepath.Join(meta.GetRootPath(), cipherRoot)
    util.RemovePath(configPath, cipherRoot)
}

func TestSaveCipherKey(t *testing.T) {
    err := meta.SetDefaultPath()
    assert.Nil(t, err)
    cipherKey, _ := createCipherKey()

    cipherPath := filepath.Join(meta.GetRootPath(), cipherFile)

    _, err = os.Stat(cipherPath)
    if err != nil {
        assert.True(t, os.IsNotExist(err))
    }

    err = saveCipherKey(cipherKey)
    assert.Nil(t, err)

    _, err = os.Stat(cipherPath)

    if err == nil {
        assert.False(t, os.IsNotExist(err))
    }
}

func TestCreateRootCipher(t *testing.T) {
    err := meta.SetDefaultPath()
    assert.Nil(t, err)
    paths, _, err := createRootCipher()
    assert.Nil(t, err)
    pathList := strings.Split(strings.TrimSuffix(paths.String(),util.Semicolon), util.Semicolon)
    var fullPath string
    for _, path := range pathList {
        fullPath = filepath.Join(meta.GetRootPath(), cipherRoot, path)
        _, err = os.Stat(fullPath)
        if err == nil {
            assert.False(t, os.IsNotExist(err))
        }
    }

    cipherRoot := filepath.Join(meta.GetRootPath(), cipherRoot)
    util.RemovePath(cipherRoot)

}

func TestCreateRootFile(t *testing.T) {
    err := meta.SetDefaultPath()
    assert.Nil(t, err)

    parentPath := filepath.Join(meta.GetRootPath(), cipherRoot)
    _, err = os.Stat(parentPath)
    if err == nil {
        util.RemovePath(parentPath)
    }
    err = os.Mkdir(parentPath, 0777)
    if err == nil {
        err = createRootFile(parentPath, "test", "newFile", util.NullString)

        assert.Nil(t, err)
        fullPath := filepath.Join(parentPath, "test", "newFile")
        _, err = os.Stat(fullPath)
        if err == nil {
            assert.False(t, os.IsNotExist(err))
        }

        util.RemovePath(parentPath)
    }

}
func TestUpdateCipher(t *testing.T) {
    err := meta.SetDefaultPath()
    assert.Nil(t, err)
    if err != nil {
        return
    }
    if util.CliLog == nil {
        util.CliLog = logrus.New()
    }
    util.SetCliLoggerFormat("configure", SetOperation)
    var cipher CipherKey
    cipherFile := filepath.Join(meta.GetRootPath(), cipherFile)
    cipherRoot := filepath.Join(meta.GetRootPath(), cipherRoot)
    if IsPathExist(cipherFile, cipherRoot) {
        util.RemovePath(cipherFile, cipherRoot)
    }

    cipher, err = LoadCipherKey()
    if err == nil {
        cipher.CreateTime = 159
        _ = saveCipherKey(cipher)
        assert.Nil(t, err)
        UpdateCipher()
    }

    if IsPathExist(cipherFile, cipherRoot) {
        util.RemovePath(cipherFile, cipherRoot)
    }

}

func TestResetRootKey(t *testing.T) {
    err := meta.SetDefaultPath()
    assert.Nil(t, err)
    cipherOld, err := LoadCipherKey()
    assert.Nil(t, err)
    assert.NotNil(t, cipherOld)
    cipherNew, err := resetRootKey()
    assert.Nil(t, err)
    assert.NotNil(t, cipherNew)
    assert.NotEqual(t, cipherOld.CryptComponent, cipherNew.CryptComponent)
}

func TestRollback(t *testing.T) {
    err := meta.SetDefaultPath()
    assert.Nil(t, err)
    cipherOld, err := LoadCipherKey()
    assert.Nil(t, err)
    assert.NotNil(t, cipherOld)
    rollback()
    cipherNew, err := LoadCipherKey()
    assert.Nil(t, err)
    assert.NotNil(t, cipherNew)
    assert.NotEqual(t, cipherOld.CryptComponent, cipherNew.CryptComponent)
}
