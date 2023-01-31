// Copyright (c) Huawei Technologies Co., Ltd. 2021-2022. All rights reserved.
package config

import (
	"bytes"
	"encoding/json"
	"fmt"
	"hwcloudcli/meta"
	"hwcloudcli/util"
	"io"
	"io/ioutil"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// 查看日志相关参数配置
func ShowLogConfig(write io.Writer) {
	cliLogger, err := GetLogConfig()
	if err != nil {
		util.Errorln(err)
		return
	}
	jsonStr, err := getJsonByte(cliLogger)
	if err != nil {
		util.Errorln(util.CliTagError(util.GetMessageWithOneParam(util.MSG_READ_LOG_CONFIGURATION_OTHER_ERROR, err.Error())))
		return
	}
	var logConfigStr bytes.Buffer
	err = json.Indent(&logConfigStr, jsonStr, util.NullString, util.SpaceStr)
	if err != nil {
		util.Errorln(util.CliTagError(util.GetMessageWithOneParam(util.MSG_READ_LOG_CONFIGURATION_OTHER_ERROR, err.Error())))
		return
	}
	util.WritePrint(write, "%s\n", logConfigStr.String())
}

func checkLevel(paramKey string, paramValue *meta.InputParam) error {
	_, ok := levelParamMap[paramValue.Value]
	if !ok {
		return util.UseTagError(util.GetMessageWithTwoParam(util.MSG_INPUT_VALID_LOG_LEVEL_ERROR, paramKey, strings.Join(LevelList, util.Comma)))
	}
	return nil
}

func checkMaxFileSize(paramKey string, paramValue *meta.InputParam) error {
	value, err := strconv.Atoi(paramValue.Value)
	if err != nil || value < 0 {
		return util.UseTagError(util.GetMessageWithOneParam(util.MSG_PARAM_SHOULD_BE_INT_ERROR, paramKey))
	}
	if value > MaxFileSizeValue || value < MinFileSizeValue {
		return util.UseTagError(util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, paramKey, fmt.Sprintf("Min.: %d; max.: %d", MinFileSizeValue, MaxFileSizeValue)))
	}
	return nil
}

func checkIntTypeParam(paramKey string, paramValue *meta.InputParam) error {
	value, err := strconv.Atoi(paramValue.Value)
	if err != nil || value < 0 {
		return util.UseTagError(util.GetMessageWithOneParam(util.MSG_PARAM_SHOULD_BE_INT_ERROR, paramKey))
	}
	return nil
}

// 设置日志相关参数
func SetLogConfig(paramMap meta.InputParams) error {
	logFile, err := GetLogConfig()
	if err != nil {
		if err.Error() != util.GetMessageWithOneParam(util.MSG_LOG_CONFIGURATION_NOTEXIST_ERROR, util.CliShortName) {
			return err
		}
		logFile = util.NewDefaultLogger(meta.GetLogPath())
	}

	if levelValue, ok := paramMap[Level]; ok {
		level, ok := levelParamMap[levelValue.Value]
		if !ok {
			return util.UseTagError(util.GetMessageWithTwoParam(util.MSG_INPUT_VALID_LOG_LEVEL_ERROR, Level, strings.Join(LevelList, util.Comma)))
		}
		logFile.SetLevel(level)
	}

	if numValue, ok := paramMap[MaxFileNum]; ok {
		logFile.MaxFileNum, err = strconv.Atoi(numValue.Value)
		if err != nil {
			return util.UseTagError(util.GetMessageWithOneParam(util.MSG_PARAM_SHOULD_BE_INT_ERROR, MaxFileNum))
		}
	}

	if sizeValue, ok := paramMap[MaxFileSize]; ok {
		intValue, err := strconv.Atoi(sizeValue.Value)
		if err != nil {
			return util.UseTagError(util.GetMessageWithOneParam(util.MSG_PARAM_SHOULD_BE_INT_ERROR, MaxFileSize))
		}
		logFile.MaxFileSize = int64(intValue)
	}

	if timeValue, ok := paramMap[RetentionPeriod]; ok {
		logFile.LogRetentionPeriod, err = strconv.Atoi(timeValue.Value)
		if err != nil {
			return util.UseTagError(util.GetMessageWithOneParam(util.MSG_PARAM_SHOULD_BE_INT_ERROR, RetentionPeriod))
		}
	}

	logConfigBytes, err := util.ToDefaultStyleByte(logFile)
	if err != nil {
		return util.CliTagError(util.GetMessageWithOneParam(util.MSG_WRITE_LOG_FILE_ERROR, err.Error()))
	}
	path := filepath.Join(meta.RootPath, util.CliLogConfigName)
	err = ioutil.WriteFile(path, logConfigBytes, 0600)
	if err == nil {
		util.Infoln(util.GetMessage(util.MSG_CONFIG_SET_SUCCESS))
		util.CliLogInfo(util.GetMessage(util.MSG_CONFIG_SET_SUCCESS))
		return nil
	}
	return util.UseTagError(util.GetMessageWithOneParam(util.MSG_WRITE_LOG_FILE_ERROR, err.Error()))
}

// 从根路径获取logConfig文件内容
func GetLogConfig() (*util.CliLogger, error) {
	var cliLogger util.CliLogger
	logPath := filepath.Join(meta.RootPath, util.CliLogConfigName)
	err := readLogConfigFile(logPath, &cliLogger)
	return &cliLogger, err
}

func readLogConfigFile(filePath string, cliLogger *util.CliLogger) error {
	info, err := os.Stat(filePath)
	if err != nil {
		return handleOsStatErrorForLogConfig(err, filePath)
	}
	if info.Size() > util.MaxMetadataFileSize {
		return util.UseTagError(util.GetMessageWithOneParam(util.MSG_READ_LOG_CONFIGURATION_OVERSIZE_ERROR, filePath))
	}
	configBytes, err := ioutil.ReadFile(filePath)
	if err != nil {
		if os.IsPermission(err) {
			return util.UseTagError(util.GetMessageWithOneParam(util.MSG_READ_LOG_CONFIGURATION_PERMISSION_ERROR, filePath))
		}
		return util.UseTagError(util.GetMessageWithOneParam(util.MSG_READ_LOG_CONFIGURATION_OTHER_ERROR, err.Error()))

	}
	if err = json.Unmarshal(configBytes, cliLogger); err != nil {
		return util.UseTagError(util.GetMessageWithOneParam(util.MSG_READ_LOG_CONFIGURATION_FORMAT_ERROR, filePath))
	}
	return nil
}

func handleOsStatErrorForLogConfig(err error, filePath string) error {
	if os.IsPermission(err) {
		return util.UseTagError(util.GetMessageWithOneParam(util.MSG_READ_LOG_CONFIGURATION_DIR_PERMISSION_ERROR, filePath))
	} else if os.IsNotExist(err) {
		return util.UseTagError(util.GetMessageWithOneParam(util.MSG_LOG_CONFIGURATION_NOTEXIST_ERROR, util.CliShortName))
	} else {
		return util.UseTagError(util.GetMessageWithOneParam(util.MSG_READ_LOG_CONFIGURATION_OTHER_ERROR, err.Error()))
	}
}

// 日志帮助信息
func LogOperationHelp(write io.Writer) {
	ShowCliInfo(write)
	completeTip := util.GetMessage(util.MSG_LOG_HELP_TIP)
	completeCommand := util.CliShortName + " log <operation>"
	fmt.Fprint(write, FormatPrint(FormatWithOperations, completeTip, completeCommand, AvailableOperation))
	for _, command := range LogCmd {
		util.NoteWrite(write, util.SpaceStr+command)
	}
}

// 日志命令级帮助信息
func LogDetailOperationHelp(operation string, write io.Writer) {
	ShowCliInfo(write)
	util.WritePrint(write, "%s%s\n", Description, util.Colon)
	if operationFunc, ok := LogOperationHelpMap[operation]; ok {
		operationFunc(write)
		return
	}
}

func logSetHelp(write io.Writer) {
	logSetTip := util.GetMessage(util.MSG_LOG_SET_USAGE_TIP)
	logSetCommand := util.CliShortName + " log set --level=info --param1=value1 ..."
	fmt.Fprint(write, FormatPrint(FormatWithParams, logSetTip, logSetCommand, Params))
	params := LogSetParams
	reservedParamOptions := GetSysParamDescTip()
	for _, param := range params {
		if util.IsElemInSlice(param, IntTypeParams) {
			util.WritePrint(write, "  --%v\n    optional    int       %v\n", param, reservedParamOptions[param])
		} else {
			util.WritePrint(write, "  --%v\n    optional    string    %v\n", param, reservedParamOptions[param])
		}
	}
}

func logShowHelp(write io.Writer) {
	logShowTip := util.GetMessage(util.MSG_LOG_SHOW_USAGE_TIP)
	logShowCommand := util.CliShortName + " log show"
	fmt.Fprint(write, FormatPrintWithOutParam(logShowTip, logShowCommand))
}
