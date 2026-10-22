// Copyright (c) 2026 Huawei Technologies Co., Ltd.
package config

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSecureStringDefaults(t *testing.T) {
	s := &SecureString{}

	assert.Equal(t, "", s.String(), "String must not leak the secret")
	assert.Equal(t, "string", s.Type())
	assert.Nil(t, s.Bytes())
	assert.True(t, s.IsEmpty())
}

func TestSecureStringSetAndBytes(t *testing.T) {
	s := &SecureString{}

	err := s.Set("super-secret")
	assert.NoError(t, err)

	assert.Equal(t, "", s.String())
	assert.Equal(t, "string", s.Type())
	assert.False(t, s.IsEmpty())
	assert.Equal(t, []byte("super-secret"), s.Bytes())
}

func TestSecureStringBytesIsCopy(t *testing.T) {
	s := &SecureString{}
	assert.NoError(t, s.Set("secret"))

	got := s.Bytes()
	got[0] = 'X'

	assert.Equal(t, []byte("secret"), s.Bytes())
}

func TestSecureStringSetReplacesValue(t *testing.T) {
	s := &SecureString{}
	assert.NoError(t, s.Set("first"))
	assert.NoError(t, s.Set("second"))

	assert.Equal(t, []byte("second"), s.Bytes())
}

func TestSecureStringClear(t *testing.T) {
	s := &SecureString{}
	assert.NoError(t, s.Set("secret"))

	s.Clear()

	assert.True(t, s.IsEmpty())
	assert.Nil(t, s.Bytes())
	assert.Equal(t, "", s.String())
}

func TestSecureStringSetAfterClear(t *testing.T) {
	s := &SecureString{}
	assert.NoError(t, s.Set("first"))
	s.Clear()

	assert.NoError(t, s.Set("third"))
	assert.Equal(t, []byte("third"), s.Bytes())
}
