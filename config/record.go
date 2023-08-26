// Copyright (c) Huawei Technologies Co., Ltd. 2023-2023. All rights reserved.
package config

import (
	"encoding/json"
	"hwcloudcli/meta"
	"hwcloudcli/util"
	"io/ioutil"
	"path/filepath"
	"time"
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
	filePath := filepath.Join(meta.RootPath, meta.TimeRecordFile)
	b, err := ioutil.ReadFile(filePath)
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

// 获取configure对象失败时给AgreePrivacy字段赋默认值
func SetAgreePrivacyByTimeRecord(conf *Conf) {
	if conf.GetErr != nil {
		if NoConfigExistError(conf.GetErr.Error()) {
			// 旧版本升级后，保存用户同意隐私的状态至配置文件
			if !hasAgreePrivacy() {
				conf.Configuration.setAgreePrivacy(GetAgreePrivacyByEnv())
				return
			}
			c, err := SaveAgreePrivacyToFile()
			if err == nil {
				conf.Configuration = c
				conf.GetErr = nil
				// AgreePrivacy字段置为true后，将timeRecord.json文件中的PromptNetwork字段重置
				resetPromptNetwork()
			} else {
				conf.Configuration.setAgreePrivacy(util.TrueStr)
			}
		} else {
			// 当配置文件读取错误，执行configure命令时，给agree赋初始值
			conf.Configuration.setAgreePrivacy(GetAgreePrivacyByTimeRecord())
		}
	}
}

// 把timeRecord.json文件中的同意隐私声明状态保存到配置文件中
func SaveAgreePrivacyToFile() (*configuration, error) {
	c, err := CreateConfiguration()
	if err != nil {
		return nil, err
	}
	c.setAgreePrivacy(util.TrueStr)
	err = saveConfiguration(c)
	if err != nil {
		return nil, err
	}
	return c, nil
}

// 与用户交互确认同意隐私声明，并将同意信息写入配置文件
func askForAgreePrivacy(conf *Conf) bool {
	input, err := util.ReadUserConfirm()
	if err != nil {
		util.Errorln(util.UseTagError(util.GetMessage(util.MSG_INVALID_PARAMETER)))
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
		c, err := SaveAgreePrivacyToFile()
		if err != nil {
			util.Errorln(util.UseTagError(err))
			return false
		}
		conf.Configuration = c
		conf.GetErr = nil
		return true
	}
	conf.Configuration.setAgreePrivacy(util.TrueStr)
	err = saveConfiguration(conf.Configuration)
	if err != nil {
		util.Errorln(err)
	}
	util.CliLogWarning(util.GetMessageWithOneParam(util.MSG_CONNECT_NETWORK_TIPS, util.CliName))
	return true
}

// 首次联网前确认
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
	recordMessage, err := getTimeRecordMessage()
	if err != nil {
		return false
	}
	return !recordMessage.PromptNetwork.IsZero()
}

func resetPromptNetwork() {
	newTimeRecordFile := TimeRecordFile{}
	timeRecordFile, err := getTimeRecordMessage()
	if err != nil {
		return
	}
	newTimeRecordFile.PromptUpdate = timeRecordFile.PromptUpdate
	timeBytes, err := json.Marshal(newTimeRecordFile)
	if err != nil {
		return
	}
	path := filepath.Join(meta.RootPath, meta.TimeRecordFile)
	err = ioutil.WriteFile(path, timeBytes, 0600)
	if err != nil {
		return
	}
}
