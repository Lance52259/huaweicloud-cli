// Package util
// Copyright (c) Huawei Technologies Co., Ltd. 2020-2024. All rights reserved.
package util

import (
	"fmt"
	"github.com/fatih/color"
	"io"
	"strings"
)

var (
	/*
		添加一种新的字体输出色彩的步骤：
		1. 定义对应的Attribute
		2.1. 在util_unix.go中定义对应的Style变量
		2.2. 在util_windows.go中定义对应的windows系统相应色彩的常量,并在initWinColorsMap方法中添加其对应关系(否则该色彩字体无法正常输出)
		3. 定义该色彩的输出方法,并在util_unix.go和util_windows.go定义此方法引用的实际输出方法
	*/
	errorAttribute        = []color.Attribute{color.Bold, color.FgHiRed}    // Error color style
	infoAttribute         = []color.Attribute{color.Bold, color.FgHiGreen}  // Info color style
	warnAttribute         = []color.Attribute{color.Bold, color.FgHiYellow} // Warn color style
	confirmationAttribute = []color.Attribute{color.Bold, color.FgHiYellow} // Confirmation color style
	noteAttribute         = []color.Attribute{color.Bold, color.FgHiCyan}   // Note color style
	questionAttribute     = []color.Attribute{color.Bold, color.FgHiWhite}  // Question color style
	// WarnMode 是否打印warning信息
	WarnMode = true
)

func initMsg() {
	paramDictCN()
	paramDictEN()
	waiterDictCN()
	waiterDictEN()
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
	secureDictCN()
	secureDictEN()
	skeletonDictCN()
	skeletonDictEN()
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
		a = fmt.Sprint(cliError.errTag, cliError.errMessage)
	}
	errorln(a)
}

// Infoln 以 Info style 打印信息
func Infoln(a ...interface{}) {
	infoln(a...)
}

// Warnln 以 Warn style 打印信息
func Warnln(a ...interface{}) {
	if !IsWarn() {
		return
	}
	warnln(a...)
}

// ConfirmationWithOutLineWrap 以 Confirmation style 打印信息,不换行
func ConfirmationWithOutLineWrap(a ...interface{}) {
	confirmationWithOutLineWrap(a...)
}

// WarnWithOutLineWrap 以 Warn style 打印信息,不换行
func WarnWithOutLineWrap(a ...interface{}) {
	if !IsWarn() {
		return
	}
	warnWithOutLineWrap(a...)
}

// QuestionWithOutLineWrap 以 Question style 打印信息
func QuestionWithOutLineWrap(a ...interface{}) {
	questionWithOutLineWrap(a...)
}

// InfoWithOutLineWrap 以 Info style 打印信息,不换行
func InfoWithOutLineWrap(a ...interface{}) {
	infoWithOutLineWrap(a...)
}

// WarnPrintf 以特定格式输出Warn信息
func WarnPrintf(format string, a ...interface{}) {
	if !IsWarn() {
		return
	}
	warnPrintf(format, a...)
}

// Noteln 以 Note style 打印信息
func Noteln(a ...interface{}) {
	noteln(a...)
}

// NoteWithOutLineWrap 以 Note style 打印信息,不换行
func NoteWithOutLineWrap(write io.Writer, a ...interface{}) {
	noteWithOutLineWrap(write, a...)
}

// WritePrint 根据write对象是否为空，输出参数内容
func WritePrint(write io.Writer, format string, outputStr ...interface{}) {
	if write == nil {
		fmt.Println(outputStr...)
	} else {
		fmt.Fprintf(write, format, outputStr...)
	}
}

// NoteWrite 以流的形式打印Note信息
func NoteWrite(write io.Writer, a ...interface{}) {
	noteWrite(write, a...)
}

// InfoWrite 以流的形式打印Info信息
func InfoWrite(write io.Writer, a ...interface{}) {
	infoWrite(write, a...)
}

// IsWarn 判断是否需要打印提示信息
func IsWarn() bool {
	return WarnMode
}
