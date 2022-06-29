// Copyright (c) Huawei Technologies Co., Ltd. 2020-2022. All rights reserved.
package util

import (
    "github.com/stretchr/testify/assert"
    "os"
    "testing"
)

func TestRemovePath(t *testing.T) {
    err := os.Mkdir(testPath, 0777)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    _, err = os.Stat(testPath)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    RemovePath(testPath)
    _, err = os.Stat(testPath)
    assert.NotNil(t, err)
    if err == nil {
        return
    }
    assert.True(t, os.IsNotExist(err))
}

func TestRenamePath(t *testing.T) {
    newTestPath := "newTest"
    err := os.Mkdir(testPath, 0777)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    _, err = os.Stat(testPath)
    assert.Nil(t, err)
    if err != nil {
        RemovePath(testPath)
        return
    }
    _, err = os.Stat(newTestPath)
    assert.NotNil(t, err)
    if err == nil {
        RemovePath(testPath)
        return
    }
    assert.True(t, os.IsNotExist(err))
    RenamePath(testPath, newTestPath)
    _, err = os.Stat(testPath)
    assert.NotNil(t, err)
    if err == nil {
        RemovePath(testPath)
        return
    }
    assert.True(t, os.IsNotExist(err))
    _, err = os.Stat(newTestPath)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    RemovePath(newTestPath)
}
