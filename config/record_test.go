// Copyright (c) 2026 Huawei Technologies Co., Ltd.
package config

import (
	"bufio"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"hwcloudcli/common"
	"hwcloudcli/util"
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
	assert.False(t, ConfirmAccessToNetwork(&Conf{Configuration: &configuration{AgreePrivacy: util.FalseStr}}))
}

// TestAskForAgreePrivacy_SaveFailed 验证用户已同意但同意信息落盘失败时,不中断命令执行,
// 仍按"用户已同意"语义继续返回 true,并保留内存中的同意状态
func TestAskForAgreePrivacy_SaveFailed(t *testing.T) {
	oldStdin := os.Stdin
	var oldStdinReader *bufio.Reader
	oldConfigPath := common.ConfigPath
	defer func() {
		os.Stdin = oldStdin
		util.SetStdinReader(oldStdinReader)
		common.ConfigPath = oldConfigPath
	}()
	r, w, err := os.Pipe()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	defer func() {
		if err := r.Close(); err != nil {
			t.Logf("close pipe reader failed: %v", err)
		}
	}()
	os.Stdin = r
	oldStdinReader = util.SetStdinReader(bufio.NewReaderSize(r, 4096))
	_, err = w.WriteString("y\n")
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Nil(t, w.Close())
	// 将配置文件路径指向不存在的目录,使 saveConfiguration 必然失败
	common.ConfigPath = filepath.Join(common.RootPath, "no_such_dir", "config.json")

	conf := &Conf{Configuration: &configuration{}}
	assert.NotPanics(t, func() {
		assert.True(t, askForAgreePrivacy(conf))
	})
	assert.Equal(t, util.TrueStr, conf.Configuration.AgreePrivacy)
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
	util.RemovePath(common.ConfigPath)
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
