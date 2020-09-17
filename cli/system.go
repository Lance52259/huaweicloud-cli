package cli

import (
    "fmt"
    "hwcloudcli/config"
    "hwcloudcli/util"
    "io/ioutil"
    "net/http"
    "strings"
)

func IsSingleSystemCommand(command string) bool {

    return strings.EqualFold(command, versionOperate) || strings.EqualFold(command, updateOperate) || strings.EqualFold(command, historyOperate) ||
        strings.EqualFold(command, metaOperate)

}

func IsMultiLevelSystemCommand(command string) bool {

    return strings.EqualFold(command, configureOperate) || strings.EqualFold(command, autoCompleteOperate)
}

func IsSystemCommand(command string) bool {
    return IsSingleSystemCommand(command) || IsMultiLevelSystemCommand(command)
}

func PreCheckInput(input []string) bool {

    // hcloud
    if len(input) < 2 {
        return false
    }

    // hcloud --help
    if len(input) == 2 && input[1] == paramHelp {
        return false
    }

    return true
}

func restInvokeApi(url string, method string, contentType string) (*http.Response, error) {
    request, err := http.NewRequest(strings.ToUpper(method), url, nil)
    if err != nil {
        return nil, err
    }

    request.URL.Scheme = tagHttps
    request.Header.Add(contentTypeKey, contentType)

    response, err := sendRequest(request)
    if err != nil {
        return nil, err
    }

    return response, err
}

func GetHistoryCommand(singleCmd []string) {
    operation := singleCmd[1]
    description := util.GetMessage(util.MSG_HISTORY_USAGE_TIP, config.Language)
    if IsHelp(singleCmd) {
        config.SingleCmdHelpWithoutParam(operation, description)
        return
    }

    if len(singleCmd) != 2 {
        util.Errorln(util.GetMessageWithOneParam(util.MSG_PARAM_INVALID_ERROR, config.Language, singleCmd[2]))
        config.SingleCmdHelpWithoutParam(operation, description)
        return
    }
    logPath, err := util.GetLogPath()
    if err != nil {
        util.Errorln(util.GetMessage(util.MSG_GET_HISTORY_LOG_FAILED_ERROR, config.Language))
        return
    }
    historyCmdPath := logPath + util.HistoryLogFile
    historyCmdBytes, err := ioutil.ReadFile(historyCmdPath)
    if err != nil {
        // 文件不存在，认为是没有记录
        return
    }

    var lines int
    indexes := make(map[int]int)
    for i, d := range historyCmdBytes {
        if d == '\n' {
            lines++
            indexes[lines] = i
        }
    }

    if lines > recordCount {
        begin := indexes[lines-recordCount]
        fmt.Print(string(historyCmdBytes[begin+1:]))
    } else {
        fmt.Print(string(historyCmdBytes[:]))
    }
}

func preCheckTableParam(commandStr []string) bool {
    var count1 int
    var count2 int
    var count3 int
    var count4 int
    for index := 0; index < len(commandStr); index++ {
        if strings.EqualFold(commandStr[index], "--output=table") {
            count1++
        }
        if strings.EqualFold(commandStr[index], "--output=json") {
            count2++
        }
        if strings.HasPrefix(strings.ToLower(commandStr[index]), paramOutputCols) {
            count3++
        }
        if strings.HasPrefix(strings.ToLower(commandStr[index]), paramOutputRows) {
            count4++
        }
    }
    if count2 > 0 && (count3 > 0 || count4 > 0 || count1 > 0) || count1 > 0 && count2 > 0 {
        util.Errorln(util.GetMessage(util.MSG_INCORRECT_PARAMS_COMBINATION_ERROR, config.Language))
        return false
    }
    return true
}
