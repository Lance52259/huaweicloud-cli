package cli

import (
	"fmt"
	"hwcloudcli/util"
	"io/ioutil"
	"log"
	"net/http"
	"runtime"
	"strings"
)

func SetCliLogFormat() {
	log.SetFlags(log.LstdFlags | log.Lshortfile)
}

func IsSingleSystemCommand(command string) bool {

	if "version" == command || "update" == command || "history" == command || "login" == command {
		return true
	}

	return false
}

func  IsMultiLevelSystemCommand(command string) bool {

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
		util.LogError(err.Error())
		return nil, err
	}

	request.URL.Scheme = "https"
	request.Header.Add("User-Agent", fmt.Sprintf("HCloud/1.0 ( %s, %s )", runtime.GOOS, runtime.GOARCH))
	request.Header.Add("content-type", contentType)

	response, err := sendRequest(url, request)
	if nil != err {
		util.LogError(err.Error())
		return nil, err
	}

	return response, err
}


func GetHistoryCommand(singleCmd []string) {
	operation := singleCmd[1]
	description := "Show previously executed commands and their results."
	if IsHelp(singleCmd) {
		SingleCmdHelpWithoutParam(operation, description)
		return
	}

	if 2 != len(singleCmd) {
		fmt.Println("input error")
		SingleCmdHelpWithoutParam(operation, description)
		return
	}
	historyCmdPath := util.GetLogPath() + util.HistroyLogFile
	historyCmdBytes, err := ioutil.ReadFile(historyCmdPath)
	if nil != err {
		return
	}
	/*文件不存在，认为是没有记录*/
	fmt.Print(string(historyCmdBytes[:]))
}