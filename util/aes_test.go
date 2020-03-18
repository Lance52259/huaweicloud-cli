package util

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestAesEncrypt(t *testing.T) {
    nonce := "8u2w2v1l2g2n"

	plainText := "helloWord"
	cryptData, err := AesEncrypt([]byte(plainText), GCM, nonce)
	assert.Nil(t, err)
	assert.Equal(t, "lq22/ZQOAZA0TQa6kPEGxhxZz6lP+DUcAw==", Base64Encode(cryptData))

	cryptData, err = AesEncrypt([]byte(plainText), "", nonce)
	assert.Nil(t, err)
	assert.Equal(t, plainText, string(cryptData))
}

func TestAesDecrypt(t *testing.T) {
	nonce := "8u2w2v1l2g2n"

	cryptData := "lq22/ZQOAZA0TQa6kPEGxhxZz6lP+DUcAw=="
	plainText, err := AesDecrypt(Base64Decode(cryptData), GCM, nonce)
	assert.Nil(t, err)
	assert.Equal(t, "helloWord", string(plainText))

	cryptData = "helloWord"
	plainText, err = AesDecrypt([]byte(cryptData), "", nonce)
	assert.Nil(t, err)
	assert.Equal(t, "helloWord", string(plainText))
}