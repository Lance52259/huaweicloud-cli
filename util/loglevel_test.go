package util

import (
	"github.com/stretchr/testify/assert"
	"os"
	"runtime"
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

	inputStr := "--access-key=1234"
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

func TestGetCliNameAndHome(t *testing.T){
	if runtime.GOOS == "windows" {
		cliName,cliHome :=GetCliNameAndHome("D:\\code\\hwcloudcli\\hcloud.exe")
		assert.Equal(t,"D:\\code\\hwcloudcli\\",cliHome)
		assert.Equal(t,"hcloud.exe",cliName)

		cliName,cliHome = GetCliNameAndHome("D:\\code\\hcloud\\hwcloudcli\\hcloud.exe")
		assert.Equal(t,"D:\\code\\hcloud\\hwcloudcli\\",cliHome)
		assert.Equal(t,"hcloud.exe",cliName)

		cliName,cliHome = GetCliNameAndHome("hcloud.exe")
		assert.Equal(t,"",cliHome)
		assert.Equal(t,"hcloud.exe",cliName)
	}else{
		cliName,cliHome :=GetCliNameAndHome("/home/abc/xxx/hcloud")
		assert.Equal(t,"/home/abc/xxx/",cliHome)
		assert.Equal(t,"hcloud",cliName)

		cliName,cliHome = GetCliNameAndHome("/home/abc/hcloud/xxx/hcloud")
		assert.Equal(t,"/home/abc/hcloud/xxx/",cliHome)
		assert.Equal(t,"hcloud",cliName)

		cliName,cliHome = GetCliNameAndHome("./hcloud")
		assert.Equal(t,"./",cliHome)
		assert.Equal(t,"hcloud",cliName)
	}




}
