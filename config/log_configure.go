// Package config
// Copyright (c) Huawei Technologies Co., Ltd. 2021-2023. All rights reserved.
package config

import (
	"encoding/json"
	"fmt"
	"hwcloudcli/common"
	"hwcloudcli/util"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// ShowLogConfig 查看日志相关参数配置
func ShowLogConfig(write io.Writer) {
	cliLogger, err := GetLogConfig()
	if err != nil {
		util.Errorln(err)
		return
	}
	var jsonStr string
	if jsonStr, err = util.ConvertMapToJsonStr(cliLogger); err != nil {
		util.Errorln(util.CliTagError(util.GetMessageWithOneParam(util.MSG_LOG_CONFIG_READ_ERROR, err.Error())))
		return
	}
	util.UnicodeAndPrintPrettyJson(write, jsonStr)
}

func checkLevel(paramKey string, paramValue *common.InputParam) error {
	_, ok := levelParamMap[paramValue.Value]
	if !ok {
		return util.UseTagError(util.GetMessageWithTwoParam(util.MSG_INPUT_VALID_LOG_LEVEL_ERROR, paramKey, strings.Join(GetLevelList(), util.Comma)))
	}
	return nil
}

func checkMaxFileSize(paramKey string, paramValue *common.InputParam) error {
	value, err := strconv.Atoi(paramValue.Value)
	if err != nil {
		return util.UseTagError(util.GetMessageWithOneParam(util.MSG_PARAM_SHOULD_BE_INT_ERROR, paramKey))
	}
	if value > MaxFileSizeValue || value < MinFileSizeValue {
		return util.UseTagError(util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, paramKey, fmt.Sprintf("Min.: %d; max.: %d", MinFileSizeValue, MaxFileSizeValue)))
	}
	return nil
}

func checkIntTypeParam(paramKey string, paramValue *common.InputParam) error {
	value, err := strconv.Atoi(paramValue.Value)
	if err != nil || value < 0 {
		return util.UseTagError(util.GetMessageWithOneParam(util.MSG_PARAM_SHOULD_BE_INT_ERROR, paramKey))
	}
	return nil
}

// SetLogConfig 设置日志相关参数
func SetLogConfig(paramMap common.InputParams) error {
	logFile, err := GetLogConfig()
	if err != nil {
		if err.Error() != util.GetMessageWithOneParam(util.MSG_LOG_CONFIGURATION_NOTEXIST_ERROR, util.CliShortName) {
			return err
		}
		logFile = util.NewDefaultLogger(common.GetLogPath())
	}

	if levelValue, ok := paramMap[Level]; ok {
		level, ok := levelParamMap[levelValue.Value]
		if !ok {
			return util.UseTagError(util.GetMessageWithTwoParam(util.MSG_INPUT_VALID_LOG_LEVEL_ERROR, Level, strings.Join(GetLevelList(), util.Comma)))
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
		return util.CliTagError(util.GetMessageWithOneParam(util.MSG_SAVE_LOG_CONFIG_ERROR, util.GetMessage(util.MSG_FILE_FORMAT_RETRY_ERROR)))
	}
	logConfigFile := filepath.Join(common.RootPath, util.CliLogConfigName)
	if err = os.WriteFile(logConfigFile, logConfigBytes, 0600); err != nil {
		return util.UseTagError(util.GetMessageWithOneParam(util.MSG_SAVE_LOG_CONFIG_ERROR, util.GetMessageWithTwoParam(util.MSG_WRITE_FILE_ERROR, logConfigFile, util.HandleOpenFileOrWriteFileByNoStatError(err))))
	}
	util.CliLogInfoAndInfoln(util.GetMessage(util.MSG_CONFIG_SET_SUCCESS))
	return nil
}

// GetLogConfig 从根路径获取logConfig文件内容
func GetLogConfig() (*util.CliLogger, error) {
	var cliLogger util.CliLogger
	logPath := filepath.Join(common.RootPath, util.CliLogConfigName)
	err := readLogConfigFile(logPath, &cliLogger)
	return &cliLogger, err
}

func readLogConfigFile(filePath string, cliLogger *util.CliLogger) error {
	info, err := os.Stat(filePath)
	if err != nil {
		return util.UseTagError(handleStatLogConfigErr(err, filePath))
	}
	if info.Size() > util.MaxMetadataFileSize {
		return util.UseTagError(util.GetMessageWithOneParam(util.MSG_LOG_CONFIG_READ_ERROR, util.GetMessageWithTwoParam(util.MSG_READ_FILE_ERROR, filePath, util.GetMessage(util.MSG_FILE_OVERSIZE_ERROR))))
	}
	var configBytes []byte
	if configBytes, err = os.ReadFile(filePath); err != nil {
		return util.UseTagError(util.GetMessageWithOneParam(util.MSG_LOG_CONFIG_READ_ERROR, util.GetMessageWithTwoParam(util.MSG_READ_FILE_ERROR, filePath, util.HandleOpenOrReadAfterOsStatErr(err))))
	}
	if err = json.Unmarshal(configBytes, cliLogger); err != nil {
		return util.UseTagError(util.GetMessageWithOneParam(util.MSG_LOG_CONFIG_READ_ERROR, util.GetMessageWithTwoParam(util.MSG_READ_FILE_ERROR, filePath, err.Error())))
	}
	return nil
}

func handleStatLogConfigErr(err error, filePath string) string {
	if os.IsPermission(err) {
		return util.GetMessageWithOneParam(util.MSG_LOG_CONFIG_READ_ERROR, util.GetMessageWithTwoParam(util.MSG_READ_FILE_ERROR, filePath, util.GetMessage(util.MSG_FILE_PERMISSION_ERROR)))
	} else if os.IsNotExist(err) {
		return util.GetMessageWithOneParam(util.MSG_LOG_CONFIGURATION_NOTEXIST_ERROR, util.CliShortName)
	}
	return util.GetMessageWithOneParam(util.MSG_LOG_CONFIG_READ_ERROR, err.Error())
}

// LogOperationHelp 日志帮助信息
func LogOperationHelp(write io.Writer) {
	ShowCliInfo(write)
	util.WritePrint(write, FormatWithOperations, Description+util.Colon, util.SpaceStr+util.GetMessage(util.MSG_LOG_HELP_TIPS),
		Usage+util.Colon, util.SpaceStr+util.CliShortName+" log <operation>", AvailableOperation+util.Colon)
	for _, command := range LogCmd {
		util.NoteWrite(write, util.SpaceStr+command)
	}
}

// LogDetailOperationHelp 日志命令级帮助信息
func LogDetailOperationHelp(operation string, write io.Writer) {
	ShowCliInfo(write)
	util.WritePrint(write, "%s%s\n", Description, util.Colon)
	if operationFunc, ok := LogOperationHelpMap[operation]; ok {
		operationFunc(write)
		return
	}
}

func logSetHelp(write io.Writer) {
	logSetTip := util.GetMessage(util.MSG_LOG_SET_USAGE_TIPS)
	logSetCommand := util.CliShortName + " log set --level=info --param1=value1 ..."
	util.WritePrint(write, FormatPrint(FormatWithParams, logSetTip, logSetCommand, Params))
	reservedParamOptions := GetSysParamDescTip()
	for _, param := range GetLogSetParams() {
		if util.IsElemInSlice(param, IntTypeParams) {
			util.WritePrint(write, "  --%v\n    optional    int       %v\n", param, reservedParamOptions[param])
		} else {
			util.WritePrint(write, "  --%v\n    optional    string    %v\n", param, reservedParamOptions[param])
		}
	}
}

// GetLogSetParams 根据不同的station获取对应的用于log set命令的参数
func GetLogSetParams() []string {
	return []string{Level, MaxFileSize, MaxFileNum, RetentionPeriod}
}

func logShowHelp(write io.Writer) {
	logShowTip := util.GetMessage(util.MSG_LOG_SHOW_USAGE_TIPS)
	logShowCommand := util.CliShortName + " log show"
	util.WritePrint(write, FormatPrintWithOutParam(logShowTip, logShowCommand))
}
