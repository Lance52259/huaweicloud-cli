// Copyright (c) Huawei Technologies Co., Ltd. 2020-2020. All rights reserved.
package cli

import (
    "bytes"
    "github.com/stretchr/testify/assert"
    "hwcloudcli/config"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "net/http"
    "os"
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
    meta.SetDefaultPath()
    configure, err := config.CreateConfiguration(config.NullString)
    assert.Nil(t, err)
    profile := config.Profile{
        ProfileName: "test",
        AuthMode:    meta.AkSk,
    }

    profile.SetConfiguration(&configure)

    config.CurrentProfile = profile

    serviceCmd := []string{hCloud, "HWCloudCliTest", "CreateDCSInstance/v1", paramHelp, "--cli-region=br-iaas-odin1"}
    reportInfo := ConstructReportInfo("CreateDCSInstance/v1", config.NullString, serviceCmd)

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
    reportInfo = ConstructReportInfo("NovaListVersions", config.NullString, serviceCmd)

    expectReportInfo = ReportInfo{
        ActionType:   debug,
        ProductShort: "HWCloudCliTest",
        ApiName:      "NovaListVersions",
        RegionId:     "br-iaas-odin1",
        InfoVersion:  config.NullString,
    }
    assert.Equal(t, expectReportInfo.ProductShort, reportInfo.ProductShort)
    assert.Equal(t, expectReportInfo.ApiName, reportInfo.ApiName)
    assert.Equal(t, expectReportInfo.RegionId, reportInfo.RegionId)
    assert.Equal(t, expectReportInfo.InfoVersion, reportInfo.InfoVersion)
    assert.Equal(t, expectReportInfo.ActionType, reportInfo.ActionType)
}

func TestIsNoParam(t *testing.T) {
    serviceCmd := []string{"hcloud", "HWCloudCliTest", "CreateDCSInstance/v1"}
    flag := isNoParam(serviceCmd)
    assert.True(t, flag)
    serviceCmd = append(serviceCmd, "--cli-region=br-iaas-odin1")
    flag = isNoParam(serviceCmd)
    assert.False(t, flag)
}

func TestGetUserIdAndDomainIdByAk(t *testing.T) {
    configure, err := config.CreateConfiguration(config.NullString)
    assert.Nil(t, err)
    profile := config.Profile{
        ProfileName: "test",
        AuthMode:    meta.AkSk,
    }

    profile.SetConfiguration(&configure)

    config.CurrentProfile = profile

    userId, domainId := GetUserIdAndDomainIdByAk()

    assert.Equal(t, config.NullString, userId)
    assert.Equal(t, config.NullString, domainId)
}

func TestGetUserIdAndDomainIdByToken(t *testing.T) {
    configure, err := config.CreateConfiguration(config.NullString)
    assert.Nil(t, err)
    profile := config.Profile{
        ProfileName: "test",
        AuthMode:    meta.XAuthToken,
    }

    profile.SetConfiguration(&configure)

    config.CurrentProfile = profile

    userId, domainId := GetUserIdAndDomainIdByToken(config.NullString)

    assert.Equal(t, config.NullString, userId)
    assert.Equal(t, config.NullString, domainId)
}

func TestGetResponseJsonBody(t *testing.T) {
    InnerRequestFlag = true
    meta.SetDefaultPath()

    url := config.ApiUrl + "?productshort=HWCloudCliTest&name=NovaListVersions"
    request, err := http.NewRequest("GET", url, bytes.NewBuffer([]byte("")))

    if err == nil {
        assert.Equal(t, "GET", request.Method)
        response, err := sendRequest(request)
        assert.NotNil(t, response)
        if err == nil {
            bodyJson := getResponseJsonBody(response)
            assert.NotNil(t, bodyJson)
        }

    }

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

            SendHelpReportInfo("NovaListVersions", params)

            assert.Equal(t, "test01", config.CurrentProfile.ProfileName)

            params = []string{
                "hcloud",
                "HWCloudCliTest",
                "--help",
            }
            config.CurrentProfile = config.Profile{}
            SendHelpReportInfo(config.NullString, params)

            assert.Equal(t, "test02", config.CurrentProfile.ProfileName)

            params = []string{
                "hcloud",
                "--help",
            }
            config.CurrentProfile = config.Profile{}
            SendHelpReportInfo(config.NullString, params)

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

    userMap := map[string]string{
        "userId01": "20200907",
        "":         "20200907",
        "userId02": "20200906",
    }
    err := saveReport(userMap)
    assert.Nil(t, err)
}

func TestGetReportMessage(t *testing.T) {
    InnerRequestFlag = true
    meta.SetDefaultPath()

    result := getReportMessage()
    expected := map[string]string{
        "userId01": "20200907",
        "":         "20200907",
        "userId02": "20200906",
    }
    assert.Equal(t, expected, result)
}

func TestIsNeedSendReportInfo(t *testing.T) {
    InnerRequestFlag = true
    meta.SetDefaultPath()
    userMap := getReportMessage()
    result := isNeedSendReportInfo(userMap, "")
    assert.True(t, result)

    result = isNeedSendReportInfo(userMap, "userId03")
    assert.True(t, result)

    today := time.Now().Format("20060102")
    userMap["userId02"] = today
    err := saveReport(userMap)
    assert.Nil(t, err)
    result = isNeedSendReportInfo(userMap, "userId02")
    assert.False(t, result)
    _ = os.Remove(meta.GetRootPath() + meta.ReportMessageFile)

}
