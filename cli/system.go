package cli

import (
	"fmt"
	"hwcloudcli/config"
	"hwcloudcli/util"
	"io/ioutil"
	"net/http"
	"runtime"
	"strings"
)

func IsSingleSystemCommand(command string) bool {

	if "version" == command || "update" == command || "history" == command ||
		"login" == command || "meta" == command {
		return true
	}

	return false
}

func IsMultiLevelSystemCommand(command string) bool {

	return "configure" == command
}

func IsSystemCommand(command string) bool {
	return IsSingleSystemCommand(command) || IsMultiLevelSystemCommand(command)
}

func PreCheckInput(input []string) bool {

	/* hcloud */
	if len(input) < 2 {
		return false
	}

	/* hcloud --help */
	if 2 == len(input) && "--help" == input[1] {
		return false
	}

	return true
}

func restInvokeApi(url string, method string, contentType string) (*http.Response, error) {
	request, err := http.NewRequest(strings.ToUpper(method), url, nil)
	if nil != err {
		return nil, err
	}

	request.URL.Scheme = "https"
	request.Header.Add("User-Agent", fmt.Sprintf("HCloud/%s ( %s, %s )", config.GetVersion(), runtime.GOOS, runtime.GOARCH))
	request.Header.Add("content-type", contentType)

	response, err := sendRequest(request)
	if nil != err {
		return nil, err
	}

	return response, err
}

func GetHistoryCommand(singleCmd []string) {
	operation := singleCmd[1]
	description := "Show previously executed commands and their results."
	if IsHelp(singleCmd) {
		config.SingleCmdHelpWithoutParam(operation, description)
		return
	}

	if 2 != len(singleCmd) {
		fmt.Println("input error")
		config.SingleCmdHelpWithoutParam(operation, description)
		return
	}
	historyCmdPath := util.GetLogPath() + util.HistoryLogFile
	historyCmdBytes, err := ioutil.ReadFile(historyCmdPath)
	if nil != err {
		return
	}

	var lines int
	indexes := make(map[int]int)
	for i, d := range historyCmdBytes {
		if '\n' == d {
			lines++
			indexes[lines] = i
		}
	}

	recordCount := 50
	if lines > recordCount {
		begin := indexes[lines-recordCount]
		fmt.Println(string(historyCmdBytes[begin+1:]))
	} else {
		/*文件不存在，认为是没有记录*/
		fmt.Print(string(historyCmdBytes[:]))
	}
}
