// Copyright (c) 2026 Huawei Technologies Co., Ltd.
package util

import (
	"fmt"
	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/assert"
	"os"
	"path/filepath"
	"testing"
)

var logPath string
var logFileName string
var logFileForTest string

func TestMain(m *testing.M) {
	tempDir, err := os.MkdirTemp("", "hcloud-test-*")
	if err != nil {
		panic(err)
	}
	defer func() {
		if err := os.RemoveAll(tempDir); err != nil {
			fmt.Fprintf(os.Stderr, "cleanup temp dir failed: %v\n", err)
		}
	}()
	logPath = tempDir
	logFileName = CliShortName + CliLogFileSuffix
	logFileForTest = filepath.Join(logPath, logFileName)
	setInfoLevelLogForTest()
	_ = m.Run()
}

func TestNewDefaultLogger(t *testing.T) {
	result := NewDefaultLogger(logPath)
	assert.Equal(t, logPath, result.Path)
	assert.Equal(t, int64(20), result.MaxFileSize)
	assert.Equal(t, DefaultFileNumValue, result.MaxFileNum)
	assert.Equal(t, logrus.ErrorLevel, result.LogLevel)
	assert.Equal(t, 0, result.LogRetentionPeriod)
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
	assert.NotNil(t, err)
	assert.True(t, os.IsNotExist(err))
	setInfoLevelLogForTest()
	CliLogInfo("----i am an info----")
	file, err := os.ReadFile(logFileForTest)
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
	assert.NotNil(t, err)
	assert.True(t, os.IsNotExist(err))
	setInfoLevelLogForTest()
	CliLogWarning("----i am a warning----")
	file, err := os.ReadFile(logFileForTest)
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
	file, err := os.ReadFile(logFileForTest)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Contains(t, string(file), "ERROR [][] - ----i am an error----")
	RemovePath(logFileForTest)
}

func TestCliLogErrorAndPrintln(t *testing.T) {
	RemovePath(logFileForTest)
	CliLogErrorAndPrintln(write, "----i am an error----")
	assert.Contains(t, write.String(), "----i am an error----")
	write.Reset()
	file, err := os.ReadFile(logFileForTest)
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
	file, err := os.ReadFile(logFileForTest)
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
	fileNames := []string{filepath.Join(logPath, logFileName), filepath.Join(logPath, CliShortName+".1"+CliLogFileSuffix),
		filepath.Join(logPath, CliShortName+".2"+CliLogFileSuffix), filepath.Join(logPath, CliShortName+".3"+CliLogFileSuffix)}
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
	defaultLogger.MaxFileNum = 0
	defaultLogger.removeUnnecessaryFile()
	expected := []string{CliShortName + ".1" + CliLogFileSuffix, CliShortName + ".2" + CliLogFileSuffix, CliShortName + ".3" + CliLogFileSuffix, logFileName}
	assert.Equal(t, expected, readFileNamesForTest())

	defaultLogger.MaxFileNum = 5
	defaultLogger.LogRetentionPeriod = 1
	defaultLogger.removeUnnecessaryFile()
	assert.Equal(t, expected, readFileNamesForTest())

	defaultLogger.MaxFileNum = 2
	defaultLogger.MaxFileSize = 20
	NewCliLogger(defaultLogger)
	defaultLogger.removeUnnecessaryFile()
	expected = []string{CliShortName + ".2" + CliLogFileSuffix, CliShortName + ".3" + CliLogFileSuffix, logFileName}
	assert.Equal(t, expected, readFileNamesForTest())
	RemovePath(logPath)
}

func readFileNamesForTest() []string {
	var logFileName []string
	logFiles, err := os.ReadDir(logPath)
	if err != nil {
		return logFileName
	}
	for _, logFile := range logFiles {
		logFileName = append(logFileName, logFile.Name())
	}
	return logFileName
}

func TestSetCLIWorkMode(t *testing.T) {
	DebugMode = false
	SetCLIWorkMode([]string{CliShortName, "HWCloudCliTest", "AddResource", ParamPrefix + Debug})
	assert.True(t, DebugMode)
	DebugMode = false
	DryRunMode = false
	SetCLIWorkMode([]string{CliShortName, "HWCloudCliTest", "AddResource", ParamPrefix + DryRun})
	assert.True(t, DryRunMode)
	DryRunMode = false
	IsMutual = false
	SetCLIWorkMode([]string{CliShortName, "HWCloudCliTest", "AddResource", ParamYes})
	assert.True(t, IsMutual)
	IsMutual = false
	SetCLIWorkMode([]string{CliShortName, "HWCloudCliTest", "CreateDbUser", "-Y", "--DEBUG", "--DRYRUN", "--test=value"})
	assert.True(t, DryRunMode)
	assert.True(t, DebugMode)
	assert.True(t, IsMutual)
	DebugMode = false
	DryRunMode = false
	IsMutual = false
}

func TestSetLevel(t *testing.T) {
	defaultLogger := NewDefaultLogger(logPath)
	defaultLogger.SetLevel(4)
	assert.Equal(t, logrus.InfoLevel, defaultLogger.LogLevel)
}
