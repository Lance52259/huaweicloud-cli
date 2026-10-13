// Copyright (c) Huawei Technologies Co., Ltd. 2022-2026. All rights reserved.
package system

import (
	"fmt"
	"github.com/stretchr/testify/assert"
	"hwcloudcli/config"
	"hwcloudcli/util"
	"strconv"
	"testing"
	"time"
)

func TestUpdateOperationHelp(t *testing.T) {
	updateOperationHelp(write)
	result := write.String()
	assert.Contains(t, result, "Copyright(C) 2020-"+strconv.Itoa(time.Now().Year()))
	assert.Contains(t, result, util.GetMessageWithOneParam(util.MSG_UPDATE_USAGE_TIPS, util.CliName))
	assert.Contains(t, result, util.CliShortName+" update [--"+config.ProfileParam+"=profileName --"+config.SkipSecureVerify+"=false]")
	assert.Contains(t, result, util.ParamPrefix+config.SkipSecureVerify)
	assert.Contains(t, result, util.ParamPrefix+config.ProfileParam)
	assert.Contains(t, result, util.ParamPrefix+config.ReadTimeoutParam)
	assert.Contains(t, result, util.ParamPrefix+config.ConnectTimeoutParam)
	write.Reset()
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

func TestLogOperationHelp(t *testing.T) {
	LogOperationHelp(write)
	copyright := "\nKooCLI Version 0.1 Copyright(C) 2020-" + strconv.Itoa(time.Now().Year())
	expect := "\n\nDescription:\n  " + util.GetMessage(util.MSG_LOG_HELP_TIPS) +
		"\n\nUsage:\n  " + util.CliShortName + " log <operation>\n\nAvailable Operations:\n"
	if util.IsWindows() {
		assert.Contains(t, write.String(), copyright)
		assert.Contains(t, write.String(), expect)
	} else {
		assert.Contains(t, write.String(), copyright)
		assert.Contains(t, write.String(), expect+"  set\n  show\n")
	}
	write.Reset()
}

func TestLogDetailOperationHelp(t *testing.T) {
	LogDetailOperationHelp(config.SetOperation, write)
	expect := `
Params:
  --level
    optional    string    ` + util.GetMessageWithOneParam(util.MSG_LOG_LEVEL_USAGE_TIPS, util.BracketJoined(config.GetLevelList())) + `
  --max-file-size
    optional    int       ` + util.GetMessageWithThreeParam(util.MSG_LOG_MAX_FILE_SIZE_USAGE_TIPS, strconv.Itoa(config.MinFileSizeValue),
		strconv.Itoa(config.MaxFileSizeValue), strconv.Itoa(util.DefaultFileSizeValue)) + `
  --max-file-num
    optional    int       ` + util.GetMessageWithOneParam(util.MSG_LOG_MAX_FILE_NUM_USAGE_TIPS, strconv.Itoa(util.DefaultFileNumValue)) + `
  --retention-period
    optional    int       ` + util.GetMessage(util.MSG_LOG_RETENTION_PERIOD_USAGE_TIPS) + `
`
	assert.Contains(t, write.String(), "Description:\n  "+util.GetMessage(util.MSG_LOG_SET_USAGE_TIPS))
	assert.Contains(t, write.String(), fmt.Sprintf("Usage:\n  %s log set --level=info --param1=value1 ...", util.CliShortName))
	assert.Contains(t, write.String(), expect)
	write.Reset()

	LogDetailOperationHelp(config.ShowOperation, write)
	assert.Contains(t, write.String(), "Description:\n  "+util.GetMessage(util.MSG_LOG_SHOW_USAGE_TIPS))
	assert.Contains(t, write.String(), fmt.Sprintf("Usage:\n  %s log show", util.CliShortName))
	write.Reset()
}
