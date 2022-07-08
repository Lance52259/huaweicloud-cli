// Copyright (c) Huawei Technologies Co., Ltd. 2020-2022. All rights reserved.
package util

import (
    "errors"
    "fmt"
    "github.com/sirupsen/logrus"
    "github.com/stretchr/testify/assert"
    "io/ioutil"
    "os"
    "path/filepath"
    "testing"
)

var logPath string
var logFileName string
var logFileForTest string

func TestMain(m *testing.M) {
    homePath, err := GetHomePath()
    if err != nil {
        return
    }
    logPath = filepath.Join(homePath, Separator+CliShortName, "log")
    logFileName = fmt.Sprintf(CliLogFileName, CliShortName)
    logFileForTest = filepath.Join(logPath, logFileName)
    setInfoLevelLogForTest()
    exitCode := m.Run()
    os.Exit(exitCode)
}

func TestNewDefaultLogger(t *testing.T) {
    result := NewDefaultLogger(logPath)
    assert.Equal(t, logPath, result.Path)
    assert.Equal(t, int64(20), result.MaxFileSize)
    assert.Equal(t, saveAllFiles, result.MaxFileNum)
    assert.Equal(t, logrus.ErrorLevel, result.LogLevel)
    assert.Equal(t, 90, result.LogRetentionPeriod)
}

func TestNewCliLogger(t *testing.T) {
    NewCliLogger(nil)
    defaultLogger := NewDefaultLogger(logPath)
    NewCliLogger(defaultLogger)
    assert.Equal(t, defaultLogger, CliLog.Out)
    assert.Equal(t, logrus.ErrorLevel, CliLog.Level)
}

func TestSetCliLoggerFormat(t *testing.T) {
    defaultLogger := NewDefaultLogger(logPath)
    NewCliLogger(defaultLogger)
    SetCliLoggerFormat("serviceName", "apiName")
    assert.Equal(t, &cliLogFormat{serviceName: "serviceName", apiName: "apiName"}, CliLog.Formatter)
}

func TestWrite(t *testing.T) {
    defaultLogger := NewDefaultLogger(logPath)
    defaultLogger.MaxFileNum = 3
    defaultLogger.MaxFileSize = 20
    value := []byte("1234")
    lenByte, err := defaultLogger.Write(value)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.Equal(t, 4, lenByte)
    RemovePath(filepath.Join(logPath, logFileName))
}

func setInfoLevelLogForTest() {
    defaultLogger := NewDefaultLogger(logPath)
    defaultLogger.SetLevel(4)
    NewCliLogger(defaultLogger)
}

func TestCliLogInfo(t *testing.T) {
    RemovePath(logFileForTest)
    CliLog = nil
    CliLogInfo("----i am an info----")
    _, err := os.Stat(logFileForTest)
    assert.True(t, os.IsNotExist(err))
    setInfoLevelLogForTest()
    CliLogInfo("----i am an info----")
    file, err := ioutil.ReadFile(logFileForTest)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.Contains(t, string(file), "INFO [][] - ----i am an info----")
    RemovePath(logFileForTest)
}

func TestCliLogWarning(t *testing.T) {
    RemovePath(logFileForTest)
    CliLog = nil
    CliLogWarning("----i am a warning----")
    _, err := os.Stat(logFileForTest)
    assert.True(t, os.IsNotExist(err))
    setInfoLevelLogForTest()
    CliLogWarning("----i am a warning----")
    file, err := ioutil.ReadFile(logFileForTest)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.Contains(t, string(file), "WARNING [][] - ----i am a warning----")
    RemovePath(logFileForTest)
}

func TestCliLogError(t *testing.T) {
    RemovePath(logFileForTest)
    CliLogError("----i am an error----")
    file, err := ioutil.ReadFile(logFileForTest)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.Contains(t, string(file), "ERROR [][] - ----i am an error----")
    RemovePath(logFileForTest)
}

func TestCliLogErrorAndPrintln(t *testing.T) {
    RemovePath(logFileForTest)
    CliLogErrorAndPrintln("----i am an error----")
    file, err := ioutil.ReadFile(logFileForTest)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.Contains(t, string(file), "ERROR [][] - ----i am an error----")
    RemovePath(logFileForTest)
}

func TestCliLogInfoAndDebug(t *testing.T) {
    RemovePath(logFileForTest)
    CliLogInfoAndDebug("----i am an info----")
    file, err := ioutil.ReadFile(logFileForTest)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.Contains(t, string(file), "INFO [][] - ----i am an info----")
    RemovePath(logFileForTest)
}

func TestRemoveUnnecessaryFile(t *testing.T) {
    RemovePath(logPath)
    err := MakeDirIfNotExist(logPath)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    fileNames := []string{filepath.Join(logPath, logFileName), filepath.Join(logPath, logFileName+".1"), filepath.Join(logPath, logFileName+".2"), filepath.Join(logPath, logFileName+".3")}
    for _, file := range fileNames {
        logfile, err := os.OpenFile(file, os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0600)
        assert.Nil(t, err)
        if err != nil {
            return
        }
        err = logfile.Close()
        assert.Nil(t, err)
        if err != nil {
            return
        }
    }
    defaultLogger := NewDefaultLogger(logPath)
    defaultLogger.LogRetentionPeriod = 0
    defaultLogger.removeUnnecessaryFile()
    defaultLogger.LogRetentionPeriod = 90
    defaultLogger.MaxFileNum = 2
    defaultLogger.MaxFileSize = 20
    NewCliLogger(defaultLogger)
    logFile, err := ioutil.ReadDir(logPath)
    if err != nil {
        return
    }
    assert.Nil(t, err)
    assert.Len(t, logFile, 4)
    defaultLogger.removeUnnecessaryFile()
    logFile, err = ioutil.ReadDir(logPath)
    assert.Nil(t, err)
    if err == nil {
        assert.Len(t, logFile, 2)
        RemovePath(logPath)
    }
}

func TestSetCLIWorkMode(t *testing.T) {
    DebugMode = false
    SetCLIWorkMode([]string{CliShortName, "HWCloudCliTest", "AddResource", "--debug"})
    assert.True(t, DebugMode)
    DebugMode = false
    DryRunMode = false
    SetCLIWorkMode([]string{CliShortName, "HWCloudCliTest", "AddResource", "--dryrun"})
    assert.True(t, DryRunMode)
    DryRunMode = false
    SetCLIWorkMode([]string{CliShortName, "HWCloudCliTest", "AddResource", "--dryrun", "--debug", "--project=test"})
    assert.True(t, DryRunMode)
    assert.True(t, DebugMode)
    DebugMode = false
    DryRunMode = false
}

func TestSetLevel(t *testing.T) {
    defaultLogger := NewDefaultLogger(logPath)
    defaultLogger.SetLevel(4)
    assert.Equal(t, logrus.InfoLevel, defaultLogger.LogLevel)
}

func TestMakeDirIfNotExist(t *testing.T) {
    curDir := "TestMKDir"
    _, err := os.Stat(curDir)
    assert.True(t, os.IsNotExist(err))

    err = MakeDirIfNotExist(curDir)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    _, err = os.Stat(curDir)
    assert.False(t, os.IsNotExist(err))
    if err == nil || !os.IsNotExist(err) {
        RemovePath(curDir)
    }
}

func TestHandleError(t *testing.T) {
    errMessage := os.ErrPermission
    err := handleError(errMessage, "test")
    assert.EqualError(t, err, GetMessageWithOneParam(MSG_CACHE_MAKE_DIR_PERMISSION_ERROR, "test"))

    errMessage = errors.New(NoSpaceToWritStr)
    err = handleError(errMessage, "test")
    assert.EqualError(t, err, GetMessageWithOneParam(MSG_CACHE_MAKE_DIR_NO_SPACE_ERROR, "test"))

    errMessage = errors.New("new error")
    err = handleError(errMessage, "test")
    assert.EqualError(t, err, GetMessageWithTwoParam(MSG_CACHE_MAKE_DIR_NOT_EXIST_ERROR, "test", "new error"))
}

func TestSetCliAbsPath(t *testing.T) {
    result := SetCliAbsPath()
    assert.Nil(t, result)
}
