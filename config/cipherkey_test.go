package config

import (
        "github.com/stretchr/testify/assert"
        "hwcloudcli/meta"
        "os"
        "testing"
)

func TestCreateCipherKey(t *testing.T) {
        var cipher CipherKey

        cipherKey,err := createCipherKey()
        cipher.CreateTime = cipherKey.CreateTime
        cipher.roots = cipherKey.roots
        cipher.CryptComponent = cipherKey.CryptComponent
        assert.Equal(t, err, nil)
        assert.Equal(t, cipher, cipherKey)
        configPath := meta.GetRootPath() + cipherFile
        cipherRoot := meta.GetRootPath() + cipherRoot
        _ = os.Remove(configPath)
        _ = os.Remove(cipherRoot)
}

func TestLoadCipherKey(t *testing.T) {
        var cipher CipherKey

        cipherKey,err := LoadCipherKey()
        cipher.CreateTime = cipherKey.CreateTime
        cipher.roots = cipherKey.roots
        cipher.CryptComponent = cipherKey.CryptComponent
        assert.Equal(t, err, nil)
        assert.Equal(t, cipher, cipherKey)
        cipherFile := meta.GetRootPath() + cipherFile
        cipherRoot := meta.GetRootPath() + cipherRoot
        _ = os.Remove(cipherFile)
        _ = os.Remove(cipherRoot)
}

func TestGetCipherKey(t *testing.T) {
        var cipher CipherKey
        cipherKey,_ := LoadCipherKey()
        cipherKey,err := getCipherKey()
        cipher.CreateTime = cipherKey.CreateTime
        cipher.roots = cipherKey.roots
        cipher.CryptComponent = cipherKey.CryptComponent
        assert.Equal(t, err, nil)
        assert.Equal(t, cipher, cipherKey)
        configPath := meta.GetRootPath() + cipherFile
        cipherRoot := meta.GetRootPath() + cipherRoot
        removePath(configPath, cipherRoot)
}

func TestRemovePath(t *testing.T) {
        var cipher CipherKey
        cipherKey,err := LoadCipherKey()
        cipher.CreateTime = cipherKey.CreateTime
        cipher.roots = cipherKey.roots
        cipher.CryptComponent = cipherKey.CryptComponent
        assert.Equal(t, err, nil)
        assert.Equal(t, cipher, cipherKey)
        configPath := meta.GetRootPath() + cipherFile
        cipherRoot := meta.GetRootPath() + cipherRoot
        removePath(configPath, cipherRoot)
}

func TestRenamePath(t *testing.T) {
        var cipher CipherKey
        cipherKey,err := LoadCipherKey()
        cipher.CreateTime = cipherKey.CreateTime
        cipher.roots = cipherKey.roots
        cipher.CryptComponent = cipherKey.CryptComponent
        assert.Equal(t, err, nil)
        assert.Equal(t, cipher, cipherKey)
        configPath := meta.GetRootPath() + cipherFile
        cipherRoot := meta.GetRootPath() + cipherRoot
        cipherRootBak := meta.GetRootPath() + cipherRootBak
        renamePath(cipherRoot, cipherRootBak)
        removePath(configPath, cipherRoot)
}








