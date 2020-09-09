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
    id    = "id"
    user  = "user"
    token = "token"

    userIdTag   = "user_id"
    domainIdTag = "domain_id"
)

type ReportInfo struct {
    RegionId     string     `json:"region_id,omitempty"`
    ProductShort string     `json:"product_short,omitempty"`
    ApiName      string     `json:"api_name,omitempty"`
    InfoVersion  string     `json:"info_version,omitempty"`
    UserId       string     `json:"user_id,omitempty"`
    DomainId     string     `json:"domain_id,omitempty"`
    ActionType   ActionType `json:"action_type,omitempty"`
}

func CreateReportInfo() ReportInfo {
    return ReportInfo{
        ActionType: debug,
    }
}

// 上报用户使用信息
func SendReportInfoRequest(reportInfo ReportInfo, url string) {
    if !isNeedSendReportInfo(reportInfo.UserId) {
        return
    }

    jsons, err := json.Marshal(reportInfo)
    if err != nil {
        util.CLIDebug("cli.SendReportInfoRequest Marshal reportInfo error:" + err.Error())
        return
    }

    // 对打印信息进行脱敏处理
    bodyStr := string(jsons)
    if reportInfo.UserId != config.NullString {
        desensitizedUserId := util.Desensitized(reportInfo.UserId)
        bodyStr = strings.Replace(bodyStr, reportInfo.UserId, desensitizedUserId, -1)
    }
    if reportInfo.DomainId != config.NullString {
        desensitizedDomainId := util.Desensitized(reportInfo.DomainId)
        bodyStr = strings.Replace(bodyStr, reportInfo.DomainId, desensitizedDomainId, -1)
    }

    util.CLIDebug("report info by url:" + url)
    util.CLIDebug("report info by body:" + bodyStr)
    body := bytes.NewReader(jsons)
    request, err := http.NewRequest(postMethod, url, body)
    if err != nil {
        util.CLIDebug("cli.SendReportInfoRequest NewRequest error:" + err.Error())
        return
    }

    request.Header.Add(contentTypeKey, tagApplicationJson)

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
        util.CLIDebug(fmt.Sprintf("cli.SendReportInfoRequest response StatusCode is success: %v", response.StatusCode))
    }
}

func ConstructReportInfo(operation string, commandStr []string) ReportInfo {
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

    if IsHelp(commandStr) {
        reportInfo.ActionType = view
    }

    if reportInfo.ApiName == config.NullString || operation == config.NullString {
        reportInfo.ActionType = overview
    }

    reportInfo.RegionId = getRegionForYaml(commandStr, reportInfo.ProductShort)

    if config.CurrentProfile.AuthMode == meta.XAuthToken {
        reportInfo.UserId, reportInfo.DomainId = GetUserIdAndDomainIdByToken(reportInfo.RegionId)
    } else if config.CurrentProfile.AuthMode == meta.AkSk {
        reportInfo.UserId, reportInfo.DomainId = GetUserIdAndDomainIdByAk()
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

    if strings.EqualFold(meta.EnvType, "beta") {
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

func GetUserIdAndDomainIdByToken(regionId string) (userId, domainId string) {

    flag, isMultiple, operation := isOperationValid(iamServer, keystoneValidateToken)
    if !flag {
        return
    }

    if strings.EqualFold(meta.EnvType, "beta") {
        regionId = "cn-north-7"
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

            if domainMap, ok := userMap[config.Domain].(map[string]interface{}); ok {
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
            util.CLIDebug(util.GetMessage(util.MSG_OUTPUT_UNKNOW_ERROR, config.Language))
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

    if profileValue := getItemValueByName(commandStr, config.ProfileField); len(profileValue) > 0 {
        profileName = profileValue
    }

    if config.CurrentProfile.ProfileName == config.NullString {
        profile, err := config.GetProfile(profileName)
        if err == nil {
            config.CurrentProfile = profile
        }
        if err != nil && (config.CurrentProfile.AuthMode == meta.XAuthToken || config.CurrentProfile.AuthMode == meta.AkSk) {
            return
        }
    }

    debugTemp := util.DebugMode
    util.DebugMode = false
    reportInfo := ConstructReportInfo(operation, commandStr)
    util.DebugMode = debugTemp
    SendReportInfoRequest(reportInfo, config.ReportInfoUrl)
}

func isNeedSendReportInfo(userId string) bool {
    userMessage := getReportMessage()
    today := time.Now().Format("20060102")
    if lastReportTime, ok := userMessage[userId]; ok {
        if lastReportTime >= today {
            return false
        }
    }
    userMessage[userId] = today
    err := saveReport(userMessage)
    if err != nil {
        return true
    }
    return true
}

func saveReport(userMessage map[string]string) (err error) {
    reportBytes, err := json.MarshalIndent(userMessage, config.NullString, "\t")
    if err != nil {
        return err
    }
    path := meta.GetRootPath() + meta.ReportMessageFile
    err = ioutil.WriteFile(path, reportBytes, 0600)
    if err != nil {
        return err
    }
    return nil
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
