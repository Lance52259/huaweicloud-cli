// Copyright (c) 2026 Huawei Technologies Co., Ltd.
package common

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"

	"hwcloudcli/util"
)

func TestSetDefaultPath(t *testing.T) {
	err := SetCliNameAndDefaultPath()
	assert.Nil(t, err)
	assert.Contains(t, GetLogPath(), filepath.Join(util.Separator+util.CliShortName, "log"))
}

func TestSetDefaultNonRootPath(t *testing.T) {
	err := SetCliNameAndDefaultPath()
	assert.Nil(t, err)
	assert.Contains(t, GetLogPath(), filepath.Join(util.Separator+util.CliShortName, logPathName))
}
