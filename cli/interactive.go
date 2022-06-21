// Copyright (c) Huawei Technologies Co., Ltd. 2021-2022. All rights reserved.
package cli

import (
    "fmt"
    "github.com/c-bata/go-prompt"
    "github.com/google/shlex"
    "hwcloudcli/config"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "io"
    "strconv"
    "strings"
    "time"
)

var (
    previousTextLen        = 0
    currentTextLen         = 0
    currentBeforeCursorLen = 0
    previousBeforeCursor   = util.NullString
    previousText           = util.NullString
    promptProjectIDs       []string
)

// 进入交互式模式
func execPrompt(write io.Writer) {
    util.WarnWrite(write, util.GetMessage(util.MSG_INTERACTIVE_QUIT_TIPS))
    p := prompt.New(
        Executor,
        PromptComplete,
        prompt.OptionPrefix(fmt.Sprintf("> %s ", util.CliShortName)),
        prompt.OptionShowCompletionAtStart(),
        prompt.OptionTitle(util.CliShortName),
        prompt.OptionCompletionOnDown(),
        prompt.OptionMaxSuggestion(promptDefaultMaxNum),
    )
    defer func() {
        if err := recover(); err != nil {
            fmt.Println()
            util.Errorln(util.CliTagError(util.GetMessage(util.MSG_INTERACTIVE_UNKNOWN_ERROR)))
        }
    }()
    p.Run()
}

func Executor(s string) {
    previousTextLen = 0
    previousBeforeCursor = util.NullString
    previousText = util.NullString
    cmdStr := util.CliShortName
    if s != util.NullString {
        cmdStr = util.CliShortName + util.OneSpaceStr + strings.Trim(s, util.OneSpaceStr)
    }
    args, err := shlex.Split(cmdStr)
    if err != nil {
        printSplitError(err)
        return
    }
    util.SetCLIWorkMode(args)
    config.SetLanguageAndMetaMode()
    meta.SetMetadataPath()
    iamApiHost = util.NullString
    SetCliIsMutual(args)
    SetSupportAndPrivacyStatement()
    util.SetRequestHeaderLang()
    SetCliLogger()
    resetTimeoutMap()
    defer func() {
        if r := recover(); r != nil {
            util.Errorln(util.CliTagError(r))
        }
    }()
    ProcessCommand(args)
}

func printSplitError(err error) {
    if strings.Contains(err.Error(), "EOF found when expecting closing quote") {
        util.Errorln(util.UseTagError(util.GetMessage(util.MSG_SPEIC_QUOTE_ERROR)))
    }
    util.Errorln(util.UseTagError(util.GetMessageWithOneParam(util.MSG_INTERACTIVE_UNKNOWN_COMMAND_ERROR, err.Error())))
}

func resetTimeoutMap() {
    config.TimeoutMap[config.ReadTimeout] = config.DefaultReadTimeout * time.Second
    config.TimeoutMap[config.ConnectTimeout] = config.DefaultConnectTimeout * time.Second
}

func PromptComplete(d prompt.Document) []prompt.Suggest {
    if prompt.IsNeedPrint {
        util.Warnln(util.GetMessage(util.MSG_INTERACTIVE_QUIT_TIPS))
        prompt.IsNeedPrint = false
    }
    if prompt.IsControlC {
        prompt.IsControlC = false
        previousTextLen = 0
        previousBeforeCursor = util.NullString
        previousText = util.NullString
    }

    var result []prompt.Suggest
    text := util.CliShortName + util.OneSpaceStr + d.Text
    currentTextLen = len(d.Text)
    currentBeforeCursorLen = len(d.TextBeforeCursor())

    // 删除时不补全
    if currentTextLen < previousTextLen {
        if currentTextLen != 0 || (previousTextLen == 1 && currentTextLen == 0) {
            previousTextLen = currentTextLen
            previousText = d.Text
            previousBeforeCursor = d.TextBeforeCursor()
        }
        return result
    }
    // 光标左右移动时不补全
    if currentTextLen > 0 && previousText == d.Text && d.TextBeforeCursor() != previousBeforeCursor {
        if currentBeforeCursorLen > 0 || (len(previousBeforeCursor) == 1 && currentBeforeCursorLen == 0) {
            previousBeforeCursor = d.TextBeforeCursor()
        }
        return result
    }
    if currentTextLen > 0 {
        previousTextLen = currentTextLen
        previousText = d.Text
    }
    if currentBeforeCursorLen > 0 {
        previousBeforeCursor = d.TextBeforeCursor()
    }
    complete := ParseCompletion(text, strconv.Itoa(promptDefaultInitLen+currentBeforeCursorLen))
    if complete != nil {
        config.SetLanguageAndMetaMode()
        meta.SetMetadataPath()
        util.SetRequestHeaderLang()
        SetCliLogger()
        completionList := complete.AutoCompletion()
        if len(completionList) > 0 {
            result = prompt.FilterHasPrefix(completionList, complete.CurrentArgs, true)
        }
    }
    return result
}
