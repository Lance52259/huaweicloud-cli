// Copyright (c) Huawei Technologies Co., Ltd. 2021-2022. All rights reserved.
package cli

import (
	"encoding/json"
	"hwcloudcli/config"
	"hwcloudcli/meta"
	"hwcloudcli/model"
	"hwcloudcli/system"
	"hwcloudcli/util"
	"io"
	"io/ioutil"
	"path/filepath"
	"strings"
	"time"
)

type TimeRecordFile struct {
	PromptUpdate  time.Time `json:"prompt_update,omitempty"`
	PromptNetwork time.Time `json:"prompt_network,omitempty"`
}

type promptType string

const (
	updatePromptType  promptType = "MT_UPDATE"
	networkPromptType promptType = "MT_NETWORK"
)

func isAlreadyTimeOut() bool {
	today := time.Now()
	compareTime := time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, today.Location())

	timeRecordFile, err := getTimeRecordMessage()
	if err != nil {
		return true
	}
	return timeRecordFile.PromptUpdate.Before(compareTime)
}

func help(command *model.Command, write io.Writer) {
	printHelpInfo(command, write)
}

func getTimeRecordMessage() (TimeRecordFile, error) {
	var timeRecordFile TimeRecordFile
	filePath := filepath.Join(meta.RootPath, meta.TimeRecordFile)
	b, err := ioutil.ReadFile(filePath)
	if err != nil {
		return timeRecordFile, err
	}
	err = json.Unmarshal(b, &timeRecordFile)
	return timeRecordFile, err
}

func saveTimeRecord(messageType promptType) {
	timeRecordFile, err := getTimeRecordMessage()
	if err != nil {
		timeRecordFile = TimeRecordFile{}
	}
	if messageType == updatePromptType {
		timeRecordFile.PromptUpdate = time.Now()
	} else if messageType == networkPromptType {
		timeRecordFile.PromptNetwork = time.Now()
	} else {
		return
	}
	timeBytes, err := json.Marshal(timeRecordFile)
	if err != nil {
		return
	}
	path := filepath.Join(meta.RootPath, meta.TimeRecordFile)
	err = ioutil.WriteFile(path, timeBytes, 0600)
	if err != nil {
		return
	}
}

func isFirstConnectNetwork() bool {
	recordMessage, err := getTimeRecordMessage()
	if err != nil {
		return true
	}
	return recordMessage.PromptNetwork.IsZero()
}

// 跟用户确认是否联网
func isConnectNetwork() bool {
	input, err := util.ReadUserConfirm()
	if err != nil {
		util.Errorln(util.UseTagError(util.GetMessage(util.MSG_INVALID_PARAMETER)))
		return false
	}
	if !input {
		return false
	}
	util.CliLogWarning(util.GetMessageWithOneParam(util.MSG_CONNECT_NETWORK_TIP, util.CliName))
	saveTimeRecord(networkPromptType)
	return true
}

func getPrivacyStatementName() string {
	if util.IsIntlEnvironment() {
		return util.GetMessage(util.MSG_PRIVACY_STATEMENT_FOR_INTL_TIP)
	} else if util.IsG42Environment() {
		return util.GetMessage(util.MSG_PRIVACY_STATEMENT_FOR_G42_TIP)
	} else if util.IsECloudEnvironment() {
		return util.GetMessage(util.MSG_PRIVACY_STATEMENT_FOR_ECLOUD_TIP)
	} else if util.IsCaeEnvironment() {
		return util.GetMessage(util.MSG_PRIVACY_STATEMENT_FOR_CAE_TIP)
	}
	return util.GetMessage(util.MSG_PRIVACY_STATEMENT_FOR_DEFAULT_TIP)
}

// 首次联网前确认
func ConfirmAccessToNetwork() bool {
	if util.CheckCloudShell() || util.CheckHcloudToolkit() || !isFirstConnectNetwork() {
		return true
	}
	// 不同环境提示不同信息
	if util.IsCnEnvironment() {
		util.WarnWithOutLineWrap(util.GetMessageWithTwoParam(util.MSG_FIRST_TIME_NETWORK_PROMPT_CH_TIP, util.CliName, privacyStatementUrl))
	} else {
		util.WarnWithOutLineWrap(util.GetMessageWithThreeParam(util.MSG_FIRST_TIME_NETWORK_PROMPT_TIP, util.CliName, getPrivacyStatementName(), privacyStatementUrl))
	}
	return isConnectNetwork()
}

func promptUpdate() {
	if !util.InteractiveMode && isAlreadyTimeOut() {
		tempReadTimeout := config.TimeoutMap[config.ReadTimeout]
		tempConnectTimeout := config.TimeoutMap[config.ConnectTimeout]
		config.TimeoutMap[config.ReadTimeout] = time.Second
		config.TimeoutMap[config.ConnectTimeout] = 500 * time.Millisecond
		if latestVersion, err := system.GetLatestVersion(); err == nil {
			if !strings.EqualFold(util.CliVersion, latestVersion) {
				util.Warnln(util.GetMessageWithThreeParam(util.MSG_CAN_UPDATE_TIP, util.CliShortName, util.CliName, latestVersion))
			}
			saveTimeRecord(updatePromptType)
		}
		config.TimeoutMap[config.ReadTimeout] = tempReadTimeout
		config.TimeoutMap[config.ConnectTimeout] = tempConnectTimeout
	}
}
