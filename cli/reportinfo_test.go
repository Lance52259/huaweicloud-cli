// Copyright (c) Huawei Technologies Co., Ltd. 2020-2020. All rights reserved.
package cli

import (
    "github.com/stretchr/testify/assert"
    "hwcloudcli/config"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "os"
    "testing"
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
    meta.SetDefaultPath()
    configure, err := config.CreateConfiguration()
    assert.Nil(t, err)
    profile := config.Profile{
        ProfileName: "test",
        AuthMode:    meta.AkSk,
    }

    profile.SetConfiguration(&configure)

    config.CurrentProfile = profile

    serviceCmd := []string{hCloud, "HWCloudCliTest", "CreateDCSInstance/v1", paramHelp, "--cli-region=br-iaas-odin1"}
    reportInfo := ConstructReportInfo("CreateDCSInstance/v1", util.NullString, serviceCmd)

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

    serviceCmd = []string{hCloud, "HWCloudCliTest", "NovaListVersions", "--cli-region=br-iaas-odin1"}
    reportInfo = ConstructReportInfo("NovaListVersions", util.NullString, serviceCmd)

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

func TestBuildRequest(t *testing.T) {
    endpoint := "www.test.com"
    path := "/hello"
    mode := meta.AkSk
    expectCliRequest := &meta.CLIRequest{
        AuthMode: meta.AkSk,
        Method:   getMethod,
        Scheme:   tagHttps,
        Host:     endpoint,
        Path:     path,
    }

    cliRequest := buildRequest(endpoint, path, mode)

    assert.Equal(t, expectCliRequest.Host, cliRequest.Host)
    assert.Equal(t, expectCliRequest.Path, cliRequest.Path)
    assert.Equal(t, expectCliRequest.AuthMode, cliRequest.AuthMode)
}

func TestSendHelpReportInfo(t *testing.T) {
    InnerRequestFlag = true
    meta.SetDefaultPath()
    _ = os.Remove(meta.GetRootPath() + meta.ReportMessageFile)
    config.CurrentProfile = config.Profile{}
    paramMap := map[string]string{
        config.AccessKey:    "TESTACCESSKEYIDXXX01",
        config.SecretKey:    "TestSecretKeyIDxxxxxxxxxxxXXXXXXXXXXXX01",
        config.ProfileField: "test01",
    }

    // 创建一个含有default profile的configuration

    if err := config.ModifyConfiguration(paramMap); err == nil {
        paramMap = map[string]string{
            config.AccessKey:    "TESTACCESSKEYIDXXX01",
            config.SecretKey:    "TestSecretKeyIDxxxxxxxxxxxXXXXXXXXXXXX01",
            config.ProfileField: "test02",
        }
        if err := config.ModifyConfiguration(paramMap); err == nil {
            params := []string{
                "hcloud",
                "HWCloudCliTest",
                "NovaListVersions",
                "--page=2",
                "--cli-profile=test01",
            }

            wg.Add(1)
            SendHelpReportInfo("NovaListVersions", params)

            assert.Equal(t, "test01", config.CurrentProfile.ProfileName)

            params = []string{
                "hcloud",
                "HWCloudCliTest",
                "--help",
            }
            config.CurrentProfile = config.Profile{}
            wg.Add(1)
            SendHelpReportInfo(util.NullString, params)

            assert.Equal(t, "test02", config.CurrentProfile.ProfileName)

            params = []string{
                "hcloud",
                "--help",
            }
            config.CurrentProfile = config.Profile{}
            wg.Add(1)
            SendHelpReportInfo(util.NullString, params)

            assert.Equal(t, "test02", config.CurrentProfile.ProfileName)

            cipherPath := meta.GetRootPath() + "cipher.json"
            configPath := meta.GetRootPath() + "config.json"
            rootPath := meta.GetRootPath() + "root"
            util.RemovePath(cipherPath, configPath, rootPath)
        }
    }
}

func TestSaveReport(t *testing.T) {
    InnerRequestFlag = true
    meta.SetDefaultPath()
    err := saveReport()
    assert.Nil(t, err)
}

func TestIsNeedSendReportInfo(t *testing.T) {
    InnerRequestFlag = true
    meta.SetDefaultPath()
    result := isNeedSendReportInfo()
    assert.False(t, result)
}

func TestGetReportMessage(t *testing.T) {
    InnerRequestFlag = true
    meta.SetDefaultPath()
    result, err := getReportMessage()
    assert.Nil(t, err)
    assert.NotNil(t, result)
    path := meta.GetRootPath() + meta.ReportMessageFile
    util.RemovePath(path)
}
