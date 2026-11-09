// Copyright (c) 2026 Huawei Technologies Co., Ltd.
package config

import (
	"github.com/stretchr/testify/assert"
	"hwcloudcli/common"
	"strings"
	"testing"
)

func TestSafeDeleteFile(t *testing.T) {
	paramMap := common.InputParams{ProfileOldParam: &common.InputParam{Value: "test", HasParsed: true},
		RegionOldParam:    &common.InputParam{Value: "cn-north-7", HasParsed: true},
		AccessKeyOldParam: &common.InputParam{Value: "TestAK", HasParsed: true},
		SecretKeyOldParam: &common.InputParam{Value: "TestSK", HasParsed: true},
		XAuthTokenParam:   &common.InputParam{Value: strings.Repeat("testXAuthToken", 1024), HasParsed: true}}
	err := createAndSaveConfigureForTest(paramMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	removeConfigFiles()
}
