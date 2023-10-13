// Copyright (c) Huawei Technologies Co., Ltd. 2023-2023. All rights reserved.
package cli

import (
	"github.com/stretchr/testify/assert"
	"hwcloudcli/common"
	"hwcloudcli/util"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCompatible(t *testing.T) {
	logfile, err := os.OpenFile(filepath.Join(common.GetLogPath(), util.CliShortName+util.CliLogFileSuffix+".2"), os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0600)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	err = logfile.Close()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	Compatible()
	logFiles, err := os.ReadDir(common.GetLogPath())
	assert.Nil(t, err)
	if err != nil {
		return
	}
	for _, logFile := range logFiles {
		assert.True(t, strings.HasSuffix(logFile.Name(), util.CliLogFileSuffix))
	}
	util.RemovePath(filepath.Join(common.GetLogPath(), util.CliShortName+".2"+util.CliLogFileSuffix))
}
