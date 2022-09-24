// Copyright (c) Huawei Technologies Co., Ltd. 2022-2022. All rights reserved.
package config

import (
	"github.com/stretchr/testify/assert"
	"hwcloudcli/meta"
	"strings"
	"testing"
)

func TestSafeDeleteFile(t *testing.T) {
	paramMap := meta.UserParams{ProfileField: &meta.UserParamValue{Value: "test", HasParsed: true},
		Region:            &meta.UserParamValue{Value: "cn-north-7", HasParsed: true},
		AccessKey:         &meta.UserParamValue{Value: "TestAK", HasParsed: true},
		SecretKey:         &meta.UserParamValue{Value: "TestSK", HasParsed: true},
		XAuthTokenWithCli: &meta.UserParamValue{Value: strings.Repeat("testXAuthToken", 1024), HasParsed: true}}
	_, err := createAndSaveConfigureForTest(paramMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	removeConfigFiles()
}
