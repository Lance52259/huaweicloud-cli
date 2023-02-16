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
func SetAgreePrivacy(conf *Conf) {
	if conf.ConfigureErr != nil {
		if NoConfigExistError(conf.ConfigureErr.Error()) {
			// 旧版本升级后，保存用户同意隐私的状态至配置文件
			if !hasAgreePrivacy() {
				conf.Configuration.AgreePrivacy = util.FalseStr
				return
			}
			c, err := SaveAgreePrivacyToFile()
			if err == nil {
				conf.Configuration = c
				conf.ConfigureErr = nil
				// AgreePrivacy字段置为true后，将timeRecord.json文件中的PromptNetwork字段重置
				resetPromptNetwork()
			} else {
				conf.Configuration.AgreePrivacy = util.TrueStr
			}
		} else {
			conf.Configuration.AgreePrivacy = GetAgreePrivacy()
		}
	}
}

func SaveAgreePrivacyToFile() (*Configuration, error) {
	conf, err := CreateConfiguration()
	if err != nil {
		return nil, err
	}
	conf.SetAgreePrivacy(util.TrueStr)
	err = saveConfiguration(conf)
	if err != nil {
		return nil, err
	}
	return conf, nil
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
	if conf.ConfigureErr != nil {
		// 若用户本地无配置文件，则创建一个配置文件
		if !NoConfigExistError(conf.ConfigureErr.Error()) {
			util.Errorln(util.CliTagError(err))
			return false
		}
		c, err := SaveAgreePrivacyToFile()
		if err != nil {
			util.Errorln(util.CliTagError(err))
			return false
		}
		conf.Configuration = c
		conf.ConfigureErr = nil
		return true
	}
	conf.Configuration.SetAgreePrivacy(util.TrueStr)
	err = saveConfiguration(conf.Configuration)
	if err != nil {
		util.Errorln(err)
	}
	util.CliLogWarning(util.GetMessageWithOneParam(util.MSG_CONNECT_NETWORK_TIP, util.CliName))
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
func ConfirmAccessToNetwork(conf *Conf) bool {
	if util.CheckCloudShell() || util.CheckHcloudToolkit() || isAgreePrivacy(conf) {
		return true
	}
	// 不同环境提示不同信息
	if util.IsCnEnvironment() {
		util.WarnWithOutLineWrap(util.GetMessageWithTwoParam(util.MSG_FIRST_TIME_NETWORK_PROMPT_CH_TIP, util.CliName, PrivacyStatementUrl))
	} else {
		util.WarnWithOutLineWrap(util.GetMessageWithThreeParam(util.MSG_FIRST_TIME_NETWORK_PROMPT_TIP, util.CliName, getPrivacyStatementName(), PrivacyStatementUrl))
	}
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
