// Copyright (c) 2026 Huawei Technologies Co., Ltd.
package config

import (
	"hwcloudcli/util"
)

// createTestConfiguration creates a default configuration stub used by tests
// that need a valid in-memory configuration. AK/SK are stored as plaintext.
func createTestConfiguration() *configuration {
	return &configuration{
		Language:     util.GetOsLang(),
		AgreePrivacy: GetAgreePrivacyByEnv(),
		Warning:      util.TrueStr,
	}
}
