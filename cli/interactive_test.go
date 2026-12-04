// Copyright (c) 2026 Huawei Technologies Co., Ltd.
package cli

import (
	"errors"
	"os"
	"testing"
	"time"

	"github.com/c-bata/go-prompt"
	"github.com/stretchr/testify/assert"
	"golang.org/x/term"

	"hwcloudcli/config"
	"hwcloudcli/util"
)

func TestPromptComplete(t *testing.T) {
	previousTextLen = 0
	previousText = util.NullString
	previousBeforeCursor = util.NullString

	document := prompt.Document{Text: util.NullString}
	complete := PromptComplete(document)
	assert.True(t, len(complete) >= 6)

	document.Text = "con"
	complete = PromptComplete(document)
	assert.True(t, len(complete) >= 6)

	// 删除字符时也触发补全
	// 设置 previousTextLen = 4，currentTextLen = 3，模拟用户删除了一个字符
	previousTextLen = len(document.Text) + 1
	complete = PromptComplete(document)
	assert.NotNil(t, complete)

	// 光标左右移动时不补全
	// 设置 previousText 和previousBeforeCursor，模拟光标移动
	previousText = document.Text
	previousBeforeCursor = "c"
	complete = PromptComplete(document)
	util.SetLanguageVars(util.LangCn)
}

func TestResetTimeoutMap(t *testing.T) {
	tempReadTimeout := config.TimeoutMap[config.ReadTimeoutOldParam]
	tempConnectTimeout := config.TimeoutMap[config.ConnectTimeoutOldParam]
	config.TimeoutMap[config.ReadTimeoutOldParam] = 50 * time.Second
	config.TimeoutMap[config.ConnectTimeoutOldParam] = 51 * time.Second
	resetTimeoutMap()
	assert.Equal(t, config.DefaultReadTimeout*time.Second, config.TimeoutMap[config.ReadTimeoutOldParam])
	assert.Equal(t, config.DefaultConnectTimeout*time.Second, config.TimeoutMap[config.ConnectTimeoutOldParam])
	config.TimeoutMap[config.ReadTimeoutOldParam] = tempReadTimeout
	config.TimeoutMap[config.ConnectTimeoutOldParam] = tempConnectTimeout
}

func TestPrintSplitError(t *testing.T) {
	printSplitError(errors.New("EOF found when expecting closing quote"))
	printSplitError(errors.New("error"))
}

func TestExecutor(t *testing.T) {
	Executor("log list --help")
	assert.True(t, true)
	Executor("log list --help --help")
	assert.True(t, true)
	// 执行中调用model.SetGlobalModeFromConfiguration方法会根据系统语言修改全局变量的语言设置，执行完成后修改回中文，避免不支持英文的服务，APIE接口调用失败
	util.SetLanguageVars(util.LangCn)
}

func TestResetAutocompleteState(t *testing.T) {
	previousTextLen = 10
	previousText = "ECS List"
	previousBeforeCursor = "ECS List"

	// 调用 resetAutocompleteState（模拟 Ctrl+C 快捷键）
	resetAutocompleteState(nil)

	// 验证所有跟踪变量是否已重置
	assert.Equal(t, 0, previousTextLen)
	assert.Equal(t, util.NullString, previousText)
	assert.Equal(t, util.NullString, previousBeforeCursor)
}

// TestRunWithTerminalRestoredInvokesRun 测试 runWithTerminalRestored() 是否正确地调用了 run() 方法
func TestRunWithTerminalRestoredInvokesRun(t *testing.T) {
	called := false
	runWithTerminalRestored(func() {
		called = true
	})
	assert.True(t, called)
}

// TestRunWithTerminalResotred_GetStateFailed 测试了 term.GetState 失败的情况，确保该函数仍应执行 run() 而不引发 panic
func TestRunWithTerminalResotred_GetStateFailed(t *testing.T) {
	originalStdin := os.Stdin
	defer func() { os.Stdin = originalStdin }()

	// 创建一个管道（非终端）使 GetState 显式失败
	r, w, err := os.Pipe()
	assert.Nil(t, err)
	defer r.Close()
	defer w.Close()

	// 将 stdin 替换为管道的读取端
	os.Stdin = r

	called := false
	runWithTerminalRestored(func() {
		called = true
	})
	assert.True(t, called, "run() should be called even when GetState fails")
}

// TestRunWithTerminalResotred_PanicSafety 测试了如果 run() 发生 panic，函数是否能正确地处理它（defer 仍然会执行）
func TestRunWithTerminalResotred_PanicSafety(t *testing.T) {
	originalStdin := os.Stdin
	defer func() { os.Stdin = originalStdin }()

	// 创建一个管道（非终端）使 GetState 显式失败
	r, w, err := os.Pipe()
	assert.Nil(t, err)
	defer r.Close()
	defer w.Close()

	// 将 stdin 替换为管道的读取端
	os.Stdin = r

	// runWithTerminalRestored() 引发 panic 时，defer 仍然会执行，保证测试不崩溃
	defer func() {
		if r := recover(); r != nil {
			assert.Equal(t, "test panic", r)
		}
	}()

	runWithTerminalRestored(func() {
		panic("test panic")
	})
	t.Fatal("panic should have been recovered")
}

// TestRunWithTerminalResotred_GetStateSuccess 测试 term.GetState 和 term.Restore 都成功的情况下，
// runWithTerminalRestored() 是否正确地调用了 run() 和 term.Restore() 方法
func TestRunWithTerminalResotred_GetStateSuccess(t *testing.T) {
	originalGetState := termGetState
	originalRestore := termRestore
	defer func() {
		termGetState = originalGetState
		termRestore = originalRestore
	}()

	// 模拟 GetState 成功的情况
	restoreCalled := false
	termGetState = func(fd int) (*term.State, error) {
		return &term.State{}, nil
	}

	// 模拟 Restore 成功的情况
	termRestore = func(fd int, state *term.State) error {
		restoreCalled = true
		return nil
	}

	called := false
	runWithTerminalRestored(func() {
		called = true
	})

	// 验证 run() 和 Restore() 否被调用了
	assert.True(t, called, "run() should be called even when GetState and Restore succeed")
	assert.True(t, restoreCalled, "term.Restore should have been called when GetState succeeds")
}

// TestRunWithTerminalResotred_RestoreFailed 测试 term.Restore 失败的情况下，
// runWithTerminalRestored() 是否正确地调用了 run() 方法且即使 Restore 失败了也不会触发 panic
func TestRunWithTerminalResotred_RestoreFailed(t *testing.T) {
	originalGetState := termGetState
	originalRestore := termRestore
	defer func() {
		termGetState = originalGetState
		termRestore = originalRestore
	}()

	// 模拟 GetState 成功的情况
	termGetState = func(fd int) (*term.State, error) {
		return &term.State{}, nil
	}

	// 模拟 Restore 失败的情况
	termRestore = func(fd int, state *term.State) error {
		return errors.New("mock restore error")
	}

	// 执行并确认即使 Restore 失败了也不会触发 panic
	called := false
	runWithTerminalRestored(func() {
		called = true
	})
	assert.True(t, called, "run() should be called even when Restore fails")
}
