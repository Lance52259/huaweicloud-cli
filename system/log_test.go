// Copyright (c) Huawei Technologies Co., Ltd. 2022-2023. All rights reserved.
package system

import (
	"bytes"
	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/assert"
	"hwcloudcli/config"
	"hwcloudcli/meta"
	"hwcloudcli/model"
	"hwcloudcli/util"
	"path/filepath"
	"testing"
)

func TestDoLogCmd(t *testing.T) {
	logConfigPath := filepath.Join(meta.RootPath, util.CliLogConfigName)
	util.RemovePath(logConfigPath)
	ctx := &model.Context{Write: write}
	ctx.Command = nil
	DoLogCmd(ctx)
	assert.Equal(t, util.NullString, ctx.Write.(*bytes.Buffer).String())

	ctx.Command = &model.Command{Operation: util.NullString}
	DoLogCmd(ctx)
	assert.Contains(t, ctx.Write.(*bytes.Buffer).String(), "Description:\n"+util.SpaceStr+util.GetMessage(util.MSG_LOG_HELP_TIPS))
	ctx.Write.(*bytes.Buffer).Reset()

	ctx.Command.IsHelp = true
	DoLogCmd(ctx)
	assert.Contains(t, ctx.Write.(*bytes.Buffer).String(), "Description:\n"+util.SpaceStr+util.GetMessage(util.MSG_LOG_HELP_TIPS))
	ctx.Write.(*bytes.Buffer).Reset()

	ctx.InputParams = meta.InputParams{"test": &meta.InputParam{Value: "test", HasParsed: true}}
	DoLogCmd(ctx)
	assert.Contains(t, ctx.Write.(*bytes.Buffer).String(), "Description:\n"+util.SpaceStr+util.GetMessage(util.MSG_LOG_HELP_TIPS))
	ctx.Write.(*bytes.Buffer).Reset()

	ctx.Command.Service = model.LogOperate
	ctx.Command.Operation = config.SetOperation
	ctx.Command.IsHelp = false
	ctx.InputParams = meta.InputParams{"level": &meta.InputParam{Value: "info", HasParsed: true},
		"max-file-size":    &meta.InputParam{Value: "5", HasParsed: true},
		"max-file-num":     &meta.InputParam{Value: "3", HasParsed: true},
		"retention-period": &meta.InputParam{Value: "30", HasParsed: true}}
	DoLogCmd(ctx)
	cliLogger, err := config.GetLogConfig()
	assert.Nil(t, err)
	assert.Equal(t, logrus.InfoLevel, cliLogger.LogLevel)
	assert.Equal(t, int64(5), cliLogger.MaxFileSize)
	assert.Equal(t, 3, cliLogger.MaxFileNum)
	assert.Equal(t, 30, cliLogger.LogRetentionPeriod)
	ctx.Write.(*bytes.Buffer).Reset()

	ctx.InputParams = meta.InputParams{"test": &meta.InputParam{Value: "info", HasParsed: true}}
	DoLogCmd(ctx)
	assert.Equal(t, util.NullString, ctx.Write.(*bytes.Buffer).String())

	ctx.InputParams = meta.InputParams{}
	ctx.Command.Operation = config.ShowOperation
	DoLogCmd(ctx)
	expect := "{\n  \"maxFileSize\": 5,\n  \"maxFileNum\": 3,\n  \"logLevel\": \"info\",\n  \"logRetentionPeriod\": 30\n}\n"
	assert.Equal(t, expect, ctx.Write.(*bytes.Buffer).String())
	util.RemovePath(logConfigPath)
	ctx.Write.(*bytes.Buffer).Reset()
}
