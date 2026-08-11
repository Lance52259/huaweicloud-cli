// Copyright (c) Huawei Technologies Co., Ltd. 2023-2026. All rights reserved.
package config

import (
	"hwcloudcli/crypto/v2"
	"hwcloudcli/util"
)

// createTestV2Configuration 创建带V2随机密钥的测试配置
func createTestV2Configuration() (*configuration, error) {
	cryptKey, err := v2.GenerateCryptKey(v2.AlgorithmAES256GCM)
	if err != nil {
		return nil, err
	}
	c := &configuration{
		AuthEncrypt:  util.TrueStr,
		Language:     util.GetOsLang(),
		Offline:      util.FalseStr,
		AgreePrivacy: GetAgreePrivacyByEnv(),
		Warning:      util.TrueStr,
	}
	c.setV2Config(cryptKey, v2.AlgorithmAES256GCM)
	return c, nil
}
