// Copyright (c) Huawei Technologies Co., Ltd. 2020-2020. All rights reserved.
package util

import (
    "fmt"
    "github.com/stretchr/testify/assert"
    "testing"
)

func TestAesEncrypt(t *testing.T) {
    cryptKey, err := GenerateCryptKey()
    assert.Nil(t, err)
    nonceStr, err := GenerateCryptKey()
    assert.Nil(t, err)
    plainText := "helloWord"
    encryptData, err := AesEncrypt([]byte(plainText), GCM, cryptKey, nonceStr)
    assert.Nil(t, err)
    decryptData, err := AesDecrypt(encryptData, GCM, cryptKey, nonceStr)
    assert.Nil(t, err)
    assert.Equal(t, plainText, string(decryptData))
    fmt.Println(decryptData)
}

func TestGenerateCryptKey(t *testing.T) {
    cryptKey1, err := GenerateCryptKey()
    assert.Nil(t, err)
    cryptKey2, err := GenerateCryptKey()
    assert.Nil(t, err)
    assert.Equal(t, 32, len(cryptKey1))
    assert.Equal(t, 32, len(cryptKey2))
    assert.NotEqual(t, cryptKey1, cryptKey2)
}

func TestCreateCryptKey(t *testing.T) {
    root := [4]string{
        "test1",
        "test2",
        "test3",
        "test4",
    }
    nonceStr, err := GenerateCryptKey()
    assert.Nil(t, err)
    value := CreateCryptKey(root, nonceStr)
    assert.True(t, len(value) > 0)
}

func TestXorEncodeStr(t *testing.T) {
    value := xorEncodeStr("test1", "testAtestB")
    assert.True(t, len(value) > 0)
    value = xorEncodeStr(NullString, "testAtestB")
    assert.True(t, len(value) == 0)
}

func TestGenerateRandomData(t *testing.T) {
    value, err := GenerateRandomData(1)
    assert.Nil(t, err)
    assert.True(t, len(value) == 1)
    value, err = GenerateRandomData(4)
    assert.Nil(t, err)
    assert.True(t, len(value) == 4)
}
