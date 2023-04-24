// Copyright (c) Huawei Technologies Co., Ltd. 2020-2022. All rights reserved.
package util

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestAesEncrypt(t *testing.T) {
	cryptKey, err := GenerateRandomData(WorkCrypterLen)
	assert.Nil(t, err)
	nonceStr, err := GenerateRandomData(WorkCrypterLen)
	assert.Nil(t, err)
	text := "helloWord"
	enData, err := AesEncrypt([]byte(text), []byte(cryptKey), []byte(nonceStr), GCM)
	assert.Nil(t, err)
	deData, err := AesDecrypt(enData, []byte(cryptKey), []byte(nonceStr), GCM)
	assert.Nil(t, err)
	assert.Equal(t, text, string(deData))
	_, err = AesDecrypt([]byte(text), []byte(cryptKey), []byte(nonceStr), GCM)
	assert.NotNil(t, err)
	if err != nil {
		assert.EqualError(t, err, GetMessageWithOneParam(MSG_CONFIG_READ_FILE_ERROR, GetMessageWithOneParam(MSG_CONFIG_DESTROYED_ERROR, CliShortName)))
	}
	enData, err = AesEncrypt([]byte(text), []byte(cryptKey), []byte(nonceStr), "test")
	assert.Nil(t, err)
	assert.Equal(t, text, string(deData))
}

func TestAesGcmEncrypt(t *testing.T) {
	_, err := AesGcmEncrypt([]byte(NullString), []byte(NullString), []byte(NullString))
	assert.NotNil(t, err)
	if err != nil {
		assert.EqualError(t, err, "input text is empty")
	}
}

func TestAesGcmDecrypt(t *testing.T) {
	_, err := AesGcmDecrypt([]byte(NullString), []byte(NullString), []byte(NullString))
	assert.NotNil(t, err)
	if err != nil {
		assert.EqualError(t, err, "cryptData is empty")
	}
}

func TestCreateCryptKey(t *testing.T) {
	root := [4]string{
		"test1",
		"test2",
		"test3",
		"test4",
	}
	nonceStr, err := GenerateRandomData(WorkCrypterLen)
	assert.Nil(t, err)
	value := CreateCryptKey(root, nonceStr)
	assert.True(t, len(value) > 0)
}

func TestXorEncodeStr(t *testing.T) {
	value := xorEncodeStr("test1", "testAtestB")
	assert.True(t, len(value) > 0)
	value = xorEncodeStr(NullString, "testAtestB")
	assert.True(t, len(value) == 0)
	value = xorEncodeStr("test1", NullString)
	assert.Equal(t, NullString, value)
}

func TestGenerateRandomData(t *testing.T) {
	value, err := GenerateRandomData(1)
	assert.Nil(t, err)
	assert.True(t, len(value) == 1)
	value, err = GenerateRandomData(4)
	assert.Nil(t, err)
	assert.True(t, len(value) == 4)
}
