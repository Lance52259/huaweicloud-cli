// Copyright (c) Huawei Technologies Co., Ltd. 2023-2023. All rights reserved.
package config

import (
	"encoding/json"
	"errors"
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
	SaveTimeRecord()
	timeMessage, err := getTimeRecordMessage()
	assert.Nil(t, err)
	assert.False(t, timeMessage.PromptUpdate.IsZero())
}

func TestIsAlreadyTimeOut(t *testing.T) {
	timeRecordFilePath := filepath.Join(meta.RootPath, meta.TimeRecordFile)
	util.RemovePath(timeRecordFilePath)
	result := IsAlreadyTimeOut()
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
	result = IsAlreadyTimeOut()
	assert.False(t, result)
}

func TestConfirmAccessToNetwork(t *testing.T) {
	assert.True(t, ConfirmAccessToNetwork(&Conf{Configuration: &Configuration{AgreePrivacy: util.TrueStr}}))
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
	assert.True(t, ConfirmAccessToNetwork(&Conf{Configuration: &Configuration{AgreePrivacy: util.FalseStr}}))

	err = os.Setenv("STACK", "hcloud-toolkit")
	assert.Nil(t, err)
	assert.True(t, ConfirmAccessToNetwork(&Conf{Configuration: &Configuration{AgreePrivacy: util.FalseStr}}))

	err = os.Unsetenv("STACK")
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.False(t, ConfirmAccessToNetwork(&Conf{Configuration: &Configuration{AgreePrivacy: util.FalseStr}}))

	util.Environment = "intl"
	assert.False(t, ConfirmAccessToNetwork(&Conf{Configuration: &Configuration{AgreePrivacy: util.FalseStr}}))
	util.Environment = "beta"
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

func TestSetAgreePrivacy(t *testing.T) {
	conf := &Conf{
		Configuration: &Configuration{},
		ConfigureErr:  errors.New(util.GetMessageWithOneParam(util.MSG_CONFIG_CONFIGURATION_NOT_EXIST_ERROR, util.CliShortName)),
	}
	SetAgreePrivacy(conf)
	assert.Equal(t, util.TrueStr, conf.Configuration.AgreePrivacy)
	conf.ConfigureErr = errors.New("test")
	SetAgreePrivacy(conf)
	assert.Equal(t, util.FalseStr, conf.Configuration.AgreePrivacy)
}

func TestResetPromptNetwork(t *testing.T) {
	timeRecordFile := TimeRecordFile{PromptNetwork: time.Now()}
	timeBytes, err := json.Marshal(timeRecordFile)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	path := filepath.Join(meta.RootPath, meta.TimeRecordFile)
	err = ioutil.WriteFile(path, timeBytes, 0600)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	resetPromptNetwork()
	timeRecordFile, err = getTimeRecordMessage()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.True(t, timeRecordFile.PromptNetwork.IsZero())
}
