// Copyright (c) Huawei Technologies Co., Ltd. 2021-2021. All rights reserved.
package cli

import (
    "fmt"
    "github.com/c-bata/go-prompt"
    "github.com/google/shlex"
    "hwcloudcli/util"
    "io"
    "strconv"
    "strings"
)

// 进入交互式模式
func execPrompt(write io.Writer) {
    printExitPromptMessage(write)
    p := prompt.New(
        Executor,
        PromptComplete,
        prompt.OptionPrefix("> hcloud "),
        prompt.OptionShowCompletionAtStart(),
        prompt.OptionTitle(util.HCloud),
        prompt.OptionCompletionOnDown(),
    )
    defer func() {
        if r := recover(); r != nil {
            fmt.Println()
            util.CliError.Errorln(util.GetMessage(util.MSG_INTERACTIVE_UNKNOWN_ERROR))
        }
    }()
    p.Run()
}

// 打印退出交互模式的方法
func printExitPromptMessage(write io.Writer) {
    if util.IsWindows() {
        fmt.Fprintf(write, "%s\n", util.GetMessage(util.MSG_INTERACTIVE_WINDOWS_QUIT_TIPS))
    } else if !util.IsMacOS() {
        fmt.Fprintf(write, "%s\n", util.GetMessage(util.MSG_INTERACTIVE_LINUX_QUIT_TIPS))
    }
}

func Executor(s string) {
    cmdStr := util.HCloud
    if s != util.NullString {
        cmdStr = util.HCloud + util.OneSpaceStr + strings.Trim(s, util.OneSpaceStr)
    }
    args, err := shlex.Split(cmdStr)
    if err != nil {
        util.UseError.Errorln(util.GetMessageWithOneParam(util.MSG_INTERACTIVE_UNKNOWN_COMMAND_ERROR, err.Error()))
        return
    }
    util.SetCLIWorkMode(args)
    SetCliIsMutual(args)
    ProcessCommand(args)
}

func PromptComplete(d prompt.Document) []prompt.Suggest {
    var result []prompt.Suggest
    text := util.HCloud + util.OneSpaceStr + d.Text
    complete := ParseCompletion(text, strconv.Itoa(promptDefaultInitLen+d.DisplayCursorPosition()))
    if complete != nil {
        completionList := complete.AutoCompletion()
        result = prompt.FilterHasPrefix(completionList, complete.CurrentArgs, true)
    }
    return result
}
