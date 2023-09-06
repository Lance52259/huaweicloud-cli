// Copyright (c) Huawei Technologies Co., Ltd. 2020-2023. All rights reserved.
package util

import (
	"fmt"
	"github.com/fatih/color"
	"io"
	"strings"
)

var (
	// Error color style
	Error = color.New(color.Bold, color.FgHiRed)
	// Info color style
	Info = color.New(color.Bold, color.FgHiGreen)
	// Warn color style
	Warn = color.New(color.Bold, color.FgHiYellow)
	// Confirmation color style
	Confirmation = color.New(color.Bold, color.FgHiYellow)
	// Note color style
	Note = color.New(color.Bold, color.FgHiCyan)
	// Question color style
	Question = color.New(color.Bold, color.BgBlack)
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
	envDictCN()
	envDictEN()
	ssoDictCN()
	ssoDictEN()
}

func GetMessage(msgCode string) string {
	if strings.EqualFold(MsgLang, LangCn) {
		return dictCN[msgCode]
	}
	return dictEN[msgCode]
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

// 以 Confirmation style 打印信息,不换行
func ConfirmationWithOutLineWrap(a ...interface{}) {
	Confirmation.Print(a...)
}

// 以 Warn style 打印信息,不换行
func WarnWithOutLineWrap(a ...interface{}) {
	if !IsWarn() {
		return
	}
	Warn.Print(a...)
}

// 以 Question style 打印信息
func QuestionWithOutLineWrap(a ...interface{}) {
	Question.Print(a...)
}

// 以 Info style 打印信息,不换行
func InfoWithOutLineWrap(a ...interface{}) {
	Info.Print(a...)
}

// 以特定格式输出Warn信息
func WarnPrintf(format string, a ...interface{}) {
	if !IsWarn() {
		return
	}
	Warn.Printf(format, a...)
}

// Noteln 以 Note style 打印信息并换行
func Noteln(a ...interface{}) {
	Note.Println(a...)
}

// Noteln 以 Note style 打印信息
func NoteWithOutLineWrap(write io.Writer, a ...interface{}) {
	if IsWindows() {
		Note.Print(a...)
	} else {
		WritePrint(write, "%s", color.New(color.Bold, color.FgHiCyan).Sprint(a...))
	}
}

// 根据write对象是否为空，输出参数内容
func WritePrint(write io.Writer, format string, outputStr ...interface{}) {
	if write == nil {
		fmt.Println(outputStr...)
	} else {
		fmt.Fprintf(write, format, outputStr...)
	}
}

// 以流的形式打印Note信息
func NoteWrite(write io.Writer, a ...interface{}) {
	if IsWindows() {
		Noteln(a...)
	} else {
		WritePrint(write, "%s\n", color.New(color.Bold, color.FgHiCyan).Sprint(a...))
	}
}

// 以流的形式打印Info信息
func InfoWrite(write io.Writer, a ...interface{}) {
	if IsWindows() {
		Infoln(a...)
	} else {
		WritePrint(write, "%s\n", color.New(color.Bold, color.FgHiGreen).Sprint(a...))
	}
}

// 判断是否需要打印提示信息
func IsWarn() bool {
	return WarnMode
}
