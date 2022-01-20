// Copyright (c) Huawei Technologies Co., Ltd. 2021-2022. All rights reserved.
package cli

import (
    "encoding/json"
    "github.com/stretchr/testify/assert"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "io/ioutil"
    "path/filepath"
    "testing"
    "time"
)

func TestSaveTimeRecord(t *testing.T) {
    util.InnerFlag = true
    saveTimeRecord()
    _, err := getTimeRecordMessage()
    assert.Nil(t, err)
    if err == nil {
        fileName := filepath.Join(meta.GetRootPath(), meta.TimeRecordFile)
        util.RemovePath(fileName)
    }
}

func TestIsAlreadyTimeOut(t *testing.T) {
    tempInternational := internationalFlag
    internationalFlag = "false"
    util.InnerFlag = true
    assert.Nil(t, meta.SetDefaultPath())
    timeRecordFilePath := filepath.Join(meta.GetRootPath(), meta.TimeRecordFile)
    result := isAlreadyTimeOut()
    assert.True(t, result)
    reportFile := TimeRecordFile{
        PromptUpdate: time.Now(),
    }
    reportBytes, err := json.Marshal(reportFile)
    assert.Nil(t, err)
    if err != nil {
        internationalFlag = tempInternational
        return
    }
    err = ioutil.WriteFile(timeRecordFilePath, reportBytes, 0600)
    assert.Nil(t, err)
    if err != nil {
        internationalFlag = tempInternational
        return
    }
    result = isAlreadyTimeOut()
    assert.False(t, result)
    util.RemovePath(timeRecordFilePath)
    internationalFlag = tempInternational
}
