package cli

import (
    "github.com/stretchr/testify/assert"
    "hwcloudcli/util"
    "os"
    "testing"
)

func TestIsSingleSystemCommand(t *testing.T) {
    isSingleSystemCmd := IsSingleSystemCommand(versionOperate)
    assert.True(t, isSingleSystemCmd)

    isSingleSystemCmd = IsSingleSystemCommand(configureOperate)
    assert.False(t, isSingleSystemCmd)

    isSingleSystemCmd = IsSingleSystemCommand("ecs")
    assert.False(t, isSingleSystemCmd)
}

func TestIsMultiLevelSystemCommand(t *testing.T) {
    isMultiSystemCmd := IsMultiLevelSystemCommand(versionOperate)
    assert.False(t, isMultiSystemCmd)

    isMultiSystemCmd = IsMultiLevelSystemCommand(configureOperate)
    assert.True(t, isMultiSystemCmd)

    isMultiSystemCmd = IsMultiLevelSystemCommand("ecs")
    assert.False(t, isMultiSystemCmd)

    isMultiSystemCmd = IsMultiLevelSystemCommand(autoCompleteOperate)
    assert.True(t, isMultiSystemCmd)
}

func TestPreCheckInput(t *testing.T) {
    input := []string{hCloud}
    result := PreCheckInput(input)
    assert.False(t, result)

    input = []string{"hcloud", "--help"}
    result = PreCheckInput(input)
    assert.False(t, result)

    input = []string{"hcloud", "--xxx", "--region"}
    result = PreCheckInput(input)
    assert.True(t, result)

    input = []string{"hcloud", "ecs", "ListServersDetails", "--offset=1"}
    result = PreCheckInput(input)
    assert.True(t, result)
}

func TestGetHistoryCommand(t *testing.T) {
    cmd := []string{"hcloud", "history", "--help"}
    GetHistoryCommand(cmd)

    cmd = []string{"hcloud", "history", "show"}
    GetHistoryCommand(cmd)

    // log file not exist
    logPath, err := util.GetLogPath()
    if err == nil {
        historyCmdPath := logPath + util.HistoryLogFile
        _ = os.Rename(historyCmdPath, historyCmdPath+".bak")
        cmd = []string{"hcloud", "history"}
        GetHistoryCommand(cmd)

        // the count of log record is less than recordCount
        commandStr := []string{"hcloud", "update"}
        err = util.RecordCommand(commandStr, "success")
        assert.Nil(t, err)
        cmd = []string{"hcloud", "history"}
        GetHistoryCommand(cmd)

        // the count of log record is equal to recordCount
        for index := 0; index < recordCount-1; index++ {
            err = util.RecordCommand(commandStr, "success")
            assert.Nil(t, err)
        }
        cmd = []string{"hcloud", "history"}
        GetHistoryCommand(cmd)

        // the count of log record is more than recordCount
        err = util.RecordCommand(commandStr, "success")
        assert.Nil(t, err)
        GetHistoryCommand(commandStr)

        _ = os.Remove(historyCmdPath)
        _ = os.Rename(historyCmdPath+".bak", historyCmdPath)
    }
}

func TestPreCheckTableParam(t *testing.T) {
    commandStr := []string{"OBS", "GetAllMyBucket", "--output-rows=ListAllMyBucketsResult.Buckets.Bucket[0].Name"}
    result := preCheckTableParam(commandStr)
    assert.True(t, result)

    commandStr = []string{"OBS", "GetAllMyBucket", "--output-cols=Name,CreationDate,Location", "--output-rows=ListAllMyBucketsResult.Buckets.Bucket", "--output=json"}
    result = preCheckTableParam(commandStr)
    assert.False(t, result)

    commandStr = []string{"OBS", "GetAllMyBucket", "--output=json", "--output-cols=ListAllMyBucketsResult.Buckets.Bucket[0].Name"}
    result = preCheckTableParam(commandStr)
    assert.False(t, result)

    commandStr = []string{"OBS", "GetAllMyBucket", "--output-cols=Name,CreationDate,Location"}
    result = preCheckTableParam(commandStr)
    assert.True(t, result)
}
