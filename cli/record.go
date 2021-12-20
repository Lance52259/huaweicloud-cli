// Copyright (c) Huawei Technologies Co., Ltd. 2021-2021. All rights reserved.
package cli

import (
    "encoding/json"
    "hwcloudcli/meta"
    "io"
    "io/ioutil"
    "path/filepath"
    "time"
)

type TimeRecordFile struct {
    PromptUpdate time.Time `json:"prompt_update,omitempty"`
}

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

func executeCommand(context *Context, regionValue *meta.UserParamValue) {
    context.command.execute(context, regionValue)
}

func executeHCloudHelp(inputCmd meta.UserParams, command *Command, writer io.Writer) {
    context := initializeCLIContext(command, writer, inputCmd)
    SystemHelp(context)
}

func getTimeRecordMessage() (TimeRecordFile, error) {
    var timeRecordFile TimeRecordFile
    filePath := filepath.Join(meta.GetRootPath(), meta.TimeRecordFile)
    b, err := ioutil.ReadFile(filePath)
    if err != nil {
        return timeRecordFile, err
    }
    err = json.Unmarshal(b, &timeRecordFile)
    return timeRecordFile, err
}

func saveTimeRecord() {
    timeRecordFile, err := getTimeRecordMessage()
    if err != nil {
        timeRecordFile = TimeRecordFile{}
    }
    timeRecordFile.PromptUpdate = time.Now()
    timeBytes, err := json.Marshal(timeRecordFile)
    if err != nil {
        return
    }
    path := filepath.Join(meta.GetRootPath(), meta.TimeRecordFile)
    err = ioutil.WriteFile(path, timeBytes, 0600)
    if err != nil {
        return
    }
}
