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

    if reportInfo.domainId != util.NullString {
        request.Header.Add(xDomainId, reportInfo.domainId)
    }
    request.Header.Add(contentTypeKey, tagApplicationJson)

    err = getCredential(request, meta.AkSk)
    if err != nil {
        util.CLIDebug("Get credential error:" + err.Error())
        return
    }
    response, err := sendRequest(request)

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
        if err = saveReport(userMessage); err != nil {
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
    if config.CurrentProfile.AuthMode == meta.XAuthToken {
        reportInfo.userId, reportInfo.domainId = GetUserIdAndDomainIdByToken(reportInfo.RegionId)
    } else if config.CurrentProfile.AuthMode == meta.AkSk {
        reportInfo.userId, reportInfo.domainId = GetUserIdAndDomainIdByAk()
    }
    return reportInfo
}

func isNoParam(commandStr []string) bool {
    for _, input := range commandStr {
        if strings.HasPrefix(input, util.ParamPrefix) {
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
        util.CLIDebug(fmt.Sprintf("Failed to invoke,err: %v.", err))
        return
    }

    cliRequest := buildRequest(definition.Request.Host, definition.Request.Path, meta.AkSk)
    cliRequest.XApiexplorerAuth = true
    response, err := restInvoke(cliRequest)
    if err != nil {
        util.CLIDebug(fmt.Sprintf("Failed to invoke,err: %v.", err))
        return
    }

    jsonBody := getResponseJsonBody(response)
    userId, isUserIdFlag := jsonBody[userIdTag].(string)

    domainId, isDomainIdFlag := jsonBody[domainIdTag].(string)
    if !isUserIdFlag || !isDomainIdFlag {
        util.CLIDebug(fmt.Sprintf("Failed to get userId or domainId,err: %v.", response.StatusCode))
    }

    return
}

// 通过token获取用户id和domainId
func GetUserIdAndDomainIdByToken(regionId string) (userId, domainId string) {
    flag, isMultiple, operation := isOperationValid(iamServer, keystoneValidateToken)
    if !flag {
        return
    }

    if strings.EqualFold(meta.EnvType, meta.BetaEnvironment) {
        regionId = defaultRegionValue
    } else {
        if regionId == util.NullString {
            regionList, err := GetApiRegionList(iamServer, operation, isMultiple)
            if err != nil || len(regionList.RegionList) < 1 {
                return
            }
            regionId = regionList.RegionList[0]
        }
    }

    definition, err := getProductTemplate(iamServer, operation, regionId, isMultiple)

    if err != nil {
        util.CLIDebug(fmt.Sprintf("Failed to get product template,err: %v.", err))
        return
    }

    cliRequest := buildRequest(definition.Request.Host, definition.Request.Path, meta.XAuthToken)
    currentToken, err := config.CurrentProfile.GetEncryptToken()
    if err != nil || currentToken == util.NullString {
        util.CLIDebug(fmt.Sprintf("Failed to get current token."))
        return
    }
    cliRequest.Headers = []string{
        fmt.Sprintf("--X-Subject-Token=%v", currentToken),
    }
    cliRequest.XApiexplorerAuth = true

    response, err := restInvoke(cliRequest)
    if err != nil {
        util.CLIDebug(fmt.Sprintf("Failed to invoke,err: %v.", err))
        return
    }

    jsonBody := getResponseJsonBody(response)

    if tokenMap, ok := jsonBody[token].(map[string]interface{}); ok {
        if userMap, ok := tokenMap[user].(map[string]interface{}); ok {
            var isUserIdFlag bool
            var isDomainIdFlag bool

            if domainMap, ok := userMap[domain].(map[string]interface{}); ok {
                if domainId, isDomainIdFlag = domainMap[id].(string); !isDomainIdFlag {
                    util.CLIDebug(fmt.Sprintf("Failed to get domainId: %v.", response.StatusCode))
                }
            }
            if userId, isUserIdFlag = userMap[id].(string); !isUserIdFlag {
                util.CLIDebug(fmt.Sprintf("Failed to get userId : %v.", response.StatusCode))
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
        util.CLIDebug(fmt.Sprintf("Failed to read response: %v.", err))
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
            util.CLIDebug(fmt.Sprintf("Failed to conver response body to map: %v.", err))
        }
    } else {
        util.CLIDebug(fmt.Sprintf("Status code failed: %v.", bodyStr))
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
    reportBytes, err := json.MarshalIndent(userMessage, util.NullString, util.Tabs)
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
