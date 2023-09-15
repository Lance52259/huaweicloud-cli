// Copyright (c) Huawei Technologies Co., Ltd. 2022-2023. All rights reserved.
package system

import (
	"bytes"
	"github.com/stretchr/testify/assert"
	"hwcloudcli/meta"
	"hwcloudcli/model"
	"hwcloudcli/util"
	"strconv"
	"testing"
	"time"
)

func TestShowVersion(t *testing.T) {
	expect := "\nKooCLI Version 0.1 Copyright(C) 2020-" + strconv.Itoa(time.Now().Year()) + " www.huaweicloud.com" +
		"\n\nDescription:\n  " + util.GetMessage(util.MSG_VERSION_USAGE_TIPS) + "\n\nUsage:\n  " + util.CliShortName + " version\n"
	params := []meta.InputParams{{util.ParamPrefix + util.Help: &meta.InputParam{Value: util.NullString, HasParsed: true}},
		{"XXX": &meta.InputParam{Value: util.NullString, HasParsed: true}}}
	ctx := model.InitializeNewCLIContext()
	ctx.Command = &model.Command{Service: model.VersionOperate, Operation: "XXX"}
	ctx.Write = write
	ShowVersion(ctx)
	assert.Equal(t, expect, ctx.Write.(*bytes.Buffer).String())
	ctx.Write.(*bytes.Buffer).Reset()

	ctx.Command.Operation = util.NullString
	for _, param := range params {
		ctx.InputParams = param
		ShowVersion(ctx)
		assert.Equal(t, expect, ctx.Write.(*bytes.Buffer).String())
		ctx.Write.(*bytes.Buffer).Reset()
	}

	ctx.InputParams = meta.InputParams{}
	ShowVersion(ctx)
	if !util.IsWindows() {
		assert.Equal(t, util.GetMessageWithTwoParam(util.MSG_THE_CURRENT_VERSION_TIPS, util.CliName,
			"0.1\n"), ctx.Write.(*bytes.Buffer).String())
	}
	ctx.Write.(*bytes.Buffer).Reset()

	ctx.Command = nil
	ShowVersion(ctx)
	assert.Equal(t, util.NullString, ctx.Write.(*bytes.Buffer).String())
}

func TestVersionCmdParamValid(t *testing.T) {
	ctx := model.InitializeNewCLIContext()
	ctx.Command = &model.Command{Service: "version", Operation: "test"}
	ctx.Write = write
	ctx.InputParams = meta.InputParams{}
	isRight := versionCmdParamValid(ctx)
	assert.False(t, isRight)

	ctx.Command.Operation = util.NullString
	isRight = versionCmdParamValid(ctx)
	assert.True(t, isRight)

	ctx.InputParams = meta.InputParams{"a": &meta.InputParam{Value: "test", HasParsed: true}}
	isRight = versionCmdParamValid(ctx)
	assert.False(t, isRight)
	ctx.Write.(*bytes.Buffer).Reset()
}

func TestVersionOperationHelp(t *testing.T) {
	ctx := model.InitializeNewCLIContext()
	ctx.Command.Service = model.VersionOperate
	ctx.Write = write
	versionOperationHelp(ctx)
	expect := "\nKooCLI Version 0.1 Copyright(C) 2020-" + strconv.Itoa(time.Now().Year()) + " www.huaweicloud.com\n\nDescription:\n  " + util.GetMessage(util.MSG_VERSION_USAGE_TIPS) + "\n\nUsage:\n  " +
		util.CliShortName + " version\n"
	assert.Equal(t, expect, ctx.Write.(*bytes.Buffer).String())
	ctx.Write.(*bytes.Buffer).Reset()
}
