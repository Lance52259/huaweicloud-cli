package cli

import (
    "bytes"
    "github.com/stretchr/testify/assert"
    "hwcloudcli/config"
    "hwcloudcli/meta"
    "net/http"
    "testing"
)

func TestCreateReportInfo(t *testing.T) {
    reportInfo := CreateReportInfo()

    expectReportInfo := ReportInfo{
        ActionType: DEBUG,
    }

    assert.Equal(t, expectReportInfo.ActionType, reportInfo.ActionType)
}

func TestConstructReportInfo(t *testing.T) {
    configure := config.CreateConfiguration(config.NullString)

    profile := config.Profile{
        ProfileName:  "test",
        AuthMode:     meta.AKSK,
        OutputFormat: "json",
    }

    profile.SetConfiguration(&configure)

    config.CurrentProfile = profile

    serviceCmd := []string{Hcloud, "ecs", "RegisterServerAutoRecovery/v1", paramHelp, "--region=cn-north-7"}
    reportInfo := ConstructReportInfo(serviceCmd)

    expectReportInfo := ReportInfo{
        ActionType:   VIEW,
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

    serviceCmd = []string{Hcloud, "ecs", "RegisterServerAutoRecovery", "--region=cn-north-7"}
    reportInfo = ConstructReportInfo(serviceCmd)

    expectReportInfo = ReportInfo{
        ActionType:   DEBUG,
        ProductShort: "ecs",
        ApiName:      "RegisterServerAutoRecovery",
        RegionId:     "cn-north-7",
        InfoVersion:  "",
    }
    assert.Equal(t, expectReportInfo.ProductShort, reportInfo.ProductShort)
    assert.Equal(t, expectReportInfo.ApiName, reportInfo.ApiName)
    assert.Equal(t, expectReportInfo.RegionId, reportInfo.RegionId)
    assert.Equal(t, expectReportInfo.InfoVersion, reportInfo.InfoVersion)
    assert.Equal(t, expectReportInfo.ActionType, reportInfo.ActionType)
}

func TestGetUserIdAndDomainIdByAk(t *testing.T) {
    configure := config.CreateConfiguration(config.NullString)

    profile := config.Profile{
        ProfileName:  "test",
        AuthMode:     meta.AKSK,
        OutputFormat: "json",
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
        OutputFormat: "json",
    }

    profile.SetConfiguration(&configure)

    config.CurrentProfile = profile

    userId, domainId := GetUserIdAndDomainIdByToken("")

    assert.Equal(t, config.NullString, userId)
    assert.Equal(t, config.NullString, domainId)
}

func TestGetResponseJsonBody(t *testing.T) {
    InnerRequestFlag = true
    meta.SetDefaultPath()

    url := config.ApiUrl + "?productshort=ecs&name=CreateServers"
    request, err := http.NewRequest("GET", url, bytes.NewBuffer([]byte("")))

    assert.Equal(t, "GET", request.Method)
    if err == nil {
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
    mode := meta.AKSK
    expectCliRequest := &meta.CLIRequest{
        AuthMode: meta.AKSK,
        Method:   METHOD_GET,
        Scheme:   TAG_HTTPS,
        Host:     endpoint,
        Path:     path,
    }

    cliRequest := buildRequest(endpoint, path, mode)

    assert.Equal(t, expectCliRequest.Host, cliRequest.Host)
    assert.Equal(t, expectCliRequest.Path, cliRequest.Path)
    assert.Equal(t, expectCliRequest.AuthMode, cliRequest.AuthMode)
}
