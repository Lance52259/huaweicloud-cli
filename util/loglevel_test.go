// Copyright (c) Huawei Technologies Co., Ltd. 2020-2022. All rights reserved.
package util

import (
    "github.com/sirupsen/logrus"
    "github.com/stretchr/testify/assert"
    "io/ioutil"
    "os"
    "path/filepath"
    "testing"
)

func TestNewDefaultLogger(t *testing.T) {
    result := NewDefaultLogger(CliLogFileName)
    assert.Equal(t, CliLogFileName, result.Path)
    assert.Equal(t, int64(20), result.MaxFileSize)
    assert.Equal(t, saveAllFiles, result.MaxFileNum)
    assert.Equal(t, logrus.ErrorLevel, result.LogLevel)
    assert.Equal(t, 90, result.LogRetentionPeriod)
}

func TestNewCliLogger(t *testing.T) {
    defaultLogger := NewDefaultLogger(CliLogFileName)
    NewCliLogger(defaultLogger)
    assert.Equal(t, defaultLogger, CliLog.Out)
    assert.Equal(t, logrus.ErrorLevel, CliLog.Level)
}

func TestWrite(t *testing.T) {
    homePath, err := GetHomePath()
    assert.Nil(t, err)
    if err != nil {
        return
    }
    logPath := filepath.Join(homePath, ".hcloud", "log")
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
    RemovePath(filepath.Join(logPath, CliLogFileName))
}

func TestCliLogInfo(t *testing.T) {
    homePath, err := GetHomePath()
    assert.Nil(t, err)
    if err != nil {
        return
    }
    logPath := filepath.Join(homePath, ".hcloud", "log")
    defaultLogger := NewDefaultLogger(logPath)
    NewCliLogger(defaultLogger)
    CliLogInfo("----i am an info----")
    assert.True(t, true)
}

func TestCliLogWarning(t *testing.T) {
    CliLogWarning("----i am a warning----")
    assert.True(t, true)
}

func TestCliLogError(t *testing.T) {
    CliLogError("----i am an error----")
    assert.True(t, true)
}

func TestCliLogErrorAndErrorln(t *testing.T) {
    CliLogErrorAndErrorln("----i am an error----")
    assert.True(t, true)
}

func TestCliLogErrorAndPrintln(t *testing.T) {
    CliLogErrorAndPrintln("----i am an error----")
    assert.True(t, true)
}

func TestRemoveUnnecessaryFile(t *testing.T) {
    homePath, err := GetHomePath()
    assert.Nil(t, err)
    logPath := filepath.Join(homePath, ".hcloud", "log")
    RemovePath(logPath)
    err = MakeDirIfNotExist(logPath)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    fileNames := []string{filepath.Join(logPath, CliLogFileName), filepath.Join(logPath, CliLogFileName+".1"), filepath.Join(logPath, CliLogFileName+".2"), filepath.Join(logPath, CliLogFileName+".3")}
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
    SetCLIWorkMode([]string{"hcloud", "HWCloudCliTest", "AddResource", "--debug"})
    assert.True(t, DebugMode)
    DebugMode = false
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
        err = os.Remove(curDir)
        if err != nil {
            return
        }
    }
}

func TestSetCliAbsPath(t *testing.T) {
    result := SetCliAbsPath()
    assert.Nil(t, result)
}
