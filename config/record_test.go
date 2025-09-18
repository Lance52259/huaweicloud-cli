// Copyright (c) Huawei Technologies Co., Ltd. 2023-2025. All rights reserved.
package config

import (
	"encoding/json"
	"errors"
	"github.com/stretchr/testify/assert"
	"hwcloudcli/common"
	"hwcloudcli/util"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestSaveTimeRecord(t *testing.T) {
	util.RemovePath(filepath.Join(common.RootPath, common.TimeRecordFile))
	SaveTimeRecord()
	timeMessage, err := getTimeRecordMessage()
	assert.Nil(t, err)
	assert.False(t, timeMessage.PromptUpdate.IsZero())
	assert.True(t, timeMessage.PromptNetwork.IsZero())
	util.RemovePath(filepath.Join(common.RootPath, common.TimeRecordFile))
}

func TestIsAlreadyTimeOut(t *testing.T) {
	util.RemovePath(filepath.Join(common.RootPath, common.TimeRecordFile))
	result := IsAlreadyTimeOut()
	assert.True(t, result)
	err := createTimeRecordForTest("update")
	assert.Nil(t, err)
	if err != nil {
		return
	}
	result = IsAlreadyTimeOut()
	assert.False(t, result)
	util.RemovePath(filepath.Join(common.RootPath, common.TimeRecordFile))
}

func TestConfirmAccessToNetwork(t *testing.T) {
	assert.True(t, ConfirmAccessToNetwork(&Conf{Configuration: &configuration{AgreePrivacy: util.TrueStr}}))
	file := filepath.Join(common.RootPath, common.TimeRecordFile)
	util.RemovePath(file)
	assert.False(t, ConfirmAccessToNetwork(&Conf{Configuration: &configuration{AgreePrivacy: util.FalseStr}}))
	util.Station = "intl"
	assert.False(t, ConfirmAccessToNetwork(&Conf{Configuration: &configuration{AgreePrivacy: util.FalseStr}}))
	util.Station = "cn"
}

func TestSetAgreePrivacyByTimeRecord_Nil(t *testing.T) {
	conf := &Conf{Configuration: &configuration{}, GetErr: nil}
	SetAgreePrivacyByTimeRecord(conf)
	assert.Equal(t, util.NullString, conf.Configuration.AgreePrivacy)
}

func TestSetAgreePrivacyByTimeRecord_Not_Exist_Error_And_No_Time_Record(t *testing.T) {
	conf := &Conf{
		Configuration: &configuration{},
		GetErr:        errors.New(util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName)),
	}
	SetAgreePrivacyByTimeRecord(conf)
	assert.Equal(t, util.FalseStr, conf.Configuration.AgreePrivacy)
}

func TestSetAgreePrivacyByTimeRecord_Not_Exist_Error_And_Has_Time_Record(t *testing.T) {
	conf := &Conf{
		Configuration: &configuration{},
		GetErr:        errors.New(util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName)),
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
	util.RemovePath(filepath.Join(common.RootPath, common.TimeRecordFile))
	util.RemovePath(common.RootFolderPath, common.CipherFilePath, common.ConfigPath)
}

func TestSetAgreePrivacyByTimeRecord_Other_Exist_Error_And_No_Time_Record(t *testing.T) {
	conf := &Conf{Configuration: &configuration{}, GetErr: errors.New("test")}
	SetAgreePrivacyByTimeRecord(conf)
	assert.Equal(t, util.FalseStr, conf.Configuration.AgreePrivacy)
}

func TestSetAgreePrivacyByTimeRecord_Other_Exist_Error_And_Has_Time_Record(t *testing.T) {
	conf := &Conf{Configuration: &configuration{}, GetErr: errors.New("test")}
	err := createTimeRecordForTest("network")
	assert.Nil(t, err)
	assert.True(t, hasAgreePrivacy())
	if err != nil {
		return
	}
	SetAgreePrivacyByTimeRecord(conf)
	assert.Equal(t, util.TrueStr, conf.Configuration.AgreePrivacy)
	assert.True(t, hasAgreePrivacy())
	util.RemovePath(filepath.Join(common.RootPath, common.TimeRecordFile))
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
	timeRecordFilePath := filepath.Join(common.RootPath, common.TimeRecordFile)
	return os.WriteFile(timeRecordFilePath, reportBytes, 0600)
}

func TestIsAgreePrivacy(t *testing.T) {
	conf := &Conf{Configuration: &configuration{}, GetErr: nil}
	util.Station = "pcloud"
	flag := isAgreePrivacy(conf)
	assert.True(t, flag)
	util.Station = "cn"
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
	util.RemovePath(filepath.Join(common.RootPath, common.TimeRecordFile))
}
