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
    "path/filepath"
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
    Time         time.Time `json:"time,omitempty"`
    PromptUpdate time.Time `json:"prompt_update,omitempty"`
}

// 构建上报用户信息对象的默认类型
func CreateReportInfo() ReportInfo {
    return ReportInfo{
        ActionType: debug,
    }
}

// 上报用户使用信息
func SendReportInfoRequest(reportInfo ReportInfo, url string, profile *config.Profile) {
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

    err = getCredential(request, profile, profile.AuthMode)
    if err != nil {
        return
    }
    response, err := sendReportRequest(request)
    if err != nil || !isSuccess(response.StatusCode) {
        if url == config.ReportInfoUrl {
            SendReportInfoRequest(reportInfo, config.ReportInfoUrlBackup, profile)
        }
    } else {
        saveReport("time")
    }
}

func sendReportRequest(request *http.Request) (*http.Response, error) {
    client, err := buildHttpClient(time.Second, 500*time.Millisecond)
    if err != nil {
        return nil, err
    }
    request.Header.Add(userAgentKey, fmt.Sprintf(userAgentValue, config.GetVersion(), runtime.GOOS, runtime.GOARCH))
    return client.Do(request)
}

// 构建上报用户信息
func ConstructReportInfo(operation, regionValue string, commandStr []string) (ReportInfo, error) {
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
    var err error
    if regionValue == util.NullString {
        regionValue, _, err = getRegionForYaml(commandStr, reportInfo.ProductShort, operation, true)
        if err != nil {
            return reportInfo, err
        }
    }
    reportInfo.RegionId = regionValue
    return reportInfo, nil
}

// 上报调用接口类信息
func SendCmdReportInfo(operation string, profile *config.Profile, commandStr []string) {
    defer wg.Done()
    reportInfo, err := ConstructReportInfo(operation, profile.Region, commandStr)
    if err != nil {
        return
    }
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
    if err != nil || profile.IsValid() != nil {
        return
    }

    reportInfo, err := ConstructReportInfo(operation, util.NullString, commandStr)
    if err != nil {
        return
    }
    SendReportInfoRequest(reportInfo, config.ReportInfoUrl, &profile)
}

func isAlreadyTimeOut(flag string) bool {
    if flag == reportInfoTag && config.ReportInfoFlag != "true" {
        return false
    }
    today := time.Now()
    compareTime := time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, today.Location())

    reportFile, err := getReportMessage()
    if err != nil {
        return true
    }
    if flag == reportInfoTag {
        return reportFile.Time.Before(compareTime)
    } else if flag == promptUpdateTag {
        return reportFile.PromptUpdate.Before(compareTime)
    }
    return false
}

func saveReport(flag string) {
    reportFile, err := getReportMessage()
    if err != nil {
        reportFile = ReportFile{}
    }
    if flag == reportInfoTag {
        reportFile.Time = time.Now()
    } else if flag == promptUpdateTag {
        reportFile.PromptUpdate = time.Now()
    } else {
        return
    }

    reportBytes, err := json.Marshal(reportFile)
    if err != nil {
        return
    }
    path := filepath.Join(meta.GetRootPath(), meta.ReportMessageFile)
    err = ioutil.WriteFile(path, reportBytes, 0600)
    if err != nil {
        return
    }
}

func getReportMessage() (ReportFile, error) {
    var reportFile ReportFile
    fileName := filepath.Join(meta.GetRootPath(), meta.ReportMessageFile)
    b, err := ioutil.ReadFile(fileName)
    if err != nil {
        return reportFile, err
    }

    err = json.Unmarshal(b, &reportFile)
    return reportFile, err
}
