package cli

import (
    "github.com/stretchr/testify/assert"
    "hwcloudcli/util"
    "os"
    "testing"
)

func TestIsSingleSystemCommand(t *testing.T) {
    isSingleSystemCmd := IsSingleSystemCommand("version")
    assert.Equal(t, true, isSingleSystemCmd)

    isSingleSystemCmd = IsSingleSystemCommand("configure")
    assert.Equal(t, false, isSingleSystemCmd)

    isSingleSystemCmd = IsSingleSystemCommand("ecs")
    assert.Equal(t, false, isSingleSystemCmd)
}

func TestIsMultiLevelSystemCommand(t *testing.T) {
    isMultilSystemCmd := IsMultiLevelSystemCommand("version")
    assert.Equal(t, false, isMultilSystemCmd)

    isMultilSystemCmd = IsMultiLevelSystemCommand("configure")
    assert.Equal(t, true, isMultilSystemCmd)

    isMultilSystemCmd = IsMultiLevelSystemCommand("ecs")
    assert.Equal(t, false, isMultilSystemCmd)

    isMultilSystemCmd = IsMultiLevelSystemCommand("auto-complete")
    assert.Equal(t, true, isMultilSystemCmd)
}

func TestPreCheckInput(t *testing.T) {
    input := []string{"hcloud"}
    result := PreCheckInput(input)
    assert.Equal(t, false, result)

    input = []string{"hcloud", "--help"}
    result = PreCheckInput(input)
    assert.Equal(t, false, result)

    input = []string{"hcloud", "--xxx", "--region"}
    result = PreCheckInput(input)
    assert.Equal(t, false, result)

    input = []string{"hcloud", "ecs", "ListServersDetails", "--offset=1"}
    result = PreCheckInput(input)
    assert.Equal(t, true, result)
}

func TestGetHistoryCommand(t *testing.T) {
    cmd := []string{"hcloud", "history", "--help"}
    GetHistoryCommand(cmd)

    cmd = []string{"hcloud", "history", "show"}
    GetHistoryCommand(cmd)

    // log file not exist
    historyCmdPath := util.GetLogPath() + util.HistoryLogFile
    _ = os.Rename(historyCmdPath, historyCmdPath+".bak")
    cmd = []string{"hcloud", "history"}
    GetHistoryCommand(cmd)

    // the count of log record is less than RECORD_COUNT
    commandStr := []string{"hcloud", "update"}
    err := util.RecordCommand(commandStr, "success")
    assert.Nil(t, err)
    cmd = []string{"hcloud", "history"}
    GetHistoryCommand(cmd)

    // the count of log record is equal to RECORD_COUNT
    for index := 0; index < RECORD_COUNT-1; index++ {
        err = util.RecordCommand(commandStr, "success")
        assert.Nil(t, err)
    }
    cmd = []string{"hcloud", "history"}
    GetHistoryCommand(cmd)

    // the count of log record is more than RECORD_COUNT
    err = util.RecordCommand(commandStr, "success")
    assert.Nil(t, err)
    GetHistoryCommand(commandStr)

    _ = os.Remove(historyCmdPath)
    _ = os.Rename(historyCmdPath+".bak", historyCmdPath)
}

func TestPreCheckTableParam(t *testing.T) {
    commandStr := []string{"OBS", "GetAllMyBucket", "--region=cn-north-7", "--output=table"}
    result := preCheckTableParam(commandStr)
    assert.Equal(t, false, result)

    commandStr = []string{"OBS", "GetAllMyBucket", "--region=cn-north-7", "--output_rows=ListAllMyBucketsResult.Buckets.Bucket[0].Name"}
    result = preCheckTableParam(commandStr)
    assert.Equal(t, false, result)

    commandStr = []string{"OBS", "GetAllMyBucket", "--region=cn-north-7", "--output_cols=Name,CreationDate,Location", "--output_rows=ListAllMyBucketsResult.Buckets.Bucket", "--output=json"}
    result = preCheckTableParam(commandStr)
    assert.Equal(t, false, result)

    commandStr = []string{"OBS", "GetAllMyBucket", "--region=cn-north-7", "--output=json", "--output_cols=ListAllMyBucketsResult.Buckets.Bucket[0].Name"}
    result = preCheckTableParam(commandStr)
    assert.Equal(t, false, result)

    commandStr = []string{"OBS", "GetAllMyBucket", "--region=cn-north-7", "--output_cols=Name,CreationDate,Location", "--output_rows=ListAllMyBucketsResult.Buckets.Bucket[0]", "--num=true"}
    result = preCheckTableParam(commandStr)
    assert.Equal(t, true, result)
}
