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

    if strings.EqualFold(command, "version") || strings.EqualFold(command, "update") || strings.EqualFold(command, "history") ||
        strings.EqualFold(command, "meta") || strings.EqualFold(command, "auto-complete") || strings.EqualFold(command, "un-complete") {
        return true
    }

    return false
}

func IsMultiLevelSystemCommand(command string) bool {

    return command == "configure"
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
    if len(input) == 2 && input[1] == "--help" {
        return false
    }

    // hcloud --param=XXX ... or hcloud --option ...
    if isParam(input[1]) {
        return false
    }

    return true
}

func restInvokeApi(url string, method string, contentType string) (*http.Response, error) {
    request, err := http.NewRequest(strings.ToUpper(method), url, nil)
    if err != nil {
        return nil, err
    }

    request.URL.Scheme = "https"
    request.Header.Add("content-type", contentType)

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
        fmt.Println(util.GetMessage1(util.MSG_PARAM_INVALID_ERROR, config.Language, singleCmd[2]))
        config.SingleCmdHelpWithoutParam(operation, description)
        return
    }
    historyCmdPath := util.GetLogPath() + util.HistoryLogFile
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

    if lines > RECORD_COUNT {
        begin := indexes[lines-RECORD_COUNT]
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
        if strings.HasPrefix(strings.ToLower(commandStr[index]), "--output_cols") {
            count3++
        }
        if strings.HasPrefix(strings.ToLower(commandStr[index]), "--output_rows") {
            count4++
        }
    }
    if count2 > 0 && (count3 > 0 || count4 > 0 ) || count1 > 0 && count2 > 0 {
        fmt.Println(util.GetMessage(util.MSG_INCORRECT_PARAMS_COMBINATION_ERROR,config.Language))
        return false
    } else if (count1 > 0 || count4 > 0) && count3 < 1 {
        fmt.Println(util.GetMessage(util.MSG_MISS_TABLE_PARAM_ERROR,config.Language))
        return false
    }
    return true
}