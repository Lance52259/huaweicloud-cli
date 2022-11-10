// Copyright (c) Huawei Technologies Co., Ltd. 2022-2022. All rights reserved.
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
	context := &model.Context{Write: write}
	context.Command = nil
	DoLogCmd(context)
	assert.Empty(t, context.Write.(*bytes.Buffer).String())

	context.Command = &model.Command{Operation: util.NullString}
	DoLogCmd(context)
	assert.Contains(t, context.Write.(*bytes.Buffer).String(), "Description:\n  配置或查看日志相关参数")
	context.Write.(*bytes.Buffer).Reset()

	context.Command.IsHelp = true
	DoLogCmd(context)
	assert.Contains(t, context.Write.(*bytes.Buffer).String(), "Description:\n  配置或查看日志相关参数")
	context.Write.(*bytes.Buffer).Reset()

	context.InputParams = meta.InputParams{"test": &meta.InputParamValue{Value: "test", HasParsed: true}}
	DoLogCmd(context)
	assert.Contains(t, context.Write.(*bytes.Buffer).String(), "Description:\n  配置或查看日志相关参数")
	context.Write.(*bytes.Buffer).Reset()

	context.Command.Service = model.LogOperate
	context.Command.Operation = config.SetOperation
	context.Command.IsHelp = false
	context.InputParams = meta.InputParams{"level": &meta.InputParamValue{Value: "info", HasParsed: true},
		"max-file-size":    &meta.InputParamValue{Value: "5", HasParsed: true},
		"max-file-num":     &meta.InputParamValue{Value: "3", HasParsed: true},
		"retention-period": &meta.InputParamValue{Value: "30", HasParsed: true}}
	DoLogCmd(context)
	cliLogger, err := config.GetLogConfig()
	assert.Nil(t, err)
	assert.Equal(t, logrus.InfoLevel, cliLogger.LogLevel)
	assert.Equal(t, int64(5), cliLogger.MaxFileSize)
	assert.Equal(t, 3, cliLogger.MaxFileNum)
	assert.Equal(t, 30, cliLogger.LogRetentionPeriod)
	context.Write.(*bytes.Buffer).Reset()

	context.InputParams = meta.InputParams{}
	context.Command.Operation = config.ShowOperation
	DoLogCmd(context)
	expect := "{\n  \"maxFileSize\": 5,\n  \"maxFileNum\": 3,\n  \"logLevel\": \"info\",\n  \"logRetentionPeriod\": 30\n}\n"
	assert.Equal(t, expect, context.Write.(*bytes.Buffer).String())
	util.RemovePath(logConfigPath)
	context.Write.(*bytes.Buffer).Reset()
}
