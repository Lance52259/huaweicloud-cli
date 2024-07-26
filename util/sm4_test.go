// Copyright (c) Huawei Technologies Co., Ltd. 2023-2024. All rights reserved.
package util

import (
	"fmt"
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestNewSM4Encryptor(t *testing.T) {
	encryptor := NewSM4Encryptor()
	assert.Equal(t, sm4GCMKeyLen, encryptor.keyLen)
	assert.Equal(t, GCMNonceLen, encryptor.nonceLen)
}

func TestEncrypt_SM4_Incorrect(t *testing.T) {
	dea := GMDea
	gmKey, gmNonce, err := CreateKeyAndNonceByDea(dea)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	// 明文错误
	_, err = GetDeaEncryptor(dea).Encrypt([]byte(NullString), []byte(gmKey), []byte(gmNonce))
	EqualError(t, err, "input text is empty")
	// 对称密钥错误
	_, err = GetDeaEncryptor(dea).Encrypt([]byte("helloWord"), []byte(NullString), []byte(gmNonce))
	EqualError(t, err, "sm4: invalid key size 0")
	// 初始向量错误
	_, err = GetDeaEncryptor(dea).Encrypt([]byte("helloWord"), []byte(gmKey), []byte(NullString))
	EqualError(t, err, "cipher: the nonce can't have zero length, or the security of the key will be immediately compromised")
}

func TestDecrypt_SM4_Incorrect(t *testing.T) {
	dea := GMDea
	gmKey, gmNonce, err := CreateKeyAndNonceByDea(dea)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	encryptText, err := GetDeaEncryptor(dea).Encrypt([]byte(text), []byte(gmKey), []byte(gmNonce))
	assert.Nil(t, err)
	if err != nil {
		return
	}
	deText, err := GetDeaEncryptor(dea).Decrypt(encryptText, []byte(gmKey), []byte(gmNonce))
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, text, string(deText))
	// 密文错误
	_, err = GetDeaEncryptor(dea).Decrypt([]byte(NullString), []byte(gmKey), []byte(gmNonce))
	EqualError(t, err, fmt.Sprint(UseError, GetMessageWithOneParam(MSG_CONFIG_READ_FILE_ERROR, GetMessageWithOneParam(MSG_CONFIG_DESTROYED_ERROR, CliShortName))))
	_, err = GetDeaEncryptor(dea).Decrypt([]byte(text), []byte(gmKey), []byte(gmNonce))
	EqualError(t, err, fmt.Sprint(UseError, GetMessageWithOneParam(MSG_CONFIG_READ_FILE_ERROR, GetMessageWithOneParam(MSG_CONFIG_DESTROYED_ERROR, CliShortName))))
	_, err = GetDeaEncryptor(dea).Decrypt(append([]byte{encryptText[0] + 1}, encryptText[1:]...), []byte(gmKey), []byte(gmNonce))
	EqualError(t, err, fmt.Sprint(UseError, GetMessageWithOneParam(MSG_CONFIG_READ_FILE_ERROR, GetMessageWithOneParam(MSG_CONFIG_DESTROYED_ERROR, CliShortName))))
	_, err = GetDeaEncryptor(dea).Decrypt(append(encryptText[:len(encryptText)-1], encryptText[len(encryptText)-1]+1), []byte(gmKey), []byte(gmNonce))
	EqualError(t, err, fmt.Sprint(UseError, GetMessageWithOneParam(MSG_CONFIG_READ_FILE_ERROR, GetMessageWithOneParam(MSG_CONFIG_DESTROYED_ERROR, CliShortName))))
	// 对称密钥错误
	_, err = GetDeaEncryptor(dea).Decrypt(encryptText, []byte(NullString), []byte(gmNonce))
	EqualError(t, err, fmt.Sprint(UseError, GetMessageWithOneParam(MSG_CONFIG_READ_FILE_ERROR, GetMessageWithOneParam(MSG_CONFIG_DESTROYED_ERROR, CliShortName))))
	_, err = GetDeaEncryptor(dea).Decrypt(encryptText, append([]byte{gmKey[0] + 1}, gmKey[1:]...), []byte(gmNonce))
	EqualError(t, err, fmt.Sprint(UseError, GetMessageWithOneParam(MSG_CONFIG_READ_FILE_ERROR, GetMessageWithOneParam(MSG_CONFIG_DESTROYED_ERROR, CliShortName))))
	_, err = GetDeaEncryptor(dea).Decrypt(encryptText, append([]byte(gmKey[:len(gmKey)-1]), gmKey[len(gmKey)-1]+1), []byte(gmNonce))
	EqualError(t, err, fmt.Sprint(UseError, GetMessageWithOneParam(MSG_CONFIG_READ_FILE_ERROR, GetMessageWithOneParam(MSG_CONFIG_DESTROYED_ERROR, CliShortName))))
	// 初始向量错误
	_, err = GetDeaEncryptor(dea).Decrypt(encryptText, []byte(gmKey), []byte(NullString))
	EqualError(t, err, fmt.Sprint(UseError, GetMessageWithOneParam(MSG_CONFIG_READ_FILE_ERROR, GetMessageWithOneParam(MSG_CONFIG_DESTROYED_ERROR, CliShortName))))
	_, err = GetDeaEncryptor(dea).Decrypt(encryptText, []byte(gmKey), append([]byte{gmNonce[0] + 1}, gmNonce[1:]...))
	EqualError(t, err, fmt.Sprint(UseError, GetMessageWithOneParam(MSG_CONFIG_READ_FILE_ERROR, GetMessageWithOneParam(MSG_CONFIG_DESTROYED_ERROR, CliShortName))))
	_, err = GetDeaEncryptor(dea).Decrypt(encryptText, []byte(gmKey), append([]byte(gmNonce[:len(gmNonce)-1]), gmNonce[len(gmNonce)-1]+1))
	EqualError(t, err, fmt.Sprint(UseError, GetMessageWithOneParam(MSG_CONFIG_READ_FILE_ERROR, GetMessageWithOneParam(MSG_CONFIG_DESTROYED_ERROR, CliShortName))))
}

func TestEncrypt_Decrypt_SM4_Correct(t *testing.T) {
	dea := GMDea
	gmKey, gmNonce, err := CreateKeyAndNonceByDea(dea)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	testMsgList := []string{"helloWord", "1234567890abcdef", "1234567890abcdefg", "1234567890abcdef1234567890abcde"}
	for _, msg := range testMsgList {
		enText, err := GetDeaEncryptor(dea).Encrypt([]byte(msg), []byte(gmKey), []byte(gmNonce))
		assert.Nil(t, err)
		if err != nil {
			return
		}
		deText, err := GetDeaEncryptor(dea).Decrypt(enText, []byte(gmKey), []byte(gmNonce))
		assert.Nil(t, err)
		if err != nil {
			return
		}
		assert.Equal(t, msg, string(deText))
	}
}

func TestGcmEncrypt_SM4(t *testing.T) {
	_, err := NewSM4Encryptor().gcmEncrypt([]byte(NullString), []byte(NullString), []byte(NullString))
	EqualError(t, err, "input text is empty")
}

func TestGcmDecrypt_SM4(t *testing.T) {
	_, err := NewSM4Encryptor().gcmDecrypt([]byte(NullString), []byte(NullString), []byte(NullString))
	EqualError(t, err, "cryptData is empty")
}

func TestGetKeyLen_SM4(t *testing.T) {
	assert.Equal(t, sm4GCMKeyLen, NewSM4Encryptor().GetKeyLen())
}

func TestGetNonceLen_SM4(t *testing.T) {
	assert.Equal(t, GCMNonceLen, NewSM4Encryptor().GetNonceLen())
}
