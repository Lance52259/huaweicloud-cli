// Copyright (c) Huawei Technologies Co., Ltd. 2021-2021. All rights reserved.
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
        util.UseError.Errorln(err)
        return
    }
    jsonStr, err := getJsonByte(cliLogger)
    if err != nil {
        util.CliError.Errorln(util.GetMessageWithOneParam(util.MSG_READ_LOG_CONFIGURATION_OTHER_ERROR, err.Error()))
        util.CliLogError(fmt.Sprint(util.CliError, util.GetMessageWithOneParam(util.MSG_READ_LOG_CONFIGURATION_OTHER_ERROR, err.Error())))
        return
    }
    var logConfigStr bytes.Buffer
    err = json.Indent(&logConfigStr, jsonStr, util.NullString, util.SpaceStr)
    if err != nil {
        util.CliError.Errorln(util.GetMessageWithOneParam(util.MSG_READ_LOG_CONFIGURATION_OTHER_ERROR, err.Error()))
        util.CliLogError(fmt.Sprint(util.CliError, util.GetMessageWithOneParam(util.MSG_READ_LOG_CONFIGURATION_OTHER_ERROR, err.Error())))
        return
    }
    fmt.Fprintf(write, "%s\n", logConfigStr.String())
}

func checkLevel(key, param string) (int, error) {
    i, ok := levelParamMap[param]
    if !ok {
        return IndexInitValue, fmt.Errorf(util.GetMessageWithTwoParam(util.MSG_INPUT_VALID_LOG_LEVEL_ERROR, key, strings.Join(levelList, util.Comma)))
    }
    return i, nil
}

func checkIntTypeParam(key, param string) (int, error) {
    value, err := strconv.Atoi(param)
    if err != nil || value < 0 {
        return IndexInitValue, fmt.Errorf(util.GetMessageWithOneParam(util.MSG_PARAM_SHOULD_BE_INT_ERROR, key))
    }
    return value, nil
}

// 设置日志相关参数
func SetLogConfig(paramMap map[string]int) error {
    logFile, err := GetLogConfig()
    if err != nil {
        if err.Error() != util.GetMessage(util.MSG_LOG_CONFIGURATION_NOTEXIST_ERROR) {
            return util.UseError.FormatError(err)
        }
        logFile = util.NewDefaultLogger(meta.GetLogPath())
    }

    if levelValue, ok := paramMap[level]; ok {
        logFile.SetLevel(levelValue)
    }

    if numValue, ok := paramMap[maxFileNum]; ok {
        logFile.MaxFileNum = numValue
    }

    if sizeValue, ok := paramMap[maxFileSize]; ok {
        logFile.MaxFileSize = int64(sizeValue)
    }

    if timeValue, ok := paramMap[retentionPeriod]; ok {
        logFile.LogRetentionPeriod = timeValue
    }

    logConfigBytes, err := json.MarshalIndent(logFile, util.NullString, util.Tabs)
    if err != nil {
        util.CliLogError(fmt.Sprint(util.CliError, util.GetMessageWithOneParam(util.MSG_WRITE_LOG_FILE_ERROR, err.Error())))
        return util.CliError.FormatError(util.GetMessageWithOneParam(util.MSG_WRITE_LOG_FILE_ERROR, err.Error()))
    }
    path := filepath.Join(meta.GetRootPath(), util.CliLogConfigName)
    err = ioutil.WriteFile(path, logConfigBytes, 0600)
    if err == nil {
        util.Infoln(util.GetMessage(util.MSG_CONFIG_SET_SUCCESS))
        util.CliLogInfo(util.GetMessage(util.MSG_CONFIG_SET_SUCCESS))
        return nil
    }
    return util.UseError.FormatError(util.GetMessageWithOneParam(util.MSG_WRITE_LOG_FILE_ERROR, err.Error()))
}

// 从根路径获取logConfig文件内容
func GetLogConfig() (*util.CliLogger, error) {
    var cliLogger util.CliLogger
    logPath := filepath.Join(meta.GetRootPath(), util.CliLogConfigName)
    err := readLogConfigFile(logPath, &cliLogger)
    return &cliLogger, err
}

func readLogConfigFile(filePath string, cliLogger *util.CliLogger) error {
    info, err := os.Stat(filePath)
    if err != nil {
        if os.IsPermission(err) {
            return fmt.Errorf(util.GetMessageWithOneParam(util.MSG_READ_LOG_CONFIGURATION_DIR_PERMISSION_ERROR, filePath))
        } else if os.IsNotExist(err) {
            return fmt.Errorf(util.GetMessage(util.MSG_LOG_CONFIGURATION_NOTEXIST_ERROR))
        } else {
            return fmt.Errorf(util.GetMessageWithOneParam(util.MSG_READ_LOG_CONFIGURATION_OTHER_ERROR, err.Error()))
        }
    }
    if info.Size() > util.MaxMetadataFileSize {
        return fmt.Errorf(util.GetMessageWithOneParam(util.MSG_READ_LOG_CONFIGURATION_OVERSIZE_ERROR, filePath))
    }
    configBytes, err := ioutil.ReadFile(filePath)
    if err != nil {
        if os.IsPermission(err) {
            return fmt.Errorf(util.GetMessageWithOneParam(util.MSG_READ_LOG_CONFIGURATION_PERMISSION_ERROR, filePath))
        }
        return fmt.Errorf(util.GetMessageWithOneParam(util.MSG_READ_LOG_CONFIGURATION_OTHER_ERROR, err.Error()))

    }
    if err = json.Unmarshal(configBytes, cliLogger); err != nil {
        return fmt.Errorf(util.GetMessageWithOneParam(util.MSG_READ_LOG_CONFIGURATION_FORMAT_ERROR, filePath))
    }
    return nil
}

// 日志帮助信息
func LogOperationHelp(write io.Writer) {
    ShowCliInfo(write)
    completeTip := util.GetMessage(util.MSG_LOG_HELP_TIP)
    completeCommand := "hcloud log <operation>"
    fmt.Fprint(write, formatPrint(formatWithOperations, completeTip, completeCommand, AvailableOperation))
    for i := 0; i < len(LogCmd); i++ {
        util.NoteWrite(write, util.SpaceStr+LogCmd[i])
    }
}

// 日志命令级帮助信息
func LogDetailOperationHelp(operation string, write io.Writer) {
    ShowCliInfo(write)
    fmt.Fprintf(write, "%s%s\n", Description, Colon)
    if operationFunc, ok := LogOperationHelpMap[operation]; ok {
        operationFunc(write)
        return
    }
}

func logSetHelp(write io.Writer) {
    logSetTip := util.GetMessage(util.MSG_LOG_SET_USAGE_TIP)
    logSetCommand := "hcloud log set --level=info --param1=value1 ..."
    fmt.Fprint(write, formatPrint(formatWithParams, logSetTip, logSetCommand, Params))
    param := LogSetParam
    for index := 0; index < len(param); index++ {
        if util.IsElemInSlice(param[index], IntTypeParam) {
            fmt.Fprintf(write, "  --%v\n    optional    int       %v\n", param[index], util.GetMessage(ReservedParamOptions[param[index]]))
        } else {
            fmt.Fprintf(write, "  --%v\n    optional    string    %v\n", param[index], util.GetMessage(ReservedParamOptions[param[index]]))
        }
    }
}

func logShowHelp(write io.Writer) {
    logShowTip := util.GetMessage(util.MSG_LOG_SHOW_USAGE_TIP)
    logShowCommand := "hcloud log show"
    fmt.Fprint(write, formatPrintWithOutParam(logShowTip, logShowCommand))
}
