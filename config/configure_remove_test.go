// Copyright (c) Huawei Technologies Co., Ltd. 2022-2022. All rights reserved.
package config

import (
	"github.com/stretchr/testify/assert"
	"hwcloudcli/meta"
	"strings"
	"testing"
)

func TestSafeDeleteFile(t *testing.T) {
	paramMap := meta.InputParams{ProfileField: &meta.InputParam{Value: "test", HasParsed: true},
		Region:            &meta.InputParam{Value: "cn-north-7", HasParsed: true},
		AccessKey:         &meta.InputParam{Value: "TestAK", HasParsed: true},
		SecretKey:         &meta.InputParam{Value: "TestSK", HasParsed: true},
		XAuthTokenWithCli: &meta.InputParam{Value: strings.Repeat("testXAuthToken", 1024), HasParsed: true}}
	err := createAndSaveConfigureForTest(paramMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	removeConfigFiles()
}
