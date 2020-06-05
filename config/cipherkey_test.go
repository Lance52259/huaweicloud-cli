package config

import (
        "github.com/stretchr/testify/assert"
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

        deleteCipherKey()
}