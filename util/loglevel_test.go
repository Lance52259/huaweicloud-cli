package util

import (
    "github.com/stretchr/testify/assert"
    "os"
    "testing"
)

func TestCLIDebug(t *testing.T) {

    SetCLIWorkMode([]string{"hcloud", "vpc", "list", "--debug"})
    assert.Equal(t, true, debugMode)
    CLIDebug("print debug info")
    debugMode = false
}

func TestMakeDirIfNotExist(t *testing.T) {

    curDir := "TestMKDir"
    _, err := os.Stat(curDir);
    assert.Equal(t, true, os.IsNotExist(err))

    MakeDirIfNotExist(curDir)

    _, err = os.Stat(curDir);
    assert.Equal(t, false, os.IsNotExist(err))
    _ = os.Remove(curDir)
}

func TestSensitiveWordsAnonymization(t *testing.T) {

    inputStr := "--access-key=TESTACCESSKEYIDNUM01"
    resultStr := sensitiveWordsAnonymization(inputStr)
    assert.Equal(t, "access-key=****", resultStr)

    inputStr = "--name=tom"
    resultStr = sensitiveWordsAnonymization(inputStr)
    assert.Equal(t, "--name=tom", resultStr)

}

func TestRecordCommand(t *testing.T) {

    historyPath := GetLogPath() + HistoryLogFile
    commandStr := []string{"hcloud", "history"}
    err := RecordCommand(commandStr, "success")
    assert.Nil(t, err)
    _ = os.Remove(historyPath)
}
