// Copyright (c) Huawei Technologies Co., Ltd. 2023-2023. All rights reserved.
package util

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestCreateCryptKey(t *testing.T) {
	root := [4]string{"test1", "test2", "test3", "test4"}
	nonceStr, err := GenerateRandomData(GCMNonceLen)
	assert.Nil(t, err)
	value := CreateCryptKey(IntlDea, root, nonceStr)
	assert.Equal(t, GCMNonceLen, len(value))

	nonceStr, err = GenerateRandomData(sm4GCMKeyLen)
	assert.Nil(t, err)
	value = CreateCryptKey(GMDea, root, nonceStr)
	assert.Equal(t, sm4GCMKeyLen, len(value))
}

func TestXorEncodeStr(t *testing.T) {
	msg := "test1"
	target := "testAtestB"
	value := xorEncodeStr(msg, target)
	assert.Equal(t, len(value), len(msg))
	value = xorEncodeStr(NullString, target)
	assert.Equal(t, NullString, value)
	value = xorEncodeStr(msg, NullString)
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

func TestGetDeaEncryptor(t *testing.T) {
	assert.EqualValues(t, NewAesEncryptor(), GetDeaEncryptor(IntlDea))
	assert.EqualValues(t, NewSM4Encryptor(), GetDeaEncryptor(GMDea))
	assert.EqualValues(t, NewAesEncryptor(), GetDeaEncryptor(UnknownDea))
}
