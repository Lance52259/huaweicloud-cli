// Copyright (c) Huawei Technologies Co., Ltd. 2020-2021. All rights reserved.
package util

import (
    "errors"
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
    agencyDictCN()
    agencyDictEN()
}

func GetMessage(msgCode string) (message string) {
    if strings.EqualFold(Language, LangCn) {
        message = dictCN[msgCode]
    } else if strings.EqualFold(Language, LangEn) {
        message = dictEN[msgCode]
    }
    return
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

// Errorln 以 Error style 打印信息
func Errorln(a ...interface{}) {
    Error.Println(a...)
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

// Noteln 以 Note style 打印信息
func Noteln(a ...interface{}) {
    Note.Println(a...)
}

// 控制台日志打印标识
type ErrTag string

const (
    OpenApiError ErrTag = "[OPENAPI_ERROR]"
    CliError     ErrTag = "[CLI_ERROR]"
    UseError     ErrTag = "[USE_ERROR]"
)

// 错误日志分类打印
func (errTag ErrTag) Errorln(a interface{}) {
    defer func() {
        if r := recover(); r != nil {
            return
        }
    }()
    Error.Println(fmt.Sprint(errTag, a))
}

// 错误日志加标签分类
func (errTag ErrTag) FormatError(a interface{}) error {
    return errors.New(fmt.Sprint(errTag, a))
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
