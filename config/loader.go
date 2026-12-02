// Package config
// Copyright (c) 2026 Huawei Technologies Co., Ltd.
package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"regexp"

	"hwcloudcli/common"
	"hwcloudcli/util"
)

var (
	ErrConfigParseError = errors.New("config file parse error")
)

type Loader struct {
	configPath string
	fileReader func(string) ([]byte, error)
}

func NewLoader(configPath string) *Loader {
	return &Loader{
		configPath: configPath,
		fileReader: os.ReadFile,
	}
}

func (l *Loader) Load() (*configuration, error) {
	data, err := l.fileReader(l.configPath)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrConfigParseError, err)
	}

	var cfg configuration
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrConfigParseError, err)
	}

	cfg.LegacyEncrypted = detectLegacyEncryptedConfig(data)
	return &cfg, nil
}

func (l *Loader) SetFileReader(reader func(string) ([]byte, error)) {
	l.fileReader = reader
}

// legacyV1Probe V1 最初加密版本在配置顶层遗留的加密开关与组件字段
type legacyV1Probe struct {
	AuthEncrypt string `json:"authEncrypt"`
	LocalDea    string `json:"localDea"`
	Nonce       string `json:"nonce"`
}

// detectLegacyEncryptedConfig 嗅探配置文件是否为最初加密版本(V1)格式
// V1 特征: 顶层存在 authEncrypt="true" 开关与 V1 特有的 localDea/nonce 加密组件字段
// 兜底: 配置被 set 过非AK/SK参数导致遗留标记被抹掉时, 依据AK/SK形态识别残留密文
func detectLegacyEncryptedConfig(data []byte) bool {
	var probe legacyV1Probe
	if err := json.Unmarshal(data, &probe); err != nil {
		return false
	}
	if probe.AuthEncrypt == util.TrueStr && (probe.LocalDea != util.NullString || probe.Nonce != util.NullString) {
		return true
	}
	var cfg configuration
	if err := json.Unmarshal(data, &cfg); err != nil {
		return false
	}
	return legacyV1SensitiveLooksEncrypted(&cfg)
}

// legacyV1SensitiveLooksEncrypted 依据AK/SK形态识别V1加密残留: AK/SK是base64密文而非20/40位字母数字明文
func legacyV1SensitiveLooksEncrypted(cfg *configuration) bool {
	for i := range cfg.Profiles {
		p := &cfg.Profiles[i]
		if p.AuthMode != common.AkSk {
			continue
		}
		if len(p.AccessKeyId) > 0 && !isPlainTextAK(p.AccessKeyId) {
			return true
		}
		if len(p.SecretAccessKey) > 0 && !isPlainTextSK(p.SecretAccessKey) {
			return true
		}
	}
	return false
}

var (
	plainTextAKRegexp = regexp.MustCompile(`^[a-zA-Z0-9]{20}$`)
	plainTextSKRegexp = regexp.MustCompile(`^[a-zA-Z0-9]{40}$`)
)

func isPlainTextAK(ak string) bool {
	return plainTextAKRegexp.MatchString(ak)
}

func isPlainTextSK(sk string) bool {
	return plainTextSKRegexp.MatchString(sk)
}
