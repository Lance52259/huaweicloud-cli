// Copyright (c) Huawei Technologies Co., Ltd. 2020-2021. All rights reserved.
package util

import (
	"fmt"
	"github.com/gookit/color"
	"io"
	"strings"
)

var (
	// Error color style
	Error = &color.Theme{Name: "error", Style: color.Style{color.OpBold, color.FgRed}}
	// Info color style
	Info = &color.Theme{Name: "info", Style: color.Style{color.OpBold, color.FgGreen}}
	// Warn color style
	Warn = &color.Theme{Name: "warning", Style: color.Style{color.OpBold, color.FgYellow}}
	// Note color style
	Note = &color.Theme{Name: "note", Style: color.Style{color.OpBold, color.FgLightCyan}}
	// 是否打印warning信息
	WarnMode = true
)

func init() {
	paramDictCN()
	paramDictEN()
	outPutParamDictCN()
	outPutParamDictEN()
	autoCompleteDictCN()
	autoCompleteDictEN()
	updateDictCN()
	updateDictEN()
	configDictCN()
	configDictEN()
	metaDictCN()
	metaDictEN()
	fileReadAndWriteDictCN()
	fileReadAndWriteDictEN()
	usageDictCN()
	usageDictEN()
	logDictCN()
	logDictEN()
	apiExplorerDictCN()
	apiExplorerDictEN()
	openApiDictCN()
	openApiDictEN()
	otherDictCN()
	otherDictEN()
	templateDictCN()
	templateDictEN()
	customDictCN()
	customDictEN()
	agDictCN()
	agDictEN()
	ecloudDictCN()
	ecloudDictEN()
}

var dict = make(map[string]string)

func SetMessageDict(lang string) {
	if strings.EqualFold(lang, LangCn) {
		dict = dictCN
	} else if strings.EqualFold(lang, LangEn) {
		dict = dictEN
	}
}

func GetMessage(msgCode string) (message string) {
	if len(dict) == 0 {
		SetMessageDict(LangCn)
	}
	return dict[msgCode]
}

func GetMessageWithOneParam(msgCode string, str string) string {
	return fmt.Sprintf(GetMessage(msgCode), str)
}

func GetMessageWithTwoParam(msgCode string, str1, str2 string) string {
	return fmt.Sprintf(GetMessage(msgCode), str1, str2)
}

func GetMessageWithThreeParam(msgCode string, str1, str2, str3 string) string {
	return fmt.Sprintf(GetMessage(msgCode), str1, str2, str3)
}

func GetMessageWithFourParam(msgCode string, str1, str2, str3, str4 string) string {
	return fmt.Sprintf(GetMessage(msgCode), str1, str2, str3, str4)
}

// Errorln 以 Error style 打印信息并记录非USER_ERROR类型错误到日志文件中
func Errorln(a interface{}) {
	// 打印前记录日志
	CliLogError(a)
	if cliError, ok := a.(CliErrorType); ok {
		Error.Println(fmt.Sprint(cliError.errTag, cliError.errMessage))
	} else {
		Error.Println(a)
	}
}

// Infoln 以 Info style 打印信息
func Infoln(a ...interface{}) {
	Info.Println(a...)
}

// Warnln 以 Warn style 打印信息
func Warnln(a ...interface{}) {
	if !IsWarn() {
		return
	}
	Warn.Println(a...)
}

// 以Warn style打印信息,不受WarnMode影响
func AlwaysWarnWithOutLineWrap(a ...interface{}) {
	Warn.Print(a...)
}

// Warn 以 Warn style 打印信息,不换行
func WarnWithOutLineWrap(a ...interface{}) {
	if !IsWarn() {
		return
	}
	Warn.Print(a...)
}

// Warn 以特定格式输出
func WarnPrintf(format string, a ...interface{}) {
	if !IsWarn() {
		return
	}
	Warn.Printf(format, a...)
}

// 以特定格式输出,不受WarnMode影响
func AlwaysWarnPrintf(format string, a ...interface{}) {
	Warn.Printf(format, a...)
}

// Noteln 以 Note style 打印信息
func Noteln(a ...interface{}) {
	Note.Println(a...)
}

// Noteln 以 Note style 打印信息
func NoteWithOutLineWrap(write io.Writer, a ...interface{}) {
	if IsWindows() {
		Note.Print(a...)
	} else {
		WritePrint(write, "%s", color.New(color.OpBold, color.FgLightCyan).Sprint(a...))
	}
}

// 以流的形式打印Warn信息
func WarnWrite(write io.Writer, a ...interface{}) {
	if IsWindows() {
		Warnln(a...)
	} else {
		WritePrint(write, "%s\n", color.New(color.OpBold, color.FgYellow).Sprint(a...))
	}
}

// 以流的形式打印Note信息
func NoteWrite(write io.Writer, a ...interface{}) {
	if IsWindows() {
		Noteln(a...)
	} else {
		WritePrint(write, "%s\n", color.New(color.OpBold, color.FgLightCyan).Sprint(a...))
	}
}

// 以流的形式打印Info信息
func InfoWrite(write io.Writer, a ...interface{}) {
	if IsWindows() {
		Infoln(a...)
	} else {
		WritePrint(write, "%s\n", color.New(color.OpBold, color.FgGreen).Sprint(a...))
	}
}

// 判断是否需要打印提示信息
func IsWarn() bool {
	return WarnMode
}
