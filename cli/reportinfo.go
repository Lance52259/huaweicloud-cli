// Copyright (c) Huawei Technologies Co., Ltd. 2020-2021. All rights reserved.
package cli

import (
    "bytes"
    "encoding/json"
    "hwcloudcli/config"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "io/ioutil"
    "net/http"
    "path/filepath"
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
    request, err := http.NewRequest(util.PostMethod, url, body)
    if err != nil {
        return
    }

    request.Header.Add(contentTypeKey, tagApplicationJson)

    err = getCredential(request, profile, profile.AuthMode, util.NullString)
    if err != nil {
        return
    }
    response, err := sendSimpleRequest(request, time.Second, 500*time.Millisecond, false)
    if err != nil || !util.IsSuccess(response.StatusCode) {
        if url == config.ReportInfoUrl {
            SendReportInfoRequest(reportInfo, config.ReportInfoUrlBackup, profile)
        }
    } else {
        saveReport(reportInfoTag)
    }
}

// 上报调用接口类信息
func SendCmdReportInfo(profile *config.Profile, command *Command) {
    defer wg.Done()
    var region string
    if profile != nil {
        region = profile.Region
    }
    operation, version := getOperationAndVersion(command.operation)
    reportInfo := ReportInfo{
        RegionId:     region,
        ProductShort: command.service,
        ApiName:      operation,
        InfoVersion:  version,
        ActionType:   debug,
    }
    SendReportInfoRequest(reportInfo, config.ReportInfoUrl, profile)
}

// 切分api接口名和版本号
func getOperationAndVersion(operation string) (string, string) {
    split := strings.Split(operation, util.RefSeparator)
    if len(split) == 2 {
        return split[0], split[1]
    }
    return operation, util.NullString
}

// 上报帮助类信息
func SendHelpReportInfo(service, operation string, serviceCmd meta.UserParams) {
    defer wg.Done()
    profile, err := getCurrentProfile(serviceCmd)
    if err != nil || profile.IsValid() != nil {
        return
    }
    operation, version := getOperationAndVersion(operation)
    actionType := view
    if service == util.NullString || operation == util.NullString {
        actionType = overview
    }
    reportInfo := ReportInfo{ProductShort: service, ApiName: operation, InfoVersion: version, ActionType: actionType}
    SendReportInfoRequest(reportInfo, config.ReportInfoUrl, &profile)
}

func isAlreadyTimeOut(flag string) bool {
    if flag == reportInfoTag && config.ReportInfoFlag != config.TrueStr {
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
