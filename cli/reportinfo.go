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

const (
    id          = "id"
    user        = "user"
    token       = "token"
    domain      = "domain"
    userIdTag   = "user_id"
    domainIdTag = "domain_id"
)
// 上报用户信息对象
type ReportInfo struct {
    RegionId     string     `json:"region_id,omitempty"`
    ProductShort string     `json:"product_short,omitempty"`
    ApiName      string     `json:"api_name,omitempty"`
    InfoVersion  string     `json:"info_version,omitempty"`
    ActionType   ActionType `json:"action_type,omitempty"`
    domainId     string
    userId       string
}

// 构建上报用户信息对象的默认类型
func CreateReportInfo() ReportInfo {
    return ReportInfo{
        ActionType: debug,
    }
}

// 上报用户使用信息
func SendReportInfoRequest(reportInfo ReportInfo, url string) {
    userMessage := getReportMessage()
    if !isNeedSendReportInfo(userMessage, reportInfo.userId) {
        return
    }
    jsons, err := json.Marshal(reportInfo)
    if err != nil {
        util.CLIDebug("cli.SendReportInfoRequest Marshal reportInfo error:" + err.Error())
        return
    }

    util.CLIDebug("report info by url:" + url)
    util.CLIDebug("report info by body:" + string(jsons))
    body := bytes.NewReader(jsons)
    request, err := http.NewRequest(postMethod, url, body)
    if err != nil {
        util.CLIDebug("cli.SendReportInfoRequest NewRequest error:" + err.Error())
        return
    }

    if reportInfo.domainId != config.NullString {
        request.Header.Add(xDomainId, reportInfo.domainId)
    }
    request.Header.Add(contentTypeKey, tagApplicationJson)

    err = getCredential(request, meta.AkSk)
    if err != nil {
        util.CLIDebug("cli.SendReportInfoRequest getCredential error:" + err.Error())
        return
    }
    response, err := sendRequest(request)

    if err != nil {
        if url == config.ReportInfoUrl {
            url = config.ReportInfoUrlBack
            SendReportInfoRequest(reportInfo, url)
        }
        util.CLIDebug("cli.SendReportInfoRequest sendRequest error:" + err.Error())
        return
    }

    if !isSuccess(response.StatusCode) {
        if url == config.ReportInfoUrl {
            url = config.ReportInfoUrlBack
            SendReportInfoRequest(reportInfo, url)
            util.CLIDebug(fmt.Sprintf("cli.SendReportInfoRequest response StatusCode is failed: %v", response.StatusCode))
        }
    } else {
        if err = saveReport(userMessage); err != nil {
            util.CLIDebug("cli.SendReportInfoRequest save failed")
        }
        util.CLIDebug(fmt.Sprintf("cli.SendReportInfoRequest response StatusCode is success: %v", response.StatusCode))
    }
}

// 构建上报用户信息
func ConstructReportInfo(operation, regionValue string, commandStr []string) ReportInfo {
    reportInfo := CreateReportInfo()
    if len(commandStr) > 1 && !strings.HasPrefix(commandStr[1], config.ParamOnePrefix) {
        reportInfo.ProductShort = commandStr[1]
    }

    if operation != config.NullString {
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

    if reportInfo.ApiName == config.NullString || operation == config.NullString {
        reportInfo.ActionType = overview
    }

    if regionValue == config.NullString {
        regionValue, _ = getRegionForYaml(commandStr, reportInfo.ProductShort, operation, true)
    }
    reportInfo.RegionId = regionValue
    if config.CurrentProfile.AuthMode == meta.XAuthToken {
        reportInfo.userId, reportInfo.domainId = GetUserIdAndDomainIdByToken(reportInfo.RegionId)
    } else if config.CurrentProfile.AuthMode == meta.AkSk {
        reportInfo.userId, reportInfo.domainId = GetUserIdAndDomainIdByAk()
    }
    return reportInfo
}

func isNoParam(commandStr []string) bool {
    for _, input := range commandStr {
        if strings.HasPrefix(input, config.ParamPrefix) {
            return false
        }
    }
    return true
}

// 通过AKSK获取用户id和doaminId
func GetUserIdAndDomainIdByAk() (userId, domainId string) {
    flag, isMultiple, operation := isOperationValid(projectManServer, currentUserInfo)
    if !flag {
        return
    }

    regionList, err := GetApiRegionList(projectManServer, operation, isMultiple)
    if err != nil || len(regionList.RegionList) < 1 {
        return
    }

    var regionId string

    if strings.EqualFold(meta.EnvType, meta.BetaEnvironment) {
        regionId = regionList.RegionList[0]
    } else {
        regionId = "cn-north-4"
    }

    definition, err := getProductTemplate(projectManServer, operation, regionId, isMultiple)
    if err != nil {
        util.CLIDebug(fmt.Sprintf("cli.GetUserIdAndDomainIdByAk restInvoke failed:%v", err))
        return
    }

    cliRequest := buildRequest(definition.Request.Host, definition.Request.Path, meta.AkSk)
    cliRequest.XApiexplorerAuth = true
    response, err := restInvoke(cliRequest)
    if err != nil {
        util.CLIDebug(fmt.Sprintf("cli.GetUserIdAndDomainIdByAk restInvoke failed:%v", err))
        return
    }

    jsonBody := getResponseJsonBody(response)
    userId, isUserIdFlag := jsonBody[userIdTag].(string)

    domainId, isDomainIdFlag := jsonBody[domainIdTag].(string)
    if !isUserIdFlag || !isDomainIdFlag {
        util.CLIDebug(fmt.Sprintf("cli.GetUserIdAndDomainIdByAk get userId or domainId failed:%v", response.StatusCode))
    }

    return
}

// 通过token获取用户id和doaminId
func GetUserIdAndDomainIdByToken(regionId string) (userId, domainId string) {
    flag, isMultiple, operation := isOperationValid(iamServer, keystoneValidateToken)
    if !flag {
        return
    }

    if strings.EqualFold(meta.EnvType, meta.BetaEnvironment) {
        regionId = defaultRegionValue
    } else {
        if regionId == config.NullString {
            regionList, err := GetApiRegionList(iamServer, operation, isMultiple)
            if err != nil || len(regionList.RegionList) < 1 {
                return
            }
            regionId = regionList.RegionList[0]
        }
    }

    definition, err := getProductTemplate(iamServer, operation, regionId, isMultiple)

    if err != nil {
        util.CLIDebug(fmt.Sprintf("cli.GetUserIdAndDomainIdByToken getProductTemplate failed:%v", err))
        return
    }

    cliRequest := buildRequest(definition.Request.Host, definition.Request.Path, meta.XAuthToken)
    cliRequest.Headers = []string{
        fmt.Sprintf("--X-Subject-Token=%v", config.CurrentProfile.GetEncryptToken()),
    }
    cliRequest.XApiexplorerAuth = true

    response, err := restInvoke(cliRequest)
    if err != nil {
        util.CLIDebug(fmt.Sprintf("cli.GetUserIdAndDomainIdByToken restInvoke failed:%v", err))
        return
    }

    jsonBody := getResponseJsonBody(response)

    if tokenMap, ok := jsonBody[token].(map[string]interface{}); ok {
        if userMap, ok := tokenMap[user].(map[string]interface{}); ok {
            var isUserIdFlag bool
            var isDomainIdFlag bool

            if domainMap, ok := userMap[domain].(map[string]interface{}); ok {
                if domainId, isDomainIdFlag = domainMap[id].(string); !isDomainIdFlag {
                    util.CLIDebug(fmt.Sprintf("cli.GetUserIdAndDomainIdByToken get domainId failed:%v", response.StatusCode))
                }
            }
            if userId, isUserIdFlag = userMap[id].(string); !isUserIdFlag {
                util.CLIDebug(fmt.Sprintf("cli.GetUserIdAndDomainIdByToken get userId failed:%v", response.StatusCode))
            }
            return
        }
    }

    return
}

// 解析response的body
func getResponseJsonBody(response *http.Response) map[string]interface{} {
    var bodyMap = make(map[string]interface{})
    bodyByte, err := ioutil.ReadAll(response.Body)
    if err != nil {
        util.CLIDebug(fmt.Sprintf("cli.getResponseJsonBody Read response failed:%v", err))
    }

    defer func() {
        if response != nil {
            err = response.Body.Close()
        }
    }()

    // body maybe read more than one times
    response.Body = ioutil.NopCloser(bytes.NewBuffer(bodyByte))
    bodyStr := string(bodyByte)

    if isSuccess(response.StatusCode) {
        err := util.ConvertStrToMap(bodyStr, &bodyMap)
        if err != nil {
            util.CLIDebug(fmt.Sprintf("cli.ConvertStrToMap Read response failed:%v", err))
        }
    } else {
        util.CLIDebug(fmt.Sprintf("cli.getResponseJsonBody response StatusCode failed:%v", bodyStr))
    }
    return bodyMap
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

    if config.CurrentProfile.ProfileName == config.NullString {
        profile, err := config.GetProfile(profileName, paramKey)
        if err != nil {
            return
        }
        config.CurrentProfile = profile
    }
    if config.CurrentProfile.XAuthToken == config.NullString && (config.CurrentProfile.AccessKeyId == config.NullString || config.CurrentProfile.SecretAccessKey == config.NullString) {
        return
    }
    debugTemp := util.DebugMode
    util.DebugMode = false
    reportInfo := ConstructReportInfo(operation, config.NullString, commandStr)
    SendReportInfoRequest(reportInfo, config.ReportInfoUrl)
    util.DebugMode = debugTemp
}

func isNeedSendReportInfo(userMessage map[string]string, userId string) bool {

    today := time.Now().Format("20060102")
    if lastReportTime, ok := userMessage[userId]; ok {
        if lastReportTime >= today {
            return false
        }
    }
    userMessage[userId] = today
    return true
}

func saveReport(userMessage map[string]string) (err error) {
    reportBytes, err := json.MarshalIndent(userMessage, config.NullString, util.Tabs)
    if err != nil {
        return
    }
    path := meta.GetRootPath() + meta.ReportMessageFile
    return ioutil.WriteFile(path, reportBytes, 0600)
}

func getReportMessage() map[string]string {
    userMessage := make(map[string]string)
    fileName := meta.GetRootPath() + meta.ReportMessageFile
    b, err := ioutil.ReadFile(fileName)
    if err != nil {
        return userMessage
    }

    err = json.Unmarshal([]byte(string(b)), &userMessage)
    if err != nil {
        return userMessage
    }
    return userMessage
}
