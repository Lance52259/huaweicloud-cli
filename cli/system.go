package cli

import (
	"../config"
	"../util"
	"fmt"
	"io/ioutil"
	"log"
	"net/http"
	"runtime"
	"strings"
)

type CmdType string

const (
	SYSTEM CmdType = "SYSTEM"
	SERVICE CmdType = "SERVICE"
)


type ParamPosition string

const (
	PATH      ParamPosition = "path"
	QUERY     ParamPosition = "query"
	BODY      ParamPosition = "body"
	HEADER    ParamPosition = "header"
	OPTION    ParamPosition = "option"
	FORM_DATA ParamPosition = "formData"
	OTHER     ParamPosition = "OTHER"
)

type ParamType string

const (
	STRING  ParamType  = "string"
	INTEGER ParamType  = "integer"
	BOOLEAN ParamType  = "boolean"
	ARRAY   ParamType  = "array"
	OBJECT  ParamType  = "object"
	FILE    ParamType  = "file"
)

const (

	UseLocalMeta = false /* 是否使用本地元数据，默认使用本地元数据用作调试用，版本发布将元数据打包到exe中，需要将值置为 false */
)

var OptionsLib = []string{
	"region",
	"project",
	"user",
	"debug",
	"output",
	"profile",
	"help",
	"mode",
	"jsonInput",
}

var ParamsLib = make([]config.InnerParam, 100)

func version() bool {
	fmt.Println(config.GetVersion())
	return true
}

func SetCliLogFormat() {
	log.SetFlags(log.LstdFlags | log.Lshortfile)
}

func IsSingleSystemCommand(command string) bool {

	if "version" == command || "update" == command  || "__generate__" == command || "history" == command || "login" == command {
		return true
	}

	return false
}

func  IsMultiLevelSystemCommand(command string) bool {

	if "configure" == command {
		return true
	}

	return false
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
	historyCmdPath := util.GetLogPath() + "history.log"
	historyCmdBytes, _ := ioutil.ReadFile(historyCmdPath)
	/*文件不存在，认为是没有记录*/
	fmt.Print(string(historyCmdBytes[:]))
}