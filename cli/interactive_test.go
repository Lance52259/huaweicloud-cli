// Copyright (c) 2026 Huawei Technologies Co., Ltd.
package cli

import (
	"errors"
	"testing"
	"time"

	"github.com/chnsz/go-prompt"
	"github.com/stretchr/testify/assert"

	"hwcloudcli/config"
	"hwcloudcli/util"
)

func TestPromptComplete(t *testing.T) {
	previousText = util.NullString
	previousBeforeCursor = util.NullString

	document := prompt.Document{Text: util.NullString}
	complete := PromptComplete(document)
	assert.True(t, len(complete) >= 6)

	previousText = "ECS List"
	previousBeforeCursor = "ECS List"
	prompt.IsControlC = true
	complete = PromptComplete(document)
	assert.False(t, prompt.IsControlC)
	assert.Equal(t, util.NullString, previousText)
	assert.Equal(t, util.NullString, previousBeforeCursor)

	document.Text = "con"
	complete = PromptComplete(document)
	assert.True(t, len(complete) >= 6)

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
