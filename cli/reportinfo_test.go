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

func TestCreateReportInfo(t *testing.T) {
    reportInfo := CreateReportInfo()

    expectReportInfo := ReportInfo{
        ActionType: debug,
    }

    assert.Equal(t, expectReportInfo.ActionType, reportInfo.ActionType)
}

func TestSendHelpReportInfo(t *testing.T) {
    util.InnerRequestFlag = true
    _ = meta.SetDefaultPath()
    _ = os.Remove(filepath.Join(meta.GetRootPath(), meta.ReportMessageFile))
    paramMap := meta.UserParams{
        config.AccessKey:    &meta.UserParamValue{Value: "TESTACCESSKEYIDXXX01", HasParsed: true},
        config.SecretKey:    &meta.UserParamValue{Value: "TestSecretKeyIDxxxxxxxxxxxXXXXXXXXXXXX01", HasParsed: true},
        config.ProfileField: &meta.UserParamValue{Value: "test01", HasParsed: true},
    }

    // 创建一个含有default profile的configuration
    err := config.ModifyConfiguration(paramMap)
    assert.Nil(t, err)

    paramMap = meta.UserParams{
        config.AccessKey:    &meta.UserParamValue{Value: "TESTACCESSKEYIDXXX01", HasParsed: true},
        config.SecretKey:    &meta.UserParamValue{Value: "TestSecretKeyIDxxxxxxxxxxxXXXXXXXXXXXX01", HasParsed: true},
        config.ProfileField: &meta.UserParamValue{Value: "test02", HasParsed: true},
    }
    err = config.ModifyConfiguration(paramMap)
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

func TestSaveReport(t *testing.T) {
    util.InnerRequestFlag = true
    _ = meta.SetDefaultPath()
    saveReport(reportInfoTag)
    _, err := getReportMessage()
    assert.Nil(t, err)
    if err == nil {
        fileName := filepath.Join(meta.GetRootPath(), meta.ReportMessageFile)
        os.Remove(fileName)
    }
    saveReport(promptUpdateTag)
    _, err = getReportMessage()
    assert.Nil(t, err)
    if err == nil {
        fileName := filepath.Join(meta.GetRootPath(), meta.ReportMessageFile)
        os.Remove(fileName)
    }
}

func TestIsAlreadyTimeOut(t *testing.T) {
    util.InnerRequestFlag = true
    _ = meta.SetDefaultPath()
    reportFilePath := filepath.Join(meta.GetRootPath(), meta.ReportMessageFile)
    result := isAlreadyTimeOut(reportInfoTag)
    assert.False(t, result)
    _, err := getReportMessage()
    assert.NotNil(t, err)
    if err == nil {
        os.Remove(reportFilePath)
    }
    result = isAlreadyTimeOut(promptUpdateTag)
    assert.True(t, result)
    reportFile := ReportFile{
        PromptUpdate: time.Now(),
    }
    reportBytes, err := json.Marshal(reportFile)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    err = ioutil.WriteFile(reportFilePath, reportBytes, 0600)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    result = isAlreadyTimeOut(promptUpdateTag)
    assert.False(t, result)
    os.Remove(reportFilePath)
}

func TestGetReportMessage(t *testing.T) {
    util.InnerRequestFlag = true
    _ = meta.SetDefaultPath()
    saveReport(reportInfoTag)
    result, err := getReportMessage()
    assert.Nil(t, err)
    assert.NotNil(t, result)
    if err == nil {
        path := filepath.Join(meta.GetRootPath(), meta.ReportMessageFile)
        util.RemovePath(path)
    }
}

func TestSendCmdReportInfo(t *testing.T) {
    wg.Add(1)
    profile := &config.Profile{ProfileName: "ss", AuthMode: meta.AkSk, Region: defaultRegionValue}
    command := &Command{service: "HWCloudCliTest", operation: "KeystoneAssociateGroupWithProjectPermission/v1"}
    SendCmdReportInfo(profile, command)
    assert.True(t, true)
    wg.Wait()
}

func TestGetOperationAndVersion(t *testing.T) {
    operation, version := getOperationAndVersion("listvpcs")
    assert.Equal(t, "listvpcs", operation)
    assert.Equal(t, util.NullString, version)

    operation, version = getOperationAndVersion("listvpcs/v2")
    assert.Equal(t, "listvpcs", operation)
    assert.Equal(t, "v2", version)

    operation, version = getOperationAndVersion("listvpcs/v2/test")
    assert.Equal(t, "listvpcs/v2/test", operation)
    assert.Equal(t, util.NullString, version)
}
