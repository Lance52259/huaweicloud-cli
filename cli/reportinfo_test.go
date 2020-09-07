package cli

import (
    "bytes"
    "github.com/stretchr/testify/assert"
    "hwcloudcli/config"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "net/http"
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
    configure := config.CreateConfiguration(config.NullString)

    profile := config.Profile{
        ProfileName:  "test",
        AuthMode:     meta.AkSk,
        OutputFormat: config.JsonFormat,
    }

    profile.SetConfiguration(&configure)

    config.CurrentProfile = profile

    serviceCmd := []string{hCloud, "ecs", "RegisterServerAutoRecovery/v1", paramHelp, "--region=cn-north-7"}
    reportInfo := ConstructReportInfo("RegisterServerAutoRecovery/v1", serviceCmd)

    expectReportInfo := ReportInfo{
        ActionType:   view,
        ProductShort: "ecs",
        ApiName:      "RegisterServerAutoRecovery",
        RegionId:     "cn-north-7",
        InfoVersion:  "v1",
    }
    assert.Equal(t, expectReportInfo.ProductShort, reportInfo.ProductShort)
    assert.Equal(t, expectReportInfo.ApiName, reportInfo.ApiName)
    assert.Equal(t, expectReportInfo.RegionId, reportInfo.RegionId)
    assert.Equal(t, expectReportInfo.InfoVersion, reportInfo.InfoVersion)
    assert.Equal(t, expectReportInfo.ActionType, reportInfo.ActionType)

    serviceCmd = []string{hCloud, "ecs", "RegisterServerAutoRecovery", "--region=cn-north-7"}
    reportInfo = ConstructReportInfo("RegisterServerAutoRecovery", serviceCmd)

    expectReportInfo = ReportInfo{
        ActionType:   debug,
        ProductShort: "ecs",
        ApiName:      "RegisterServerAutoRecovery",
        RegionId:     "cn-north-7",
        InfoVersion:  config.NullString,
    }
    assert.Equal(t, expectReportInfo.ProductShort, reportInfo.ProductShort)
    assert.Equal(t, expectReportInfo.ApiName, reportInfo.ApiName)
    assert.Equal(t, expectReportInfo.RegionId, reportInfo.RegionId)
    assert.Equal(t, expectReportInfo.InfoVersion, reportInfo.InfoVersion)
    assert.Equal(t, expectReportInfo.ActionType, reportInfo.ActionType)
}

func TestIsNoParam(t *testing.T) {
    serviceCmd := []string{"hcloud", "ecs", "RegisterServerAutoRecovery/v1"}
    flag := isNoParam(serviceCmd)
    assert.True(t, flag)
    serviceCmd = append(serviceCmd, "--region=cn-north-7")
    flag = isNoParam(serviceCmd)
    assert.False(t, flag)
}

func TestGetUserIdAndDomainIdByAk(t *testing.T) {
    configure := config.CreateConfiguration(config.NullString)

    profile := config.Profile{
        ProfileName:  "test",
        AuthMode:     meta.AkSk,
        OutputFormat: config.JsonFormat,
    }

    profile.SetConfiguration(&configure)

    config.CurrentProfile = profile

    userId, domainId := GetUserIdAndDomainIdByAk()

    assert.Equal(t, config.NullString, userId)
    assert.Equal(t, config.NullString, domainId)
}

func TestGetUserIdAndDomainIdByToken(t *testing.T) {
    configure := config.CreateConfiguration(config.NullString)

    profile := config.Profile{
        ProfileName:  "test",
        AuthMode:     meta.XAuthToken,
        OutputFormat: config.JsonFormat,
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

    url := config.ApiUrl + "?productshort=ecs&name=CreateServers"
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

    config.CurrentProfile = config.Profile{}
    paramMap := map[string]string{
        config.AccessKey:    "TESTACCESSKEYIDXXX01",
        config.SecretKey:    "TestSecretKeyIDxxxxxxxxxxxXXXXXXXXXXXX01",
        config.ProfileField: "test01",
    }

    // 创建一个含有default profile的configuration

    if err := config.ModifyConfiguration(paramMap, config.SetOperation); err == nil {
        paramMap = map[string]string{
            config.AccessKey:    "TESTACCESSKEYIDXXX01",
            config.SecretKey:    "TestSecretKeyIDxxxxxxxxxxxXXXXXXXXXXXX01",
            config.ProfileField: "test02",
        }
        if err := config.ModifyConfiguration(paramMap, config.SetOperation); err == nil {
            params := []string{
                "hcloud",
                "ecs",
                "ListServersDetails",
                "--page=2",
                "--profile=test01",
            }

            SendHelpReportInfo("ListServersDetails", params)

            assert.Equal(t, "test01", config.CurrentProfile.ProfileName)

            params = []string{
                "hcloud",
                "ecs",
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
