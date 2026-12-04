// Package cli
// Copyright (c) 2026 Huawei Technologies Co., Ltd.
package cli

import (
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/c-bata/go-prompt"
	"golang.org/x/term"

	"hwcloudcli/config"
	"hwcloudcli/model"
	"hwcloudcli/util"
)

var (
	previousTextLen        = 0
	currentTextLen         = 0
	currentBeforeCursorLen = 0
	previousBeforeCursor   = util.NullString
	previousText           = util.NullString
	promptProjectIDs       map[string]string
)

var (
	termGetState = term.GetState
	termRestore  = term.Restore
)

// runWithTerminalRestored 在运行交互输入前后恢复终端的行规则
// go-prompt 的 SetRaw 会直接改写它保存的 Termios 指针，在进入交互模式前需要提取当前的终端状态以便后续退出模式后恢复初始的终端状态，避免因
// Termios 指针被改写导致 Ctrl+D 退出时 Restore 写回的仍是原始模式，终端不再回显
func runWithTerminalRestored(run func()) {
	fd := int(os.Stdin.Fd())
	state, err := termGetState(fd)

	if err == nil {
		defer func() {
			if restoreErr := termRestore(fd, state); restoreErr != nil {
				util.CLIDebug("failed to restore terminal state: " + restoreErr.Error())
			}
		}()
	}
	run()
}

// resetAutocompleteState 重置自动补全的跟踪状态
// Ctrl+C 会清空 go-prompt 的内部缓冲区，但不会重置 HWCloudCLI 侧的自动补全状态变量，
// 导致后续输入被误判为“删除”操作而不触发补全
func resetAutocompleteState(_ *prompt.Buffer) {
	previousTextLen = 0
	previousBeforeCursor = util.NullString
	previousText = util.NullString
}

// 进入交互式模式
func execPrompt(write io.Writer) {
	util.InfoWrite(write, util.GetMessage(util.MSG_INTERACTIVE_QUIT_TIPS))
	p := prompt.New(
		Executor,
		PromptComplete,
		prompt.OptionPrefix(fmt.Sprintf("> %s ", util.CliShortName)),
		prompt.OptionShowCompletionAtStart(),
		prompt.OptionTitle(util.CliShortName),
		prompt.OptionCompletionOnDown(),
		prompt.OptionMaxSuggestion(promptDefaultMaxNum),
		prompt.OptionAddKeyBind(prompt.KeyBind{
			Key: prompt.ControlC,
			Fn:  resetAutocompleteState,
		}),
	)
	defer func() {
		if err := recover(); err != nil {
			fmt.Println()
			util.Errorln(util.CliTagError(util.GetMessage(util.MSG_INTERACTIVE_UNKNOWN_ERROR)))
		}
	}()
	runWithTerminalRestored(p.Run)
}

func Executor(s string) {
	previousTextLen = 0
	previousBeforeCursor = util.NullString
	previousText = util.NullString
	cmdStr := util.CliShortName
	if s != util.NullString {
		cmdStr = util.CliShortName + util.OneSpaceStr + strings.Trim(s, util.OneSpaceStr)
	}
	args, err := splitInteractiveInput(cmdStr)
	if err != nil {
		printSplitError(err)
		return
	}
	ShuffleInputParams(args)
	util.SetCLIWorkMode(args)
	ctx := model.NewContext()
	if err = model.SetGlobalModeByConfiguration(ctx.Command, model.IsConfigureCommand(args)); err != nil {
		util.Errorln(err)
		return
	}
	if err = CheckDuplicateParam(args); err != nil {
		util.Errorln(err)
		return
	}
	iamApiHost = []string{}
	if err = SetCliLogger(); err != nil {
		util.Errorln(err)
		return
	}
	resetTimeoutMap()
	defer func() {
		if r := recover(); r != nil {
			util.Errorln(util.CliTagError(r))
		}
	}()
	// 首次联网前确认(用户执行configure命令时不确认)
	if !model.IsConfigureCommand(args) && !config.ConfirmAccessToNetwork(ctx.Command.Conf) {
		os.Exit(0)
	}
	ProcessCommand(ctx, args)
}

func printSplitError(err error) {
	if strings.Contains(err.Error(), "EOF found when expecting closing quote") {
		util.Errorln(util.UseTagError(util.GetMessage(util.MSG_SPEIC_QUOTE_ERROR)))
	}
	util.Errorln(util.UseTagError(util.GetMessageWithOneParam(util.MSG_INTERACTIVE_UNKNOWN_COMMAND_ERROR, err.Error())))
}

func resetTimeoutMap() {
	config.TimeoutMap[config.ReadTimeoutOldParam] = config.DefaultReadTimeout * time.Second
	config.TimeoutMap[config.ConnectTimeoutOldParam] = config.DefaultConnectTimeout * time.Second
}

func PromptComplete(d prompt.Document) []prompt.Suggest {
	var result []prompt.Suggest
	text := util.CliShortName + util.OneSpaceStr + d.Text
	currentTextLen = len(d.Text)
	currentBeforeCursorLen = len(d.TextBeforeCursor())

	// 光标左右移动时不补全（仅检测光标位置变化而文本不变的情况，其他文本改变的场景正常触发补全）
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

	if complete := ParseCompletion(text, strconv.Itoa(len(util.CliShortName)+currentBeforeCursorLen+1)); complete != nil {
		ctx := model.NewContext()
		if err := model.SetGlobalModeByConfiguration(ctx.Command, model.IsConfigureCommand(complete.Args)); err != nil {
			return result
		}
		// 自动补全时无法与用户交互，不判断是否同意隐私逻辑，所以不用给AgreePrivacy字段赋值
		if err := SetCliLogger(); err != nil {
			return result
		}
		completionList := complete.AutoCompletion(ctx)
		if len(completionList) > 0 {
			result = prompt.FilterHasPrefix(completionList, complete.CurrentArgs, true)
		}
	}
	return result
}
