// Copyright (c) Huawei Technologies Co., Ltd. 2022-2022. All rights reserved.
package system

import (
	"bytes"
	"github.com/stretchr/testify/assert"
	"hwcloudcli/config"
	"hwcloudcli/model"
	"hwcloudcli/util"
	"testing"
)

func TestMetaCmdHelp(t *testing.T) {
	write.Reset()
	metaCmdHelp(write)
	expect := "Description:\n  缓存文件管理,下载、清除元数据缓存文件\n\nUsage:\n  " + util.CliShortName + " meta <operation>\n\nAvailable Operations:\n"
	assert.Contains(t, write.String(), expect)
	if util.IsWindows() {
		assert.NotContains(t, write.String(), config.DownloadOperation)
		assert.NotContains(t, write.String(), config.ClearOperation)
	} else {
		assert.Contains(t, write.String(), config.DownloadOperation)
		assert.Contains(t, write.String(), config.ClearOperation)
	}
}

func TestMetaOperationHelp(t *testing.T) {
	write.Reset()
	metaOperationHelp(config.ClearOperation, write)
	expect := "Description:\n  清除本地元数据缓存\n\nUsage:\n  " + util.CliShortName + " meta clear\n"
	assert.Contains(t, write.String(), expect)
	write.Reset()
	metaOperationHelp(config.DownloadOperation, write)
	expect = "Description:\n  下载离线元数据包\n\nUsage:\n  " + util.CliShortName + " meta download [--" + config.ProfileFieldWithCli + "=profileName --" + config.SkipSecureVerify + "=false]\n"
	assert.Contains(t, write.String(), expect)
}

func TestMetaClearHelp(t *testing.T) {
	write.Reset()
	metaClearHelp(write)
	expect := "  清除本地元数据缓存\n\nUsage:\n  " + util.CliShortName + " meta clear\n"
	assert.Equal(t, expect, write.String())
}

func TestMetaDownloadHelp(t *testing.T) {
	write.Reset()
	metaDownloadHelp(write)
	expect := "  下载离线元数据包\n\nUsage:\n  " + util.CliShortName + " meta download [--" + config.ProfileFieldWithCli + "=profileName --" + config.SkipSecureVerify + "=false]\n\nParams:\n  --" + config.SkipSecureVerify + "\n    optional    bool      " + util.GetMessage(util.MSG_SKIP_SECURE_VERIFY_USAGE_TIP) + "\n  --" + config.ProfileFieldWithCli + "\n    optional    string    指定配置项,缺省时使用默认配置项\n  --cli-read-timeout\n    optional    int       I/O超时时间(秒),min=1,默认值10\n  --cli-connect-timeout\n    optional    int       请求连接超时时间(秒),min=1,默认值5\n"
	assert.Contains(t, write.String(), expect)
}

func TestUpdateOperationHelp(t *testing.T) {
	write.Reset()
	context := model.InitializeNewCLIContext()
	context.Command.Service = model.VersionOperate
	context.Write = write
	updateOperationHelp(context)
	result := context.Write.(*bytes.Buffer).String()
	assert.Contains(t, result, "Copyright(C) 2020-2022")
	assert.Contains(t, result, "将"+util.CliName+"更新到最新版本")
	assert.Contains(t, result, util.CliShortName+" update [--"+config.ProfileFieldWithCli+"=profileName --"+config.SkipSecureVerify+"=false]")
	assert.Contains(t, result, util.ParamPrefix+config.SkipSecureVerify)
	assert.Contains(t, result, util.ParamPrefix+config.ProfileFieldWithCli)
	assert.Contains(t, result, util.ParamPrefix+config.ReadTimeoutWithCli)
	assert.Contains(t, result, util.ParamPrefix+config.ConnectTimeoutWithCli)
}

func TestTemplateHelp(t *testing.T) {
	write.Reset()
	templateHelp(write)
	assert.Contains(t, write.String(), "模板管理,进行模板的查看和下载操作")
	assert.Contains(t, write.String(), util.CliShortName+" template <operation> --param1=value1 ...")
}

func TestTemplateOperationHelp(t *testing.T) {
	write.Reset()
	templateOperationHelp("list", write)
	assert.Contains(t, write.String(), "查询所有模板")
	assert.Contains(t, write.String(), util.CliShortName+" template list [--cli-output=table --cli-query=templates]")

	write.Reset()
	templateOperationHelp("download", write)
	assert.Contains(t, write.String(), "下载指定模板到指定目录下")
	assert.Contains(t, write.String(), util.CliShortName+" template download --template-id=templateId [--download-path=downloadPath]")
	assert.Contains(t, write.String(), "--template-id")
	assert.Contains(t, write.String(), "--download-path")
}
