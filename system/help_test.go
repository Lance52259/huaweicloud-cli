// Copyright (c) Huawei Technologies Co., Ltd. 2022-2023. All rights reserved.
package system

import (
	"bytes"
	"github.com/stretchr/testify/assert"
	"hwcloudcli/config"
	"hwcloudcli/model"
	"hwcloudcli/util"
	"strconv"
	"testing"
	"time"
)

func TestMetaCmdHelp(t *testing.T) {
	metaCmdHelp(write)
	expect := "Description:\n  " + util.GetMessage(util.MSG_META_USAGE_TIPS) + "\n\nUsage:\n  " + util.CliShortName + " meta <operation>\n\nAvailable Operations:\n"
	assert.Contains(t, write.String(), expect)
	if util.IsWindows() {
		assert.NotContains(t, write.String(), util.SpaceStr+config.DownloadOperation)
		assert.NotContains(t, write.String(), util.SpaceStr+config.ClearOperation)
	} else {
		assert.Contains(t, write.String(), util.SpaceStr+config.DownloadOperation)
		assert.Contains(t, write.String(), util.SpaceStr+config.ClearOperation)
	}
	write.Reset()
}

func TestMetaOperationHelp(t *testing.T) {
	metaOperationHelp(config.ClearOperation, write)
	expect := "Description:\n  " + util.GetMessage(util.MSG_META_CLEAR_USAGE_TIPS) + "\n\nUsage:\n  " + util.CliShortName + " meta clear\n"
	assert.Contains(t, write.String(), expect)
	write.Reset()

	metaOperationHelp(config.DownloadOperation, write)
	expect = "Description:\n  " + util.GetMessage(util.MSG_META_DOWNLOAD_USAGE_TIPS) + "\n\nUsage:\n  " + util.CliShortName + " meta download [--" +
		config.ProfileFieldWithCli + "=profileName --" + config.SkipSecureVerify + "=false]\n"
	assert.Contains(t, write.String(), expect)
	write.Reset()
}

func TestMetaClearHelp(t *testing.T) {
	metaClearHelp(write)
	expect := util.SpaceStr + util.GetMessage(util.MSG_META_CLEAR_USAGE_TIPS) + "\n\nUsage:\n  " + util.CliShortName + " meta clear\n"
	assert.Equal(t, expect, write.String())
	write.Reset()
}

func TestMetaDownloadHelp(t *testing.T) {
	metaDownloadHelp(write)
	expect := util.SpaceStr + util.GetMessage(util.MSG_META_DOWNLOAD_USAGE_TIPS) + "\n\nUsage:\n  " + util.CliShortName +
		" meta download [--" + config.ProfileFieldWithCli + "=profileName --" + config.SkipSecureVerify + "=false]\n\nParams:\n  --" +
		config.SkipSecureVerify + "\n    optional    bool      " +
		util.GetMessageWithOneParam(util.MSG_SKIP_SECURE_VERIFY_USAGE_TIPS, util.BracketJoined(config.BoolValueList)) + "\n  --" +
		config.ProfileFieldWithCli + "\n    optional    string    " + util.GetMessage(util.MSG_PROFILE_WITH_DEFAULT_USAGE_TIPS) +
		"\n  --cli-read-timeout\n    optional    int       " +
		util.GetMessageWithTwoParam(util.MSG_READ_TIMEOUT_USAGE_TIPS, strconv.Itoa(config.MinTimeout), strconv.Itoa(config.DefaultReadTimeout)) +
		"\n  --cli-connect-timeout\n    optional    int       " +
		util.GetMessageWithTwoParam(util.MSG_CONNECT_TIMEOUT_USAGE_TIPS, strconv.Itoa(config.MinTimeout), strconv.Itoa(config.DefaultConnectTimeout)) + util.NewlineSeparator
	assert.Contains(t, write.String(), expect)
	write.Reset()
}

func TestUpdateOperationHelp(t *testing.T) {
	ctx := model.InitializeNewCLIContext()
	ctx.Command.Service = model.VersionOperate
	ctx.Write = write
	updateOperationHelp(ctx)
	result := ctx.Write.(*bytes.Buffer).String()
	assert.Contains(t, result, "Copyright(C) 2020-"+strconv.Itoa(time.Now().Year()))
	assert.Contains(t, result, util.GetMessageWithOneParam(util.MSG_UPDATE_USAGE_TIPS, util.CliName))
	assert.Contains(t, result, util.CliShortName+" update [--"+config.ProfileFieldWithCli+"=profileName --"+config.SkipSecureVerify+"=false]")
	assert.Contains(t, result, util.ParamPrefix+config.SkipSecureVerify)
	assert.Contains(t, result, util.ParamPrefix+config.ProfileFieldWithCli)
	assert.Contains(t, result, util.ParamPrefix+config.ReadTimeoutWithCli)
	assert.Contains(t, result, util.ParamPrefix+config.ConnectTimeoutWithCli)
	ctx.Write.(*bytes.Buffer).Reset()
}

func TestTemplateHelp(t *testing.T) {
	templateHelp(write)
	assert.Contains(t, write.String(), util.GetMessage(util.MSG_TEMPLATE_HELP_TIPS))
	assert.Contains(t, write.String(), util.CliShortName+" template <operation> --param1=value1 ...")
	write.Reset()
}

func TestTemplateOperationHelp(t *testing.T) {
	templateOperationHelp("list", write)
	assert.Contains(t, write.String(), util.GetMessage(util.MSG_TEMPLATE_LIST_USAGE_TIPS))
	assert.Contains(t, write.String(), util.CliShortName+" template list [--cli-output=table --cli-query=templates]")
	write.Reset()

	templateOperationHelp("download", write)
	assert.Contains(t, write.String(), util.GetMessage(util.MSG_TEMPLATE_DOWNLOAD_USAGE_TIPS))
	assert.Contains(t, write.String(), util.CliShortName+" template download --template-id=templateId [--download-path=downloadPath]")
	assert.Contains(t, write.String(), "--template-id")
	assert.Contains(t, write.String(), "--download-path")
	write.Reset()
}
