// Copyright (c) Huawei Technologies Co., Ltd. 2022-2022. All rights reserved.
package system

import (
	"bytes"
	"github.com/stretchr/testify/assert"
	"hwcloudcli/meta"
	"hwcloudcli/model"
	"hwcloudcli/util"
	"testing"
)

func TestShowVersion(t *testing.T) {
	expect := "\nKooCLI(Koo Command Line Interface) Version " + util.CliVersion + util.OneSpaceStr + util.KooCLICopyright + "\n\nDescription:\n  打印当前版本号\n\nUsage:\n  " + util.CliShortName + " version\n"
	params := []meta.InputParams{{model.ParamHelp: &meta.InputParamValue{Value: util.NullString, HasParsed: true}},
		{"XXX": &meta.InputParamValue{Value: util.NullString, HasParsed: true}}}
	write.Reset()
	context := model.InitializeNewCLIContext()
	context.Command = &model.Command{Service: model.VersionOperate, Operation: "XXX"}
	context.Write = write
	ShowVersion(context)
	assert.Equal(t, expect, context.Write.(*bytes.Buffer).String())
	context.Command.Operation = util.NullString
	for _, param := range params {
		context.Write.(*bytes.Buffer).Reset()
		context.InputParams = param
		ShowVersion(context)
		assert.Equal(t, expect, context.Write.(*bytes.Buffer).String())
	}
	context.Write.(*bytes.Buffer).Reset()
	context.InputParams = meta.InputParams{}
	ShowVersion(context)
	if !util.IsWindows() {
		assert.Equal(t, util.GetMessageWithTwoParam(util.MSG_THE_CURRENT_VERSION_TIP, util.CliName, util.CliVersion)+"\n", context.Write.(*bytes.Buffer).String())
	}

	context.Write.(*bytes.Buffer).Reset()
	context.Command = nil
	ShowVersion(context)
	assert.Empty(t, context.Write.(*bytes.Buffer).String())
}

func TestVersionCmdParamValid(t *testing.T) {
	write.Reset()
	context := model.InitializeNewCLIContext()
	context.Command = &model.Command{Service: "version", Operation: "test"}
	context.Write = write
	context.InputParams = meta.InputParams{}
	isRight := versionCmdParamValid(context)
	assert.False(t, isRight)

	context.Command.Operation = util.NullString
	isRight = versionCmdParamValid(context)
	assert.True(t, isRight)

	context.InputParams = meta.InputParams{"a": &meta.InputParamValue{Value: "test", HasParsed: true}}
	isRight = versionCmdParamValid(context)
	assert.False(t, isRight)
}

func TestVersionOperationHelp(t *testing.T) {
	write.Reset()
	context := model.InitializeNewCLIContext()
	context.Command.Service = model.VersionOperate
	context.Write = write
	versionOperationHelp(context)
	expect := "\nKooCLI(Koo Command Line Interface) Version " + util.CliVersion + util.OneSpaceStr + util.KooCLICopyright + "\n\nDescription:\n  打印当前版本号\n\nUsage:\n  " + util.CliShortName + " version\n"
	assert.Equal(t, expect, context.Write.(*bytes.Buffer).String())
}
