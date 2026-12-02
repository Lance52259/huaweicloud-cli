// Copyright (c) 2026 Huawei Technologies Co., Ltd.
package config

import (
	"hwcloudcli/util"
)

// SecureString implements pflag.Value, storing sensitive data as []byte
// instead of string to enable secure memory clearing.
type SecureString struct {
	value []byte
}

// String implements pflag.Value.String. Returns empty string to avoid
// leaking credentials in help text or debug output.
func (s *SecureString) String() string {
	return ""
}

// Set implements pflag.Value.Set. Stores the input as []byte.
func (s *SecureString) Set(value string) error {
	s.Clear()
	s.value = []byte(value)
	return nil
}

// Type implements pflag.Value.Type.
func (s *SecureString) Type() string {
	return "string"
}

// Bytes returns a copy of the stored byte slice.
// Caller is responsible for clearing the returned slice.
func (s *SecureString) Bytes() []byte {
	if s.value == nil {
		return nil
	}
	cp := make([]byte, len(s.value))
	copy(cp, s.value)
	return cp
}

// IsEmpty returns true if no value has been set.
func (s *SecureString) IsEmpty() bool {
	return len(s.value) == 0
}

// Clear zeros the stored byte slice and releases the reference.
func (s *SecureString) Clear() {
	util.ClearByteMemory(s.value)
	s.value = nil
}
