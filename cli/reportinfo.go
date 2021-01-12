// Copyright (c) Huawei Technologies Co., Ltd. 2020-2021. All rights reserved.
package cli

import (
    "bytes"
    "encoding/json"
    "fmt"
    "hwcloudcli/config"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "io/ioutil"
    "net/http"
    "runtime"
    "strings"
    "time"
)

// 上报用户信息对象
type ReportInfo struct {
    RegionId     string     `json:"region_id,omitempty"`
    ProductShort string     `json:"product_short,omitempty"`
    ApiName      string     `json:"api_name,omitempty"`
    InfoVersion  string     `json:"info_version,omitempty"`
    ActionType   ActionType `json:"action_type,omitempty"`
}

// 上报用户信息本地记录
type ReportFile struct {
    Time time.Time `json:"time,omitempty"`
}

// 构建上报用户信息对象的默认类型
func CreateReportInfo() ReportInfo {
    return ReportInfo{
        ActionType: debug,
    }
}

// 上报用户使用信息
func SendReportInfoRequest(reportInfo ReportInfo, url string, tempProfile config.Profile) {
    if !isNeedSendReportInfo() {
        return
    }
    jsons, err := json.Marshal(reportInfo)
    if err != nil {
        return
    }

    body := bytes.NewReader(jsons)
    request, err := http.NewRequest(postMethod, url, body)
    if err != nil {
        return
    }

    request.Header.Add(contentTypeKey, tagApplicationJson)

    err = getCredential(request, tempProfile, tempProfile.AuthMode)
    if err != nil {
        return
    }

    response, err := sendReportRequest(request)
    if err != nil || !isSuccess(response.StatusCode) {
        if url == config.ReportInfoUrl {
            SendReportInfoRequest(reportInfo, config.ReportInfoUrlBackup, tempProfile)
        }
    } else if err := saveReport(); err != nil {
        return
    }
}

func sendReportRequest(request *http.Request) (*http.Response, error) {
    client := buildHttpClient(500*time.Millisecond, 200*time.Millisecond)
    request.Header.Add(userAgentKey, fmt.Sprintf(userAgentValue, config.GetVersion(), runtime.GOOS, runtime.GOARCH))
    return client.Do(request)
}

// 构建上报用户信息
func ConstructReportInfo(operation, regionValue string, commandStr []string) ReportInfo {
    reportInfo := CreateReportInfo()
    if len(commandStr) > 1 && !strings.HasPrefix(commandStr[1], util.ParamOnePrefix) {
        reportInfo.ProductShort = commandStr[1]
    }

    if operation != util.NullString {
        split := strings.Split(operation, util.RefSeparator)
        if len(split) == 2 {
            reportInfo.ApiName = split[0]
            reportInfo.InfoVersion = split[1]
        } else {
            reportInfo.ApiName = commandStr[2]
        }
    }

    if util.IsHelp(commandStr) {
        reportInfo.ActionType = view
    }

    if reportInfo.ApiName == util.NullString || operation == util.NullString {
        reportInfo.ActionType = overview
    }

    if regionValue == util.NullString {
        regionValue, _ = getRegionForYaml(commandStr, reportInfo.ProductShort, operation, true)
    }
    reportInfo.RegionId = regionValue
    return reportInfo
}

func buildRequest(endpoint string, path string, mode meta.AuthMode) *meta.CLIRequest {
    cliRequest := new(meta.CLIRequest)
    cliRequest.Method = getMethod
    cliRequest.Scheme = tagHttps
    cliRequest.Host = endpoint
    cliRequest.Path = path
    cliRequest.AuthMode = mode
    return cliRequest
}

// 上报调用接口类信息
func SendCmdReportInfo(operation string, profile config.Profile, commandStr []string) {
    defer wg.Done()
    reportInfo := ConstructReportInfo(operation, profile.Region, commandStr)
    SendReportInfoRequest(reportInfo, config.ReportInfoUrl, profile)
}

// 上报帮助类信息
func SendHelpReportInfo(operation string, commandStr []string) {
    defer wg.Done()
    var profileName string
    profileValue, paramKey := getReservedItemValueByName(commandStr, config.ProfileField)
    if len(profileValue) > 0 {
        profileName = profileValue
    }

    profile, err := config.GetProfile(profileName, paramKey)
    if err != nil || !isProfileValid(profile) {
        return
    }

    reportInfo := ConstructReportInfo(operation, util.NullString, commandStr)
    SendReportInfoRequest(reportInfo, config.ReportInfoUrl, profile)
}

func isProfileValid(profile config.Profile) bool {
    if profile.AuthMode == meta.AkSk && profile.AccessKeyId != util.NullString && profile.SecretAccessKey != util.NullString {
        return true
    }
    if profile.AuthMode == meta.XAuthToken && profile.XAuthToken != util.NullString {
        return true
    }
    return false
}

func isNeedSendReportInfo() bool {
    today := time.Now()
    compareTime := time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, today.Location())
    reportFile, err := getReportMessage()
    if err != nil {
        return true
    }
    if reportFile.Time.Before(compareTime) {
        return true
    }
    return false
}

func saveReport() error {
    var reportFile ReportFile
    reportFile.Time = time.Now()
    reportBytes, err := json.Marshal(reportFile)
    if err != nil {
        return err
    }
    path := meta.GetRootPath() + meta.ReportMessageFile
    return ioutil.WriteFile(path, reportBytes, 0600)
}

func getReportMessage() (ReportFile, error) {
    var reportFile ReportFile
    fileName := meta.GetRootPath() + meta.ReportMessageFile
    b, err := ioutil.ReadFile(fileName)
    if err != nil {
        return reportFile, err
    }

    err = json.Unmarshal(b, &reportFile)
    return reportFile, err
}
