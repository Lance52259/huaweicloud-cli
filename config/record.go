// Package config
// Copyright (c) 2026 Huawei Technologies Co., Ltd.
package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"

	"hwcloudcli/common"
	"hwcloudcli/util"
)

type TimeRecordFile struct {
	PromptUpdate  time.Time `json:"prompt_update,omitempty"`
	PromptNetwork time.Time `json:"prompt_network,omitempty"`
}

func IsAlreadyTimeOut() bool {
	today := time.Now()
	compareTime := time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, today.Location())

	timeRecordFile, err := getTimeRecordMessage()
	if err != nil {
		return true
	}
	return timeRecordFile.PromptUpdate.Before(compareTime)
}

func getTimeRecordMessage() (TimeRecordFile, error) {
	var timeRecordFile TimeRecordFile
	filePath := filepath.Join(common.RootPath, common.TimeRecordFile)
	b, err := os.ReadFile(filePath)
	if err != nil {
		return timeRecordFile, err
	}
	err = json.Unmarshal(b, &timeRecordFile)
	return timeRecordFile, err
}

func SaveTimeRecord() {
	timeRecordFile, err := getTimeRecordMessage()
	if err != nil {
		timeRecordFile = TimeRecordFile{}
	}
	timeRecordFile.PromptUpdate = time.Now()
	var timeBytes []byte
	if timeBytes, err = json.Marshal(timeRecordFile); err != nil {
		return
	}
	if err = os.WriteFile(filepath.Join(common.RootPath, common.TimeRecordFile), timeBytes, 0600); err != nil {
		return
	}
}

// SetAgreePrivacyByTimeRecord 获取configure对象失败时给AgreePrivacy字段赋默认值
func SetAgreePrivacyByTimeRecord(conf *Conf) {
	if conf.GetErr == nil {
		return
	}
	if NoConfigExistError(conf.GetErr.Error()) {
		// 旧版本升级后，保存用户同意隐私的状态至配置文件
		if !hasAgreePrivacy() {
			conf.Configuration.setAgreePrivacy(GetAgreePrivacyByEnv())
			return
		}

		if err := SaveAgreePrivacyToFile(conf); err == nil {
			// AgreePrivacy字段置为true后,将timeRecord.json文件中的PromptNetwork字段重置
			resetPromptNetwork()
		} else {
			conf.Configuration.setAgreePrivacy(util.TrueStr)
		}
	} else {
		// 当配置文件读取错误,执行configure命令时,给agree赋初始值
		conf.Configuration.setAgreePrivacy(GetAgreePrivacyByTimeRecord())
	}
}

// SaveAgreePrivacyToFile 把timeRecord.json文件中的同意隐私声明状态保存到配置文件中
func SaveAgreePrivacyToFile(conf *Conf) error {
	if util.IsPathExist(common.ConfigPath) {
		return nil
	}
	var err error
	conf.Configuration, err = createConfigureByParam(common.InputParams{})
	if err != nil {
		return err
	}
	conf.GetErr = nil
	conf.Configuration.setAgreePrivacy(util.TrueStr)
	return saveConfiguration(conf.Configuration)
}

// 与用户交互确认同意隐私声明，并将同意信息写入配置文件
func askForAgreePrivacy(conf *Conf) bool {
	input, err := util.ReadUserConfirm()
	if err != nil {
		util.Errorln(err)
		return false
	}
	if !input {
		return false
	}
	// 用户同意隐私声明后，将同意状态更新至配置文件
	if conf.GetErr != nil {
		// 若用户本地无配置文件，则创建一个配置文件
		if !NoConfigExistError(conf.GetErr.Error()) {
			util.Errorln(util.UseTagError(conf.GetErr))
			return false
		}
		if err = SaveAgreePrivacyToFile(conf); err != nil {
			util.Errorln(util.UseTagError(err))
			return false
		}
		return true
	}
	conf.Configuration.setAgreePrivacy(util.TrueStr)
	err = saveConfiguration(conf.Configuration)
	if err != nil {
		util.Errorln(util.CliTagError(util.GetMessageWithOneParam(util.MSG_AGREE_PRIVACY_STATEMENT_SAVE_FAILED_TIPS, err.Error())))
	}
	util.CliLogWarning(util.GetMessageWithOneParam(util.MSG_CONNECT_NETWORK_TIPS, util.CliFullName))
	return true
}

// ConfirmAccessToNetwork 首次联网前确认
func ConfirmAccessToNetwork(conf *Conf) bool {
	if isAgreePrivacy(conf) {
		return true
	}
	// 不同环境提示不同信息
	util.ConfirmationWithOutLineWrap(util.GetPrivacyStatementMessage())
	return askForAgreePrivacy(conf)
}

func isAgreePrivacy(conf *Conf) bool {
	return conf.Configuration.AgreePrivacy == util.TrueStr
}

func hasAgreePrivacy() bool {
	if recordMessage, err := getTimeRecordMessage(); err == nil {
		return !recordMessage.PromptNetwork.IsZero()
	}
	return false
}

func resetPromptNetwork() {
	newTimeRecordFile := TimeRecordFile{}
	timeRecordFile, err := getTimeRecordMessage()
	if err != nil {
		return
	}
	newTimeRecordFile.PromptUpdate = timeRecordFile.PromptUpdate
	var timeBytes []byte
	if timeBytes, err = json.Marshal(newTimeRecordFile); err != nil {
		return
	}
	if err = os.WriteFile(filepath.Join(common.RootPath, common.TimeRecordFile), timeBytes, 0600); err != nil {
		return
	}
}
