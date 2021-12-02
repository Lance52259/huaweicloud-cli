// Copyright (c) Huawei Technologies Co., Ltd. 2020-2021. All rights reserved.
package cli

import (
    "encoding/json"
    "github.com/stretchr/testify/assert"
    "hwcloudcli/config"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "io/ioutil"
    "os"
    "path/filepath"
    "testing"
    "time"
)

func TestSendHelpReportInfo(t *testing.T) {
    util.InnerRequestFlag = true
    _ = meta.SetDefaultPath()
    _ = os.Remove(filepath.Join(meta.GetRootPath(), meta.TimeRecordFile))
    paramMap := meta.UserParams{
        config.AccessKey:    &meta.UserParamValue{Value: "TESTACCESSKEYIDXXX01", HasParsed: true},
        config.SecretKey:    &meta.UserParamValue{Value: "TestSecretKeyIDxxxxxxxxxxxXXXXXXXXXXXX01", HasParsed: true},
        config.ProfileField: &meta.UserParamValue{Value: "test01", HasParsed: true},
    }

    // 创建一个含有default profile的configuration
    configuration, err := config.CreateConfiguration()
    assert.Nil(t, err)
    if err != nil {
        return
    }
    configuration.CurrentProfile = config.DefaultProfile
    err = config.ModifyConfiguration(configuration, util.NullString, paramMap)
    assert.Nil(t, err)

    paramMap = meta.UserParams{
        config.AccessKey:    &meta.UserParamValue{Value: "TESTACCESSKEYIDXXX01", HasParsed: true},
        config.SecretKey:    &meta.UserParamValue{Value: "TestSecretKeyIDxxxxxxxxxxxXXXXXXXXXXXX01", HasParsed: true},
        config.ProfileField: &meta.UserParamValue{Value: "test02", HasParsed: true},
    }
    err = config.ModifyConfiguration(configuration, util.NullString, paramMap)
    assert.Nil(t, err)
    if err == nil {
        params := meta.UserParams{
            "page":                     &meta.UserParamValue{Value: "2", HasParsed: true},
            config.ProfileFieldWithCli: &meta.UserParamValue{Value: "test01", HasParsed: true},
        }

        wg.Add(1)
        SendHelpReportInfo("HWCloudCliTest", "NovaListVersions", params)

        params = meta.UserParams{
            config.Help: &meta.UserParamValue{Value: util.NullString, HasParsed: true}}
        wg.Add(1)
        SendHelpReportInfo("HWCloudCliTest", util.NullString, params)

        wg.Add(1)
        SendHelpReportInfo(util.NullString, util.NullString, params)

        cipherPath := filepath.Join(meta.GetRootPath(), "cipher.json")
        configPath := filepath.Join(meta.GetRootPath(), "config.json")
        rootPath := filepath.Join(meta.GetRootPath(), "root")
        util.RemovePath(cipherPath, configPath, rootPath)
    }

}

func TestSaveTimeRecord(t *testing.T) {
    util.InnerRequestFlag = true
    _ = meta.SetDefaultPath()
    saveTimeRecord(reportInfoTag)
    _, err := getTimeRecordMessage()
    assert.Nil(t, err)
    if err == nil {
        fileName := filepath.Join(meta.GetRootPath(), meta.TimeRecordFile)
        os.Remove(fileName)
    }
    saveTimeRecord(promptUpdateTag)
    _, err = getTimeRecordMessage()
    assert.Nil(t, err)
    if err == nil {
        fileName := filepath.Join(meta.GetRootPath(), meta.TimeRecordFile)
        os.Remove(fileName)
    }
}

func TestIsAlreadyTimeOut(t *testing.T) {
    tempInternational := internationalFlag
    internationalFlag = "false"
    util.InnerRequestFlag = true
    _ = meta.SetDefaultPath()
    timeRecordFilePath := filepath.Join(meta.GetRootPath(), meta.TimeRecordFile)
    result := isAlreadyTimeOut(reportInfoTag)
    assert.True(t, result)
    _, err := getTimeRecordMessage()
    assert.NotNil(t, err)
    if err == nil {
        os.Remove(timeRecordFilePath)
    }
    result = isAlreadyTimeOut(promptUpdateTag)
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
    result = isAlreadyTimeOut(promptUpdateTag)
    assert.False(t, result)
    os.Remove(timeRecordFilePath)
    internationalFlag = tempInternational
}

func TestGetReportMessage(t *testing.T) {
    util.InnerRequestFlag = true
    _ = meta.SetDefaultPath()
    saveTimeRecord(reportInfoTag)
    result, err := getTimeRecordMessage()
    assert.Nil(t, err)
    assert.NotNil(t, result)
    if err == nil {
        path := filepath.Join(meta.GetRootPath(), meta.TimeRecordFile)
        util.RemovePath(path)
    }
}

func TestSendCmdReportInfo(t *testing.T) {
    wg.Add(1)
    profile := &config.Profile{ProfileName: "ss", AuthMode: meta.AkSk, Region: defaultRegionValue}
    SendCmdReportInfo(profile)
    assert.True(t, true)
    wg.Wait()
}
