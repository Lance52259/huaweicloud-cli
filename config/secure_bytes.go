// Copyright (c) 2026 Huawei Technologies Co., Ltd.
package config

import "encoding/json"

type SecureBytes []byte

func (s SecureBytes) MarshalJSON() ([]byte, error) {
	if len(s) == 0 {
		return json.Marshal(nil)
	}
	return json.Marshal(string(s))
}

func (s *SecureBytes) UnmarshalJSON(data []byte) error {
	var str string
	if err := json.Unmarshal(data, &str); err != nil {
		return err
	}
	*s = []byte(str)
	return nil
}

func copyBytes(b []byte) []byte {
	if b == nil {
		return nil
	}
	cp := make([]byte, len(b))
	copy(cp, b)
	return cp
}
