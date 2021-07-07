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

func TestConstructReportInfo(t *testing.T) {
    InnerRequestFlag = true
    _ = meta.SetDefaultPath()
    configure, err := config.CreateConfiguration()
    assert.Nil(t, err)
    profile := config.Profile{
        ProfileName: "test",
        AuthMode:    meta.AkSk,
    }

    profile.SetConfiguration(&configure)

    serviceCmd := []string{util.HCloud, "HWCloudCliTest", "CreateDCSInstance/v1", paramHelp, "--cli-region=br-iaas-odin1"}
    reportInfo, err := ConstructReportInfo("CreateDCSInstance/v1", util.NullString, serviceCmd)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    expectReportInfo := ReportInfo{
        ActionType:   view,
        ProductShort: "HWCloudCliTest",
        ApiName:      "CreateDCSInstance",
        RegionId:     "br-iaas-odin1",
        InfoVersion:  "v1",
    }
    assert.Equal(t, expectReportInfo.ProductShort, reportInfo.ProductShort)
    assert.Equal(t, expectReportInfo.ApiName, reportInfo.ApiName)
    assert.Equal(t, expectReportInfo.RegionId, reportInfo.RegionId)
    assert.Equal(t, expectReportInfo.InfoVersion, reportInfo.InfoVersion)
    assert.Equal(t, expectReportInfo.ActionType, reportInfo.ActionType)

    serviceCmd = []string{util.HCloud, "HWCloudCliTest", "NovaListVersions", "--cli-region=br-iaas-odin1"}
    reportInfo, err = ConstructReportInfo("NovaListVersions", util.NullString, serviceCmd)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    expectReportInfo = ReportInfo{
        ActionType:   debug,
        ProductShort: "HWCloudCliTest",
        ApiName:      "NovaListVersions",
        RegionId:     "br-iaas-odin1",
        InfoVersion:  util.NullString,
    }
    assert.Equal(t, expectReportInfo.ProductShort, reportInfo.ProductShort)
    assert.Equal(t, expectReportInfo.ApiName, reportInfo.ApiName)
    assert.Equal(t, expectReportInfo.RegionId, reportInfo.RegionId)
    assert.Equal(t, expectReportInfo.InfoVersion, reportInfo.InfoVersion)
    assert.Equal(t, expectReportInfo.ActionType, reportInfo.ActionType)
}

func TestSendHelpReportInfo(t *testing.T) {
    InnerRequestFlag = true
    _ = meta.SetDefaultPath()
    _ = os.Remove(filepath.Join(meta.GetRootPath(), meta.ReportMessageFile))
    paramMap := map[string]string{
        config.AccessKey:    "TESTACCESSKEYIDXXX01",
        config.SecretKey:    "TestSecretKeyIDxxxxxxxxxxxXXXXXXXXXXXX01",
        config.ProfileField: "test01",
    }

    // 创建一个含有default profile的configuration
    err := config.ModifyConfiguration(paramMap)
    assert.Nil(t, err)
    paramMap = map[string]string{
        config.AccessKey:    "TESTACCESSKEYIDXXX01",
        config.SecretKey:    "TestSecretKeyIDxxxxxxxxxxxXXXXXXXXXXXX01",
        config.ProfileField: "test02",
    }
    err = config.ModifyConfiguration(paramMap)
    assert.Nil(t, err)
    if err == nil {
        params := []string{
            "hcloud",
            "HWCloudCliTest",
            "NovaListVersions",
            "--page=2",
            "--cli-profile=test01",
        }

        wg.Add(1)
        SendHelpReportInfo("NovaListVersions", params)

        params = []string{
            "hcloud",
            "HWCloudCliTest",
            "--help",
        }
        wg.Add(1)
        SendHelpReportInfo(util.NullString, params)
        params = []string{
            "hcloud",
            "--help",
        }
        wg.Add(1)
        SendHelpReportInfo(util.NullString, params)

        cipherPath := filepath.Join(meta.GetRootPath(), "cipher.json")
        configPath := filepath.Join(meta.GetRootPath(), "config.json")
        rootPath := filepath.Join(meta.GetRootPath(), "root")
        util.RemovePath(cipherPath, configPath, rootPath)
    }

}

func TestSaveReport(t *testing.T) {
    InnerRequestFlag = true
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
    InnerRequestFlag = true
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
    InnerRequestFlag = true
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
