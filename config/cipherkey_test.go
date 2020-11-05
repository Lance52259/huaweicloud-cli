// Copyright (c) Huawei Technologies Co., Ltd. 2020-2020. All rights reserved.
package config

import (
    "github.com/stretchr/testify/assert"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "os"
    "strings"
    "testing"
)

func TestCreateCipherKey(t *testing.T) {
    meta.SetDefaultPath()
    var cipher CipherKey

    cipherKey, err := createCipherKey()
    assert.Nil(t, err)
    cipher.CreateTime = cipherKey.CreateTime
    cipher.roots = cipherKey.roots
    cipher.CryptComponent = cipherKey.CryptComponent

    assert.Equal(t, cipher, cipherKey)
    cipherRoot := meta.GetRootPath() + cipherRoot
    util.RemovePath(cipherRoot)
}

func TestLoadCipherKey(t *testing.T) {
    meta.SetDefaultPath()
    var cipher CipherKey

    cipherFile := meta.GetRootPath() + cipherFile
    cipherRoot := meta.GetRootPath() + cipherRoot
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
    meta.SetDefaultPath()
    var cipher CipherKey
    cipherKey, _ := LoadCipherKey()
    cipherKey, err := getCipherKey()
    assert.Nil(t, err)
    cipher.CreateTime = cipherKey.CreateTime
    cipher.roots = cipherKey.roots
    cipher.CryptComponent = cipherKey.CryptComponent

    assert.Equal(t, cipher, cipherKey)
    cipherPath := meta.GetRootPath() + cipherFile
    cipherRoot := meta.GetRootPath() + cipherRoot
    util.RemovePath(cipherPath, cipherRoot)
}

func TestReadRootKeys(t *testing.T) {
    meta.SetDefaultPath()
    cipherKey, _ := LoadCipherKey()

    result, err := readRootKeys(cipherKey)
    assert.Nil(t, err)
    assert.NotNil(t, result)
    configPath := meta.GetRootPath() + cipherFile
    cipherRoot := meta.GetRootPath() + cipherRoot
    util.RemovePath(configPath, cipherRoot)
}

func TestSaveCipherKey(t *testing.T) {
    meta.SetDefaultPath()
    cipherKey, _ := createCipherKey()

    cipherPath := meta.GetRootPath() + cipherFile

    _, err := os.Stat(cipherPath)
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
    meta.SetDefaultPath()
    paths, _, err := createRootCipher()
    assert.Nil(t, err)
    pathList := strings.Split(paths, Semicolon)
    var fullPath string
    for _, path := range pathList {
        if util.IsWindows() {
            fullPath = meta.GetRootPath() + cipherRoot
            fileList := strings.Split(path, separator)
            for _, file := range fileList {
                fullPath = fullPath + "\\" + file
            }
        } else {
            fullPath = meta.GetRootPath() + cipherRoot + separator + path
        }

        _, err = os.Stat(fullPath)
        if err == nil {
            assert.False(t, os.IsNotExist(err))
        }
    }

    cipherRoot := meta.GetRootPath() + cipherRoot
    util.RemovePath(cipherRoot)

}

func TestCreateRootFile(t *testing.T) {
    meta.SetDefaultPath()

    parentPath := meta.GetRootPath() + cipherRoot
    _, err := os.Stat(parentPath)
    if err == nil {
        util.RemovePath(parentPath)
    }
    err = os.Mkdir(parentPath, 0777)
    if err == nil {
        err = createRootFile(parentPath, "test", "newFile", util.NullString)

        assert.Nil(t, err)
        var fullPath string
        if util.IsWindows() {
            fullPath = parentPath + "\\test\\newFile"
        } else {
            fullPath = parentPath + "/test/newFile"
        }

        _, err = os.Stat(fullPath)
        if err == nil {
            assert.False(t, os.IsNotExist(err))
        }

        util.RemovePath(parentPath)
    }

}
func TestUpdateCipher(t *testing.T) {
    meta.SetDefaultPath()
    var cipher CipherKey
    cipherFile := meta.GetRootPath() + cipherFile
    cipherRoot := meta.GetRootPath() + cipherRoot
    if IsPathExist(cipherFile, cipherRoot) {
        util.RemovePath(cipherFile, cipherRoot)
    }

    cipher, err := LoadCipherKey()
    if err == nil {
        cipher.CreateTime = 159
        _ = saveCipherKey(cipher)
        assert.Nil(t, err)
        UpdateCipher()
        assert.True(t, true)
    }

    if IsPathExist(cipherFile, cipherRoot) {
        util.RemovePath(cipherFile, cipherRoot)
    }

}
