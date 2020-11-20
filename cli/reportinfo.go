// Copyright (c) Huawei Technologies Co., Ltd. 2020-2020. All rights reserved.
package cli

import (
    "bytes"
    "crypto/tls"
    "encoding/json"
    "fmt"
    "hwcloudcli/config"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "io/ioutil"
    "net"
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
func SendReportInfoRequest(reportInfo ReportInfo, url string) {
    defer wg.Done()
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

    tempProfile := config.GetCurrentProfile()
    err = getCredential(request, tempProfile.AuthMode)
    if err != nil {
        return
    }

    response, err := sendReportRequest(request)
    if err != nil {
        if url == config.ReportInfoUrl {
            url = config.ReportInfoUrlBack
            go SendReportInfoRequest(reportInfo, url)
            wg.Add(1)
        }
        return
    }

    if !isSuccess(response.StatusCode) {
        if url == config.ReportInfoUrl {
            url = config.ReportInfoUrlBack
            go SendReportInfoRequest(reportInfo, url)
            wg.Add(1)
        }
    } else if err := saveReport(); err != nil {
        return
    }
}

func sendReportRequest(request *http.Request) (*http.Response, error) {
    client := &http.Client{
        // 指定此客户端请求的时间限制。超时包括连接时间、任何重定向和读取响应正文。零表示没有超时
        Timeout: 500 * time.Millisecond,
        Transport: &http.Transport{
            Proxy: http.ProxyFromEnvironment,
            DialContext: (&net.Dialer{
                // 拨号等待连接完成的最大时间，零表示没有超时
                Timeout: 200 * time.Millisecond,
                // 指定活动网络连接的保活探测间隔。如果为零，则使用默认值（当前为15秒）发送保活探测（如果协议和操作系统支持）。
                KeepAlive: 30 * time.Second,
                DualStack: true,
            }).DialContext,
            ForceAttemptHTTP2: true,
            MaxIdleConns:      100,
            // 空闲（保持活动）连接在关闭它之前保持空闲的最长时间。
            IdleConnTimeout: 90 * time.Second,
            // 等待TLS握手的最大时长，零表示没有超时
            TLSHandshakeTimeout: 10 * time.Second,
            // 指定在请求具有“Expect: 100-continue”标头时，在完全写入请求标头后等待服务器的第一个响应标头的时间量。零表示没有超时，并导致立即发送正文，而无需等待服务器批准。此时间不包括发送请求头的时间。
            ExpectContinueTimeout: 1 * time.Second,
            TLSClientConfig:       &tls.Config{MinVersion: tls.VersionTLS12, MaxVersion: tls.VersionTLS13},
        },
    }

    if InnerRequestFlag {
        client = &http.Client{
            Timeout: 500 * time.Millisecond,
            Transport: &http.Transport{
                DialContext: (&net.Dialer{
                    // 拨号等待连接完成的最大时间，零表示没有超时
                    Timeout: 200 * time.Millisecond,
                }).DialContext,
                TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
            },
        }
    }
    request.Header.Add(userAgentKey, fmt.Sprintf(userAgentValue, config.GetVersion(), runtime.GOOS, runtime.GOARCH))
    return client.Do(request)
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
    reportInfo := ConstructReportInfo(operation, util.NullString, commandStr)
    go SendReportInfoRequest(reportInfo, config.ReportInfoUrl)
    wg.Add(1)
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
