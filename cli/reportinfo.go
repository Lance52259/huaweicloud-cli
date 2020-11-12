// Copyright (c) Huawei Technologies Co., Ltd. 2020-2020. All rights reserved.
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
func SendReportInfoRequest(reportInfo ReportInfo, url string) {
    if !isNeedSendReportInfo() {
        return
    }
    jsons, err := json.Marshal(reportInfo)
    if err != nil {
        util.CLIDebug("Marshal reportInfo error:" + err.Error())
        return
    }

    util.CLIDebug("Report info by url:" + url)
    util.CLIDebug("Report info by body:" + string(jsons))
    body := bytes.NewReader(jsons)
    request, err := http.NewRequest(postMethod, url, body)
    if err != nil {
        util.CLIDebug("New request error:" + err.Error())
        return
    }

    request.Header.Add(contentTypeKey, tagApplicationJson)

    err = getCredential(request, meta.AkSk)
    if err != nil {
        util.CLIDebug("Get credential error:" + err.Error())
        return
    }
    response, err := sendRequest(request, false)

    if err != nil {
        if url == config.ReportInfoUrl {
            url = config.ReportInfoUrlBack
            SendReportInfoRequest(reportInfo, url)
        }
        util.CLIDebug("Send request error:" + err.Error())
        return
    }

    if !isSuccess(response.StatusCode) {
        if url == config.ReportInfoUrl {
            url = config.ReportInfoUrlBack
            SendReportInfoRequest(reportInfo, url)
            util.CLIDebug(fmt.Sprintf("Status code is failed: %v", response.StatusCode))
        }
    } else {
        if err = saveReport(); err != nil {
            util.CLIDebug("Failed to save report.")
        }
        util.CLIDebug(fmt.Sprintf("Status code is success: %v", response.StatusCode))
    }
}

// 构建上报用户信息
func ConstructReportInfo(operation, regionValue string, commandStr []string) ReportInfo {
    reportInfo := CreateReportInfo()
    if len(commandStr) > 1 && !strings.HasPrefix(commandStr[1], config.ParamOnePrefix) {
        reportInfo.ProductShort = commandStr[1]
    }

    if operation != util.NullString {
        split := strings.Split(operation, refSeparator)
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

// 上报帮助类信息
func SendHelpReportInfo(operation string, commandStr []string) {
    var profileName string
    profileValue, paramKey := getReservedItemValueByName(commandStr, config.ProfileField)
    if len(profileValue) > 0 {
        profileName = profileValue
    }

    if config.CurrentProfile.ProfileName == util.NullString {
        profile, err := config.GetProfile(profileName, paramKey)
        if err != nil {
            return
        }
        config.CurrentProfile = profile
    }
    if config.CurrentProfile.XAuthToken == util.NullString && (config.CurrentProfile.AccessKeyId == util.NullString || config.CurrentProfile.SecretAccessKey == util.NullString) {
        return
    }
    debugTemp := util.DebugMode
    util.DebugMode = false
    reportInfo := ConstructReportInfo(operation, util.NullString, commandStr)
    SendReportInfoRequest(reportInfo, config.ReportInfoUrl)
    util.DebugMode = debugTemp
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
