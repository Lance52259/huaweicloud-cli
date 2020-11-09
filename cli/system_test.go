// Copyright (c) Huawei Technologies Co., Ltd. 2020-2020. All rights reserved.
package cli

import (
    "github.com/stretchr/testify/assert"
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
