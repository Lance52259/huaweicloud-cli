// Copyright (c) Huawei Technologies Co., Ltd. 2023-2026. All rights reserved.
package securekey

import (
	"encoding/base64"
	"testing"

	"github.com/stretchr/testify/assert"
)

const (
	argonTestPwd  = "test-argon-pwd"
	argonTestPwdA = "test-pwd-a"
	argonTestPwdB = "test-pwd-b"
)

// TestDeriveMasterKeyFromPassword 验证相同密码+salt 派生出相同 MasterKey（确定性）
func TestDeriveMasterKeyFromPassword(t *testing.T) {
	salt, err := GenerateSalt()
	assert.Nil(t, err)
	assert.Equal(t, DefaultSaltLen, len(salt))

	params := DefaultArgon2idParams()
	key1 := DeriveMasterKeyFromPassword([]byte(argonTestPwd), salt, params)
	key2 := DeriveMasterKeyFromPassword([]byte(argonTestPwd), salt, params)

	assert.Equal(t, MasterKeyLen, len(key1))
	assert.Equal(t, key1, key2, "same password+salt should derive same key")
}

// TestDeriveMasterKeyDifferentPassword 验证不同密码派生出不同 MasterKey
func TestDeriveMasterKeyDifferentPassword(t *testing.T) {
	salt, _ := GenerateSalt()
	params := DefaultArgon2idParams()

	key1 := DeriveMasterKeyFromPassword([]byte(argonTestPwdA), salt, params)
	key2 := DeriveMasterKeyFromPassword([]byte(argonTestPwdB), salt, params)

	assert.NotEqual(t, key1, key2, "different passwords should derive different keys")
}

// TestDeriveMasterKeyDifferentSalt 验证相同密码+不同 salt 派生出不同 MasterKey
func TestDeriveMasterKeyDifferentSalt(t *testing.T) {
	salt1, _ := GenerateSalt()
	salt2, _ := GenerateSalt()
	params := DefaultArgon2idParams()

	key1 := DeriveMasterKeyFromPassword([]byte(argonTestPwd), salt1, params)
	key2 := DeriveMasterKeyFromPassword([]byte(argonTestPwd), salt2, params)

	assert.NotEqual(t, key1, key2, "different salts should derive different keys")
}

// TestDeriveMasterKeyLength 验证空密码和单字节密码均能派生出正确长度的 MasterKey
func TestDeriveMasterKeyLength(t *testing.T) {
	salt, _ := GenerateSalt()
	params := DefaultArgon2idParams()

	key := DeriveMasterKeyFromPassword(nil, salt, params)
	assert.Equal(t, MasterKeyLen, len(key))

	key = DeriveMasterKeyFromPassword([]byte("a"), salt, params)
	assert.Equal(t, MasterKeyLen, len(key))
}

// TestGenerateSalt 验证 salt 长度正确且每次生成结果不同
func TestGenerateSalt(t *testing.T) {
	salt1, err := GenerateSalt()
	assert.Nil(t, err)
	assert.Equal(t, DefaultSaltLen, len(salt1))

	salt2, err := GenerateSalt()
	assert.Nil(t, err)
	assert.NotEqual(t, salt1, salt2, "salts should be different each time")
}

// TestGenerateSaltBase64 验证 base64 编码的 salt 能正确解码还原
func TestGenerateSaltBase64(t *testing.T) {
	b64, raw, err := GenerateSaltBase64()
	assert.Nil(t, err)
	assert.Equal(t, DefaultSaltLen, len(raw))

	decoded, err := base64.StdEncoding.DecodeString(b64)
	assert.Nil(t, err)
	assert.Equal(t, raw, decoded)
}

// TestDefaultArgon2idParams 验证默认 Argon2id 参数符合安全标准
func TestDefaultArgon2idParams(t *testing.T) {
	params := DefaultArgon2idParams()
	assert.Equal(t, DefaultTime, params.Time)
	assert.Equal(t, DefaultMemory, params.Memory)
	assert.Equal(t, DefaultThreads, params.Threads)
}

// TestDeriveMasterKeyNilParams 验证 params 为 nil 时自动 fallback 到 DefaultArgon2idParams 并正确派生密钥
func TestDeriveMasterKeyNilParams(t *testing.T) {
	salt, _ := GenerateSalt()
	key := DeriveMasterKeyFromPassword([]byte(argonTestPwd), salt, nil)
	assert.Equal(t, MasterKeyLen, len(key))
}
