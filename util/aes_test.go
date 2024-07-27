// Copyright (c) Huawei Technologies Co., Ltd. 2020-2024. All rights reserved.
package util

import (
	"fmt"
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestNewAesEncryptor(t *testing.T) {
	encryptor := NewAesEncryptor()
	assert.Equal(t, aesGCMKeyLen, encryptor.keyLen)
	assert.Equal(t, GCMNonceLen, encryptor.nonceLen)
}

func TestEncrypt_Aes_Incorrect(t *testing.T) {
	dea := IntlDea
	intlKey, intlNonce, err := CreateKeyAndNonceByDea(dea)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	// 明文错误
	_, err = GetDeaEncryptor(dea).Encrypt([]byte(NullString), []byte(intlKey), []byte(intlNonce))
	EqualError(t, err, "input text is empty")
	// 对称密钥错误
	_, err = GetDeaEncryptor(dea).Encrypt([]byte("helloWord"), []byte(NullString), []byte(intlNonce))
	EqualError(t, err, "crypto/aes: invalid key size 0")
	// 初始向量错误
	_, err = GetDeaEncryptor(dea).Encrypt([]byte("helloWord"), []byte(intlKey), []byte(NullString))
	EqualError(t, err, "cipher: the nonce can't have zero length, or the security of the key will be immediately compromised")
}

func TestDecrypt_Aes_Incorrect(t *testing.T) {
	dea := IntlDea
	intlKey, intlNonce, err := CreateKeyAndNonceByDea(dea)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	encryptText, err := GetDeaEncryptor(dea).Encrypt([]byte(text), []byte(intlKey), []byte(intlNonce))
	assert.Nil(t, err)
	if err != nil {
		return
	}
	deText, err := GetDeaEncryptor(dea).Decrypt(encryptText, []byte(intlKey), []byte(intlNonce))
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, text, string(deText))

	// 密文错误
	_, err = GetDeaEncryptor(dea).Decrypt([]byte(NullString), []byte(intlKey), []byte(intlNonce))
	EqualError(t, err, fmt.Sprint(UseError, GetMessageWithOneParam(MSG_CONFIG_READ_FILE_ERROR, GetMessageWithOneParam(MSG_CONFIG_DESTROYED_ERROR, CliShortName))))
	_, err = GetDeaEncryptor(dea).Decrypt([]byte(text), []byte(intlKey), []byte(intlNonce))
	EqualError(t, err, fmt.Sprint(UseError, GetMessageWithOneParam(MSG_CONFIG_READ_FILE_ERROR, GetMessageWithOneParam(MSG_CONFIG_DESTROYED_ERROR, CliShortName))))
	_, err = GetDeaEncryptor(dea).Decrypt(append([]byte{encryptText[0] + 1}, encryptText[1:]...), []byte(intlKey), []byte(intlNonce))
	EqualError(t, err, fmt.Sprint(UseError, GetMessageWithOneParam(MSG_CONFIG_READ_FILE_ERROR, GetMessageWithOneParam(MSG_CONFIG_DESTROYED_ERROR, CliShortName))))
	_, err = GetDeaEncryptor(dea).Decrypt(append(encryptText[:len(encryptText)-1], encryptText[len(encryptText)-1]+1), []byte(intlKey), []byte(intlNonce))
	EqualError(t, err, fmt.Sprint(UseError, GetMessageWithOneParam(MSG_CONFIG_READ_FILE_ERROR, GetMessageWithOneParam(MSG_CONFIG_DESTROYED_ERROR, CliShortName))))
	// 对称密钥错误
	_, err = GetDeaEncryptor(dea).Decrypt(encryptText, []byte(NullString), []byte(intlNonce))
	EqualError(t, err, fmt.Sprint(UseError, GetMessageWithOneParam(MSG_CONFIG_READ_FILE_ERROR, GetMessageWithOneParam(MSG_CONFIG_DESTROYED_ERROR, CliShortName))))
	_, err = GetDeaEncryptor(dea).Decrypt(encryptText, append([]byte{intlKey[0] + 1}, intlKey[1:]...), []byte(intlNonce))
	EqualError(t, err, fmt.Sprint(UseError, GetMessageWithOneParam(MSG_CONFIG_READ_FILE_ERROR, GetMessageWithOneParam(MSG_CONFIG_DESTROYED_ERROR, CliShortName))))
	_, err = GetDeaEncryptor(dea).Decrypt(encryptText, append([]byte(intlKey[:len(intlKey)-1]), intlKey[len(intlKey)-1]+1), []byte(intlNonce))
	EqualError(t, err, fmt.Sprint(UseError, GetMessageWithOneParam(MSG_CONFIG_READ_FILE_ERROR, GetMessageWithOneParam(MSG_CONFIG_DESTROYED_ERROR, CliShortName))))
	// 初始向量错误
	_, err = GetDeaEncryptor(dea).Decrypt(encryptText, []byte(intlKey), []byte(NullString))
	EqualError(t, err, fmt.Sprint(UseError, GetMessageWithOneParam(MSG_CONFIG_READ_FILE_ERROR, GetMessageWithOneParam(MSG_CONFIG_DESTROYED_ERROR, CliShortName))))
	_, err = GetDeaEncryptor(dea).Decrypt(encryptText, []byte(intlKey), append([]byte{intlNonce[0] + 1}, intlNonce[1:]...))
	EqualError(t, err, fmt.Sprint(UseError, GetMessageWithOneParam(MSG_CONFIG_READ_FILE_ERROR, GetMessageWithOneParam(MSG_CONFIG_DESTROYED_ERROR, CliShortName))))
	_, err = GetDeaEncryptor(dea).Decrypt(encryptText, []byte(intlKey), append([]byte(intlNonce[:len(intlNonce)-1]), intlNonce[len(intlNonce)-1]+1))
	EqualError(t, err, fmt.Sprint(UseError, GetMessageWithOneParam(MSG_CONFIG_READ_FILE_ERROR, GetMessageWithOneParam(MSG_CONFIG_DESTROYED_ERROR, CliShortName))))

}

func TestDecrypt_Aes(t *testing.T) {
	dea := IntlDea
	intlKey, intlNonce, err := CreateKeyAndNonceByDea(dea)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	testMsgList := []string{"helloWord", "1234567890abcdef", "1234567890abcdefg"}
	for _, msg := range testMsgList {
		enText, err := GetDeaEncryptor(dea).Encrypt([]byte(msg), []byte(intlKey), []byte(intlNonce))
		assert.Nil(t, err)
		if err != nil {
			return
		}
		deText, err := GetDeaEncryptor(dea).Decrypt(enText, []byte(intlKey), []byte(intlNonce))
		assert.Nil(t, err)
		if err != nil {
			return
		}
		assert.Equal(t, msg, string(deText))
	}
}

func TestGcmEncrypt_Aes(t *testing.T) {
	_, err := NewAesEncryptor().gcmEncrypt([]byte(NullString), []byte(NullString), []byte(NullString))
	EqualError(t, err, "input text is empty")
}

func TestGcmDecrypt_Aes(t *testing.T) {
	_, err := NewAesEncryptor().gcmDecrypt([]byte(NullString), []byte(NullString), []byte(NullString))
	EqualError(t, err, "cryptData is empty")
}

func TestGetKeyLen_Aes(t *testing.T) {
	assert.Equal(t, aesGCMKeyLen, NewAesEncryptor().GetKeyLen())
}

func TestGetNonceLen_Aes(t *testing.T) {
	assert.Equal(t, GCMNonceLen, NewAesEncryptor().GetNonceLen())
}
