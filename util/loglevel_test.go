package util

import (
    "github.com/stretchr/testify/assert"
    "os"
    "testing"
)

func TestSetCLIWorkMode(t *testing.T) {
    DebugMode = false
    SetCLIWorkMode([]string{"hcloud", "vpc", "list", "--debug"})
    assert.True(t, DebugMode)
    DebugMode = false
}

func TestMakeDirIfNotExist(t *testing.T) {

    curDir := "TestMKDir"
    _, err := os.Stat(curDir);
    assert.True(t, os.IsNotExist(err))

    MakeDirIfNotExist(curDir)

    _, err = os.Stat(curDir);
    assert.False(t, os.IsNotExist(err))
    _ = os.Remove(curDir)
}

func TestIsContainSensitiveWords(t *testing.T) {
    result := isContainSensitiveWords("access-key")
    assert.True(t, result)
    result = isContainSensitiveWords("access-keytest")
    assert.True(t, result)
    result = isContainSensitiveWords("testaccess-keytest")
    assert.True(t, result)
    result = isContainSensitiveWords("test")
    assert.False(t, result)
}

func TestSensitiveWordsAnonymization(t *testing.T) {

    inputStr := "--access-key=TESTACCESSKEYIDNUM01"
    resultStr := sensitiveWordsAnonymization(inputStr)
    assert.Equal(t, "access-key=****", resultStr)

    inputStr = "--name=tom"
    resultStr = sensitiveWordsAnonymization(inputStr)
    assert.Equal(t, "--name=tom", resultStr)

}

func TestIsLogFull(t *testing.T) {

    historyPath := GetLogPath() + HistoryLogFile
    commandStr := []string{"hcloud", "history"}
    err := RecordCommand(commandStr, "success")
    assert.Nil(t, err)
    result := IsLogFull()
    assert.False(t, result)
    _ = os.Remove(historyPath)
}

func TestRecordCommand(t *testing.T) {

    historyPath := GetLogPath() + HistoryLogFile
    commandStr := []string{"hcloud", "history"}
    err := RecordCommand(commandStr, "success")
    assert.Nil(t, err)
    _ = os.Remove(historyPath)
}

func TestIsDebug(t *testing.T) {
    DebugMode = true
    result := IsDebug()
    assert.True(t, result)
    DebugMode = false
    result = IsDebug()
    assert.False(t, result)
}

func TestCLIDebug(t *testing.T) {
    DebugMode = true
    CLIDebug("print debug info")
    DebugMode = false
    assert.True(t, true)
}
