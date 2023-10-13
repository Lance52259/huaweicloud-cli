// Copyright (c) Huawei Technologies Co., Ltd. 2022-2022. All rights reserved.
package config

import (
	"github.com/stretchr/testify/assert"
	"hwcloudcli/common"
	"strings"
	"testing"
)

func TestSafeDeleteFile(t *testing.T) {
	paramMap := common.InputParams{ProfileField: &common.InputParam{Value: "test", HasParsed: true},
		Region:            &common.InputParam{Value: "cn-north-7", HasParsed: true},
		AccessKey:         &common.InputParam{Value: "TestAK", HasParsed: true},
		SecretKey:         &common.InputParam{Value: "TestSK", HasParsed: true},
		XAuthTokenWithCli: &common.InputParam{Value: strings.Repeat("testXAuthToken", 1024), HasParsed: true}}
	err := createAndSaveConfigureForTest(paramMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	removeConfigFiles()
}
