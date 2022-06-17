// Copyright (c) Huawei Technologies Co., Ltd. 2021-2022. All rights reserved.
package cli

import (
    "encoding/json"
    "hwcloudcli/config"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "io"
    "io/ioutil"
    "path/filepath"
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

func (c *Command) help(serviceCmd meta.UserParams, write io.Writer) {
    c.printHelpInfo(write)
}

func executeHCloudHelp(inputCmd meta.UserParams, command *Command, writer io.Writer) {
    context := initializeCLIContext(command, writer, inputCmd)
    SystemHelp(context)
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
    input, err := config.ReadUserConfirm()
    if err != nil {
        util.Errorln(util.AddUseErrorTag(util.GetMessage(util.MSG_INVALID_PARAMETER)))
        return false
    }
    if !input {
        return false
    }
    util.CliLogWarning(util.GetMessageWithOneParam(util.MSG_CONNECT_NETWORK_TIP, util.CliName))
    saveTimeRecord(networkPromptType)
    return true
}

// 首次联网前确认
func ConfirmAccessToNetwork() bool {
    if util.CheckCloudShell() || util.CheckHcloudTookit() || !isFirstConnectNetwork() {
        return true
    }
    // 不同环境提示不同信息
    if config.IsG42Environment() {
        util.WarnWithOutLineWrap(util.GetMessageWithTwoParam(util.MSG_FIRST_TIME_NETWORK_PROMPT_G42_TIP, util.CliName, privacyStatementUrl))
    } else if meta.Environment == meta.InternationalEnvironment {
        util.WarnWithOutLineWrap(util.GetMessageWithTwoParam(util.MSG_FIRST_TIME_NETWORK_PROMPT_INTL_TIP, util.CliName, privacyStatementUrl))
    } else {
        util.WarnWithOutLineWrap(util.GetMessageWithTwoParam(util.MSG_FIRST_TIME_NETWORK_PROMPT_CH_TIP, util.CliName, privacyStatementUrl))
    }
    return isConnectNetwork()
}
