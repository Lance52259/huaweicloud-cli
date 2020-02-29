package util

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestAesEncrypt(t *testing.T) {

	plainText := "helloWord"
	cryptData, err := AesEncrypt([]byte(plainText), GCM)
	assert.Nil(t, err)
	assert.Equal(t, "lq22/ZQOAZA0TQa6kPEGxhxZz6lP+DUcAw==", Base64Encode(cryptData))

	cryptData, err = AesEncrypt([]byte(plainText), CBC)
	assert.Nil(t, err)
	assert.Equal(t, "taNdIKGhFn58IEMQr9Sqjw==", Base64Encode(cryptData))


	cryptData, err = AesEncrypt([]byte(plainText), "")
	assert.Nil(t, err)
	assert.Equal(t, plainText, string(cryptData))
}

func TestAesDecrypt(t *testing.T) {

	cryptData := "lq22/ZQOAZA0TQa6kPEGxhxZz6lP+DUcAw=="
	plainText, err := AesDecrypt(Base64Decode(cryptData), GCM)
	assert.Nil(t, err)
	assert.Equal(t, "helloWord", string(plainText))

	cryptData = "taNdIKGhFn58IEMQr9Sqjw=="
	plainText, err = AesDecrypt(Base64Decode(cryptData), CBC)
	assert.Nil(t, err)
	assert.Equal(t, "helloWord", string(plainText))

	cryptData = "helloWord"
	plainText, err = AesDecrypt([]byte(cryptData), "")
	assert.Nil(t, err)
	assert.Equal(t, "helloWord", string(plainText))
}