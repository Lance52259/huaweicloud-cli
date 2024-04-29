// Copyright (c) Huawei Technologies Co., Ltd. 2021-2024. All rights reserved.
package config

import (
	"errors"
	"fmt"
	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/assert"
	"hwcloudcli/common"
	"hwcloudcli/util"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

var (
	paramLog = common.InputParams{
		MaxFileSize:     &common.InputParam{Value: "10", IsCustom: false, IsEncrypt: false, HasParsed: false},
		MaxFileNum:      &common.InputParam{Value: "3", IsCustom: false, IsEncrypt: false, HasParsed: false},
		Level:           &common.InputParam{Value: "info", IsCustom: false, IsEncrypt: false, HasParsed: false},
		RetentionPeriod: &common.InputParam{Value: "30", IsCustom: false, IsEncrypt: false, HasParsed: false},
	}
)

func TestCheckLevel(t *testing.T) {
	paramValue := &common.InputParam{Value: "test", IsEncrypt: false, IsCustom: false, HasParsed: false}
	err := checkLevel(Level, paramValue)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_INPUT_VALID_LOG_LEVEL_ERROR, Level, strings.Join(GetLevelList(), util.Comma))))
	paramValue = &common.InputParam{Value: "info", IsEncrypt: false, IsCustom: false, HasParsed: false}
	err = checkLevel(Level, paramValue)
	assert.Nil(t, err)
	assert.Equal(t, "info", paramValue.Value)
}

func TestCheckMaxFileSize(t *testing.T) {
	paramValue := &common.InputParam{Value: "test", IsEncrypt: false, IsCustom: false, HasParsed: false}
	err := checkMaxFileSize(MaxFileSize, paramValue)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_PARAM_SHOULD_BE_INT_ERROR, MaxFileSize)))
	paramValue = &common.InputParam{Value: "0", IsEncrypt: false, IsCustom: false, HasParsed: false}
	err = checkMaxFileSize(MaxFileSize, paramValue)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, MaxFileSize, fmt.Sprintf("Min.: %d; max.: %d", MinFileSizeValue, MaxFileSizeValue))))
	paramValue = &common.InputParam{Value: "101", IsEncrypt: false, IsCustom: false, HasParsed: false}
	err = checkMaxFileSize(MaxFileSize, paramValue)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, MaxFileSize, fmt.Sprintf("Min.: %d; max.: %d", MinFileSizeValue, MaxFileSizeValue))))
	paramValue = &common.InputParam{Value: "50", IsEncrypt: false, IsCustom: false, HasParsed: false}
	err = checkMaxFileSize(MaxFileSize, paramValue)
	assert.Nil(t, err)
	assert.Equal(t, "50", paramValue.Value)
}

func TestCheckIntTypeParam(t *testing.T) {
	paramValue := &common.InputParam{Value: "test", IsEncrypt: false, IsCustom: false, HasParsed: false}
	err := checkIntTypeParam(MaxFileSize, paramValue)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_PARAM_SHOULD_BE_INT_ERROR, MaxFileSize)))
	paramValue = &common.InputParam{Value: "-10", IsEncrypt: false, IsCustom: false, HasParsed: false}
	err = checkIntTypeParam(MaxFileSize, paramValue)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_PARAM_SHOULD_BE_INT_ERROR, MaxFileSize)))
	paramValue = &common.InputParam{Value: "10", IsEncrypt: false, IsCustom: false, HasParsed: false}
	err = checkIntTypeParam(MaxFileSize, paramValue)
	assert.Nil(t, err)
	assert.Equal(t, "10", paramValue.Value)
}

func TestSetLogConfig(t *testing.T) {
	err := os.WriteFile(util.CliLogConfigName, []byte("test"), 0600)
	assert.Nil(t, err)
	common.RootPath = util.NullString
	err = SetLogConfig(paramLog)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_LOG_CONFIG_READ_ERROR, util.GetMessageWithTwoParam(util.MSG_READ_FILE_ERROR, util.CliLogConfigName, "invalid character 'e' in literal true (expecting 'r')"))))
	util.RemovePath(util.CliLogConfigName)
	logParams := common.InputParams{Level: &common.InputParam{Value: "test", IsCustom: false, IsEncrypt: false, HasParsed: false}}
	err = SetLogConfig(logParams)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_INPUT_VALID_LOG_LEVEL_ERROR, Level, strings.Join(GetLevelList(), util.Comma))))

	logParams = common.InputParams{MaxFileNum: &common.InputParam{Value: "test", IsCustom: false, IsEncrypt: false, HasParsed: false}}
	err = SetLogConfig(logParams)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_PARAM_SHOULD_BE_INT_ERROR, MaxFileNum)))

	logParams = common.InputParams{MaxFileSize: &common.InputParam{Value: "test", IsCustom: false, IsEncrypt: false, HasParsed: false}}
	err = SetLogConfig(logParams)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_PARAM_SHOULD_BE_INT_ERROR, MaxFileSize)))

	logParams = common.InputParams{MaxFileSize: &common.InputParam{Value: "test", IsCustom: false, IsEncrypt: false, HasParsed: false}}
	err = SetLogConfig(logParams)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_PARAM_SHOULD_BE_INT_ERROR, MaxFileSize)))

	err = SetLogConfig(paramLog)
	assert.Nil(t, err)
	util.RemovePath(util.CliLogConfigName)
}

func TestGetLogConfig(t *testing.T) {
	err := SetLogConfig(paramLog)
	assert.Nil(t, err)
	result, err := GetLogConfig()
	assert.Nil(t, err)
	assert.Equal(t, logrus.InfoLevel, result.LogLevel)
	assert.Equal(t, int64(10), result.MaxFileSize)
	assert.Equal(t, 3, result.MaxFileNum)
	assert.Equal(t, 30, result.LogRetentionPeriod)
	util.RemovePath(util.CliLogConfigName)
}

func TestShowLogConfig(t *testing.T) {
	util.RemovePath(filepath.Join(common.RootPath, util.CliLogConfigName))
	ShowLogConfig(write)
	assert.Equal(t, util.NullString, write.String())
	err := SetLogConfig(paramLog)
	assert.Nil(t, err)
	write.Reset()
	ShowLogConfig(write)
	expect := "{\n  \"maxFileSize\": 10,\n  \"maxFileNum\": 3,\n  \"logLevel\": \"info\",\n  \"logRetentionPeriod\": 30\n}\n"
	assert.Equal(t, expect, write.String())
	util.RemovePath(util.CliLogConfigName)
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
	LogDetailOperationHelp(SetOperation, write)
	expect := `
Params:
  --level
    optional    string    ` + util.GetMessageWithOneParam(util.MSG_LOG_LEVEL_USAGE_TIPS, util.BracketJoined(GetLevelList())) + `
  --max-file-size
    optional    int       ` + util.GetMessageWithThreeParam(util.MSG_LOG_MAX_FILE_SIZE_USAGE_TIPS, strconv.Itoa(MinFileSizeValue),
		strconv.Itoa(MaxFileSizeValue), strconv.Itoa(util.DefaultFileSizeValue)) + `
  --max-file-num
    optional    int       ` + util.GetMessageWithOneParam(util.MSG_LOG_MAX_FILE_NUM_USAGE_TIPS, strconv.Itoa(util.DefaultFileNumValue)) + `
  --retention-period
    optional    int       ` + util.GetMessage(util.MSG_LOG_RETENTION_PERIOD_USAGE_TIPS) + `
`
	assert.Contains(t, write.String(), "Description:\n  "+util.GetMessage(util.MSG_LOG_SET_USAGE_TIPS))
	assert.Contains(t, write.String(), fmt.Sprintf("Usage:\n  %s log set --level=info --param1=value1 ...", util.CliShortName))
	assert.Contains(t, write.String(), expect)
	write.Reset()

	LogDetailOperationHelp(ShowOperation, write)
	assert.Contains(t, write.String(), "Description:\n  "+util.GetMessage(util.MSG_LOG_SHOW_USAGE_TIPS))
	assert.Contains(t, write.String(), fmt.Sprintf("Usage:\n  %s log show", util.CliShortName))
	write.Reset()
}

func TestHandleStatLogConfigErr(t *testing.T) {
	errMsg := handleStatLogConfigErr(os.ErrPermission, common.ConfigPath)
	assert.Equal(t, util.GetMessageWithOneParam(util.MSG_LOG_CONFIG_READ_ERROR, util.GetMessageWithTwoParam(util.MSG_READ_FILE_ERROR, common.ConfigPath, util.GetMessage(util.MSG_FILE_PERMISSION_ERROR))), errMsg)
	errMsg = handleStatLogConfigErr(os.ErrNotExist, common.ConfigPath)
	assert.Equal(t, util.GetMessageWithOneParam(util.MSG_LOG_CONFIGURATION_NOTEXIST_ERROR, util.CliShortName), errMsg)
	errMsg = handleStatLogConfigErr(errors.New("test"), common.ConfigPath)
	assert.Equal(t, util.GetMessageWithOneParam(util.MSG_LOG_CONFIG_READ_ERROR, "test"), errMsg)
}
