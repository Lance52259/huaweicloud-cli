// Copyright (c) 2026 Huawei Technologies Co., Ltd.
package config

import (
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"hwcloudcli/common"
)

// TestSafeDeleteFile 验证 safeDeleteFile 是否正确覆写文件内容并删除文件
func TestSafeDeleteFile(t *testing.T) {
	tmpFile := "test_safe_delete.tmp"
	content := strings.Repeat("sensitive data", 100)
	err := os.WriteFile(tmpFile, []byte(content), 0600)
	assert.Nil(t, err)
	if err != nil {
		return
	}

	_, err = os.Stat(tmpFile)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	safeDeleteFile(tmpFile)
	_, err = os.Stat(tmpFile)
	if err != nil {
		return
	}
	assert.True(t, os.IsNotExist(err), "文件应该已被删除")
}

// TestRemoveConfigFiles 验证 removeConfigFiles 是否正确清理所有配置文件
func TestRemoveConfigFiles(t *testing.T) {
	paramMap := common.InputParams{
		CliProfile:    &common.InputParam{Value: "test", HasParsed: true},
		CliRegion:     &common.InputParam{Value: "cn-north-7", HasParsed: true},
		CliAccessKey:  &common.InputParam{Value: "TestAK", HasParsed: true},
		CliSecretKey:  &common.InputParam{Value: "TestSK", HasParsed: true},
		CliXAuthToken: &common.InputParam{Value: strings.Repeat("testXAuthToken", 1024), HasParsed: true}}
	err := createAndSaveConfigureForTest(paramMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}

	_, err = os.Stat(common.ConfigPath)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	removeConfigFiles()
	_, err = os.Stat(common.ConfigPath)
	if err != nil {
		return
	}
	assert.True(t, os.IsNotExist(err), "配置文件应该已被删除")
}
