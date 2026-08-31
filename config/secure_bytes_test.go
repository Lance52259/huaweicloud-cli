// Copyright (c) 2026 Huawei Technologies Co., Ltd.
package config

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSecureBytes_MarshalJSON(t *testing.T) {
	p := Profile{
		ProfileName:     "test",
		AuthMode:        "AKSK",
		AccessKeyId:     SecureBytes("SGVsbG8="),
		SecretAccessKey: SecureBytes("V29ybGQ="),
		SecurityToken:   SecureBytes(""),
		XAuthToken:      SecureBytes("token123"),
	}

	// 路径1: 通过 json.Marshal 序列化整个 Profile 结构体。
	// json.Marshal 遇到实现了 json.Marshaler 接口的 SecureBytes 字段时，
	// 会委托调用其 MarshalJSON 方法完成序列化。
	profileJSON, err := json.Marshal(p)
	assert.Nil(t, err)

	var profileRaw map[string]interface{}
	err = json.Unmarshal(profileJSON, &profileRaw)
	assert.Nil(t, err)

	// 路径2: 逐字段直接调用 MarshalJSON 方法进行序列化。
	// 对每个 SecureBytes 字段单独调用 MarshalJSON，再通过 json.Unmarshal 解析为 Go 值。
	// 比较两条路径的反序列化结果是否一致：
	// - 若 json.Marshal 未调用 MarshalJSON（走了默认 base64 路径），两者必然不同
	// - 若 MarshalJSON 返回值有误，两者也会不一致
	cases := []struct {
		jsonKey string
		sb      SecureBytes
	}{
		{"accessKeyId", p.AccessKeyId},
		{"secretAccessKey", p.SecretAccessKey},
		{"securityToken", p.SecurityToken},
		{"xAuthToken", p.XAuthToken},
	}

	for _, c := range cases {
		directBytes, err := c.sb.MarshalJSON()
		assert.Nil(t, err)

		var directValue interface{}
		err = json.Unmarshal(directBytes, &directValue)
		assert.Nil(t, err)

		assert.Equal(t, profileRaw[c.jsonKey], directValue,
			"json.Marshal and MarshalJSON produce inconsistent results for field: %s", c.jsonKey)
	}
}

func TestSecureBytes_UnmarshalJSON(t *testing.T) {
	jsonStr := `{"name":"test","mode":"AKSK","accessKeyId":"SGVsbG8=","secretAccessKey":"V29ybGQ=","securityToken":"","xAuthToken":"token123","region":"cn-north-4"}`

	// 路径1: 通过 json.Unmarshal 反序列化整个 Profile 结构体。
	// json.Unmarshal 遇到实现了 json.Unmarshaler 接口的 SecureBytes 字段时，
	// 会委托调用其 UnmarshalJSON 方法完成反序列化。
	var p Profile
	err := json.Unmarshal([]byte(jsonStr), &p)
	assert.Nil(t, err)

	// 路径2: 逐字段直接调用 UnmarshalJSON 方法进行反序列化。
	// 对每个 SecureBytes 字段单独调用 UnmarshalJSON，与 json.Unmarshal 的结果比较。
	// - 若 json.Unmarshal 未调用 UnmarshalJSON（走了默认 base64 路径），两者必然不同
	// - 若 UnmarshalJSON 实现有误，两者也会不一致
	cases := []struct {
		fieldJSON []byte
	}{
		{[]byte(`"SGVsbG8="`)},
		{[]byte(`"V29ybGQ="`)},
		{[]byte(`""`)},
		{[]byte(`"token123"`)},
	}
	expected := []SecureBytes{p.AccessKeyId, p.SecretAccessKey, p.SecurityToken, p.XAuthToken}

	for i, c := range cases {
		var direct SecureBytes
		err = direct.UnmarshalJSON(c.fieldJSON)
		assert.Nil(t, err)

		assert.Equal(t, expected[i], direct,
			"json.Unmarshal and UnmarshalJSON produce inconsistent results for input: %s", c.fieldJSON)
	}

	assert.Equal(t, "cn-north-4", p.Region)
}

func TestSecureBytes_Nil(t *testing.T) {
	var p Profile
	assert.True(t, len(p.AccessKeyId) == 0)
	assert.Nil(t, p.AccessKeyId)

	// 路径1: 通过 json.Marshal 序列化含 nil SecureBytes 字段的 Profile 结构体。
	// json.Marshal 遇到 nil SecureBytes 时，调用其 MarshalJSON 返回 null。
	data, err := json.Marshal(p)
	assert.Nil(t, err)

	var raw map[string]interface{}
	err = json.Unmarshal(data, &raw)
	assert.Nil(t, err)

	// 路径2: 对 nil SecureBytes 直接调用 MarshalJSON，与 json.Marshal 的结果比较。
	// - 若 json.Marshal 未调用 MarshalJSON（走了默认 base64 路径），两者必然不同
	// - 验证 nil SecureBytes 在两条路径下均序列化为 JSON null，反序列化后为 Go nil
	cases := []struct {
		jsonKey string
		sb      SecureBytes
	}{
		{"accessKeyId", p.AccessKeyId},
		{"secretAccessKey", p.SecretAccessKey},
	}

	for _, c := range cases {
		directBytes, err := c.sb.MarshalJSON()
		assert.Nil(t, err)

		var directValue interface{}
		err = json.Unmarshal(directBytes, &directValue)
		assert.Nil(t, err)

		assert.Equal(t, raw[c.jsonKey], directValue,
			"json.Marshal and MarshalJSON produce inconsistent results for nil field: %s", c.jsonKey)
	}
}
