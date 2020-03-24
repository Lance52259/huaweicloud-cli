package util

import (
    "fmt"
    "github.com/stretchr/testify/assert"
    "testing"
)

func TestAesEncrypt(t *testing.T) {
    cryptKey := GenerateCryptKey()
    plainText := "helloWord"
    encryptData, err := AesEncrypt([]byte(plainText), GCM, cryptKey)
    assert.Nil(t, err)
    decryptData, err := AesDecrypt(encryptData, GCM, cryptKey)
    assert.Nil(t, err)
    assert.Equal(t, plainText, string(decryptData))
    fmt.Println(decryptData)
}
func TestGenerateCryptKey(t *testing.T) {
    cryptKey1 := GenerateCryptKey()
    cryptKey2 := GenerateCryptKey()
    assert.Equal(t, 32, len(cryptKey1))
    assert.Equal(t, 32, len(cryptKey2))
    assert.NotEqual(t, cryptKey1, cryptKey2)
    assert.NotNil(t, GenerateCryptKey())
}