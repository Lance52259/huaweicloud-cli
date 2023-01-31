// Copyright (c) Huawei Technologies Co., Ltd. 2021-2022. All rights reserved.
package cli

import (
	"encoding/json"
	"github.com/stretchr/testify/assert"
	"hwcloudcli/meta"
	"hwcloudcli/util"
	"io/ioutil"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestSaveTimeRecord(t *testing.T) {
	util.RemovePath(filepath.Join(meta.RootPath, meta.TimeRecordFile))
	saveTimeRecord(updatePromptType)
	timeMessage, err := getTimeRecordMessage()
	assert.Nil(t, err)
	assert.NotEqual(t, "0001-01-01 00:00:00 +0000 UTC", timeMessage.PromptUpdate.String())
	assert.Equal(t, "0001-01-01 00:00:00 +0000 UTC", timeMessage.PromptNetwork.String())
	saveTimeRecord(networkPromptType)
	timeMessage, err = getTimeRecordMessage()
	assert.Nil(t, err)
	assert.NotEqual(t, "0001-01-01 00:00:00 +0000 UTC", timeMessage.PromptUpdate.String())
	assert.NotEqual(t, "0001-01-01 00:00:00 +0000 UTC", timeMessage.PromptNetwork.String())
}

func TestIsAlreadyTimeOut(t *testing.T) {
	timeRecordFilePath := filepath.Join(meta.RootPath, meta.TimeRecordFile)
	util.RemovePath(timeRecordFilePath)
	result := isAlreadyTimeOut()
	assert.True(t, result)
	reportFile := TimeRecordFile{
		PromptUpdate:  time.Now(),
		PromptNetwork: time.Now(),
	}
	reportBytes, err := json.Marshal(reportFile)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	err = ioutil.WriteFile(timeRecordFilePath, reportBytes, 0600)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	result = isAlreadyTimeOut()
	assert.False(t, result)
}

func TestIsFirstConnectNetwork(t *testing.T) {
	util.RemovePath(filepath.Join(meta.RootPath, meta.TimeRecordFile))
	result := isFirstConnectNetwork()
	assert.True(t, result)

	saveTimeRecord(updatePromptType)
	result = isFirstConnectNetwork()
	assert.True(t, result)

	saveTimeRecord(networkPromptType)
	result = isFirstConnectNetwork()
	assert.False(t, result)
}

func TestConfirmAccessToNetwork(t *testing.T) {
	assert.True(t, ConfirmAccessToNetwork())
	file := filepath.Join(meta.RootPath, meta.TimeRecordFile)
	fileBak := file + ".bak"
	err := os.Rename(file, fileBak)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	defer func() {
		err = os.Rename(fileBak, file)
		assert.Nil(t, err)
	}()
	err = os.Setenv("STACK", "cloudshell")
	assert.Nil(t, err)
	assert.True(t, ConfirmAccessToNetwork())

	err = os.Setenv("STACK", "hcloud-toolkit")
	assert.Nil(t, err)
	assert.True(t, ConfirmAccessToNetwork())

	err = os.Unsetenv("STACK")
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.False(t, ConfirmAccessToNetwork())
}

func TestPromptUpdate(t *testing.T) {
	util.RemovePath(filepath.Join(meta.RootPath, meta.TimeRecordFile))
	saveTimeRecord(networkPromptType)
	timeMessage, err := getTimeRecordMessage()
	assert.Nil(t, err)
	assert.Equal(t, "0001-01-01 00:00:00 +0000 UTC", timeMessage.PromptUpdate.String())
	promptUpdate()
	timeMessage, err = getTimeRecordMessage()
	assert.Nil(t, err)
	if err == nil {
		assert.NotEqual(t, "0001-01-01 00:00:00 +0000 UTC", timeMessage.PromptUpdate.String())
	}
}

func TestGetPrivacyStatementName(t *testing.T) {
	name := getPrivacyStatementName()
	assert.Equal(t, util.GetMessage(util.MSG_PRIVACY_STATEMENT_FOR_DEFAULT_TIP), name)
	util.Environment = "intl"
	name = getPrivacyStatementName()
	assert.Equal(t, util.GetMessage(util.MSG_PRIVACY_STATEMENT_FOR_INTL_TIP), name)
	util.Environment = "g42"
	name = getPrivacyStatementName()
	assert.Equal(t, util.GetMessage(util.MSG_PRIVACY_STATEMENT_FOR_G42_TIP), name)
	util.Environment = "ecloud"
	name = getPrivacyStatementName()
	assert.Equal(t, util.GetMessage(util.MSG_PRIVACY_STATEMENT_FOR_ECLOUD_TIP), name)
	util.Environment = "cae"
	name = getPrivacyStatementName()
	assert.Equal(t, util.GetMessage(util.MSG_PRIVACY_STATEMENT_FOR_CAE_TIP), name)
	util.Environment = "test"
	name = getPrivacyStatementName()
	assert.Equal(t, util.GetMessage(util.MSG_PRIVACY_STATEMENT_FOR_DEFAULT_TIP), name)
	util.Environment = "beta"
}
