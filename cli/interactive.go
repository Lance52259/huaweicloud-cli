// Copyright (c) Huawei Technologies Co., Ltd. 2021-2021. All rights reserved.
package cli

import (
    "fmt"
    "github.com/c-bata/go-prompt"
    "hwcloudcli/util"
    "strconv"
    "strings"
)

// 进入交互式模式
func execPrompt() {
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

func Executor(s string) {
    cmdStr := util.HCloud
    if s != util.NullString {
        cmdStr = util.HCloud + util.OneSpaceStr + strings.Trim(s, util.OneSpaceStr)
    }

    args := parseLineForAutoCompletion(cmdStr, len(cmdStr))
    ProcessCommand(args)
}

func PromptComplete(d prompt.Document) []prompt.Suggest {
    var result []prompt.Suggest
    text := util.HCloud + util.OneSpaceStr + d.Text
    complete := ParseCompletion(text, strconv.Itoa(len(text)))
    if complete != nil {
        completionList := complete.AutoCompletion()
        result = prompt.FilterHasPrefix(completionList, d.GetWordBeforeCursor(), true)
    }
    return result
}
