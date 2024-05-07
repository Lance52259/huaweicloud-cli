// Package util
// Copyright (c) Huawei Technologies Co., Ltd. 2023-2024. All rights reserved.
package util

import (
	"fmt"
	"strings"
)

type Dea uint32

// 支持的数据加密算法
const (
	// UnknownDea 未知算法
	UnknownDea Dea = iota
	// IntlDea 国际算法
	IntlDea
	// GMDea 国密算法
	GMDea
)

// 将加密算法转为一个string. E.g. 国密GMAlg转为string类型的gm
func (dea Dea) String() string {
	b, err := dea.MarshalText()
	if err != nil {
		return "unknown"
	}
	return string(b)
}

// UnmarshalText 实现encoding包的TextUnmarshaler接口的方法
func (dea *Dea) UnmarshalText(text []byte) error {
	if !IsElemInSlice(Station, SupportGMStation) {
		// 反序列化时，只在支持配置的站点校验dea字段，其他环境默认赋值国际算法，不校验
		*dea = IntlDea
		return nil
	}
	l, err := ParseDea(string(text))
	if err != nil {
		return fmt.Errorf(GetMessageWithOneParam(MSG_CONFIG_DEA_VALUE_UNSUPPORT_ERROR, CliShortName))
	}
	*dea = l
	return nil
}

// MarshalText 实现encoding包的TextMarshaler接口的方法
func (dea Dea) MarshalText() ([]byte, error) {
	switch dea {
	case IntlDea:
		return []byte("intl"), nil
	case GMDea:
		return []byte("gm"), nil
	default:
		return nil, fmt.Errorf("not a valid local dea: %d", dea)
	}
}

// ParseDea 将一个string类型的加密方式转为DataCryptAlg方式
func ParseDea(alg string) (Dea, error) {
	switch strings.ToLower(alg) {
	case "intl":
		return IntlDea, nil
	case "gm":
		return GMDea, nil
	default:
		return UnknownDea, fmt.Errorf("not a valid local dea: %s", alg)
	}
}

// GetSupportDea 获取支持的dea列表
func GetSupportDea() []Dea {
	return []Dea{IntlDea, GMDea}
}

// GetDeaList 支持的算法集合
func GetDeaList() []string {
	var deaList []string
	for _, dea := range GetSupportDea() {
		deaList = append(deaList, dea.String())
	}
	return deaList
}

func CreateKeyAndNonceByDea(dea Dea) (key, nonce string, err error) {
	key, err = GenerateRandomData(GetDeaEncryptor(dea).GetKeyLen())
	if err != nil {
		CLIDebug("Failed to generate key.")
		return
	}
	nonce, err = GenerateRandomData(GetDeaEncryptor(dea).GetNonceLen())
	if err != nil {
		CLIDebug("Failed to generate nonce.")
	}
	return
}
