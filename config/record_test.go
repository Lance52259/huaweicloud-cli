// Copyright (c) Huawei Technologies Co., Ltd. 2023-2023. All rights reserved.
package config

import (
	"encoding/json"
	"errors"
	"github.com/stretchr/testify/assert"
	"hwcloudcli/meta"
	"hwcloudcli/util"
	"io/ioutil"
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
	assert.True(t, timeMessage.PromptNetwork.IsZero())
	util.RemovePath(filepath.Join(meta.RootPath, meta.TimeRecordFile))
}

func TestIsAlreadyTimeOut(t *testing.T) {
	util.RemovePath(filepath.Join(meta.RootPath, meta.TimeRecordFile))
	result := IsAlreadyTimeOut()
	assert.True(t, result)
	err := createTimeRecordForTest("update")
	assert.Nil(t, err)
	if err != nil {
		return
	}
	result = IsAlreadyTimeOut()
	assert.False(t, result)
	util.RemovePath(filepath.Join(meta.RootPath, meta.TimeRecordFile))
}

func TestConfirmAccessToNetwork(t *testing.T) {
	assert.True(t, ConfirmAccessToNetwork(&Conf{Configuration: &Configuration{AgreePrivacy: util.TrueStr}}))
	file := filepath.Join(meta.RootPath, meta.TimeRecordFile)
	util.RemovePath(file)
	assert.False(t, ConfirmAccessToNetwork(&Conf{Configuration: &Configuration{AgreePrivacy: util.FalseStr}}))
	util.Station = "intl"
	assert.False(t, ConfirmAccessToNetwork(&Conf{Configuration: &Configuration{AgreePrivacy: util.FalseStr}}))
	util.Station = "cn"
}

func TestSetAgreePrivacyByTimeRecord(t *testing.T) {
	conf := &Conf{
		Configuration: &Configuration{},
		ConfigureErr:  errors.New(util.GetMessageWithOneParam(util.MSG_CONFIG_CONFIGURATION_NOT_EXIST_ERROR, util.CliShortName)),
	}
	err := createTimeRecordForTest("network")
	assert.Nil(t, err)
	assert.True(t, hasAgreePrivacy())
	if err != nil {
		return
	}
	SetAgreePrivacyByTimeRecord(conf)
	assert.Equal(t, util.TrueStr, conf.Configuration.AgreePrivacy)
	assert.False(t, hasAgreePrivacy())

	conf.ConfigureErr = errors.New("test")
	SetAgreePrivacyByTimeRecord(conf)
	assert.Equal(t, util.FalseStr, conf.Configuration.AgreePrivacy)

	err = createTimeRecordForTest("network")
	assert.Nil(t, err)
	assert.True(t, hasAgreePrivacy())
	if err != nil {
		return
	}
	SetAgreePrivacyByTimeRecord(conf)
	assert.Equal(t, util.TrueStr, conf.Configuration.AgreePrivacy)
	assert.True(t, hasAgreePrivacy())
	util.RemovePath(filepath.Join(meta.RootPath, meta.TimeRecordFile), meta.RootsFilePath, meta.ConfigPath, meta.RootKeyPath)
}

func createTimeRecordForTest(flag string) error {
	reportFile := TimeRecordFile{}
	if flag == "network" {
		reportFile.PromptNetwork = time.Now()
	} else if flag == "update" {
		reportFile.PromptUpdate = time.Now()
	}

	reportBytes, err := json.Marshal(reportFile)
	if err != nil {
		return err
	}
	timeRecordFilePath := filepath.Join(meta.RootPath, meta.TimeRecordFile)
	return ioutil.WriteFile(timeRecordFilePath, reportBytes, 0600)
}

func TestResetPromptNetwork(t *testing.T) {
	err := createTimeRecordForTest("network")
	assert.Nil(t, err)
	assert.True(t, hasAgreePrivacy())
	if err != nil {
		return
	}
	timeRecordFile, err := getTimeRecordMessage()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.False(t, timeRecordFile.PromptNetwork.IsZero())
	resetPromptNetwork()
	timeRecordFile, err = getTimeRecordMessage()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.True(t, timeRecordFile.PromptNetwork.IsZero())
	util.RemovePath(filepath.Join(meta.RootPath, meta.TimeRecordFile))
}
