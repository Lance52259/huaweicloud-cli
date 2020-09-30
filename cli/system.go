/*
Copyright (c) Huawei Technologies Co., Ltd. 2020-2020. All rights reserved.
*/
package cli

import (
    "fmt"
    "hwcloudcli/config"
    "hwcloudcli/util"
    "io/ioutil"
    "net/http"
    "strings"
)

// 判断是否是version、update、history、mate命令
func IsSingleSystemCommand(command string) bool {
    return strings.EqualFold(command, versionOperate) || strings.EqualFold(command, updateOperate) || strings.EqualFold(command, historyOperate) ||
        strings.EqualFold(command, metaOperate)

}

// 判断是否是configure、auto-complete命令
func IsMultiLevelSystemCommand(command string) bool {
    return strings.EqualFold(command, configureOperate) || strings.EqualFold(command, autoCompleteOperate)
}

// 判断是否是系统命令
func IsSystemCommand(command string) bool {
    return IsSingleSystemCommand(command) || IsMultiLevelSystemCommand(command)
}

// 校验传入的命令是否是hcloud和hcloud --help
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

func getHistoryCommand(singleCmd []string) {
    operation := singleCmd[1]
    description := util.GetMessage(util.MSG_HISTORY_USAGE_TIP, config.Language)
    if util.IsHelp(singleCmd) {
        config.SingleCmdHelpWithoutParam(operation, description)
        return
    }

    if len(singleCmd) > 2 {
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
