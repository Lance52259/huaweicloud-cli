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
    util.RemovePath(filepath.Join(meta.GetRootPath(), meta.TimeRecordFile))
    saveTimeRecord(updatePromptType)
    timeMessage, err := getTimeRecordMessage()
    assert.Nil(t, err)
    assert.NotEqual(t, "0001-01-01 00:00:00 +0000 UTC", timeMessage.PromptUpdate.String())
    assert.Equal(t, "0001-01-01 00:00:00 +0000 UTC", timeMessage.PromptNetwork.String())
    saveTimeRecord(networkPromptType)
    timeMessage, err = getTimeRecordMessage()
    assert.Nil(t, err)
    assert.NotEqual(t, "0001-01-01 00:00:00 +0000 UTC", timeMessage.PromptUpdate.String())
    assert.NotEqual(t, "0001-01-01 00:00:00 +0000 UTC", timeMessage.PromptNetwork.String())
}

func TestIsAlreadyTimeOut(t *testing.T) {
    tempInternational := internationalFlag
    internationalFlag = "false"
    timeRecordFilePath := filepath.Join(meta.GetRootPath(), meta.TimeRecordFile)
    util.RemovePath(timeRecordFilePath)
    result := isAlreadyTimeOut()
    assert.True(t, result)
    reportFile := TimeRecordFile{
        PromptUpdate:  time.Now(),
        PromptNetwork: time.Now(),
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
    internationalFlag = tempInternational
}

func TestIsFirstConnectNetwork(t *testing.T) {
    util.RemovePath(filepath.Join(meta.GetRootPath(), meta.TimeRecordFile))
    result := isFirstConnectNetwork()
    assert.True(t, result)

    saveTimeRecord(updatePromptType)
    result = isFirstConnectNetwork()
    assert.True(t, result)

    saveTimeRecord(networkPromptType)
    result = isFirstConnectNetwork()
    assert.False(t, result)
}
