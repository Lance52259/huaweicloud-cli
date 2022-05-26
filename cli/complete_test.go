// Copyright (c) Huawei Technologies Co., Ltd. 2021-2022. All rights reserved.
package cli

import (
    "fmt"
    "github.com/stretchr/testify/assert"
    "hwcloudcli/config"
    "hwcloudcli/util"
    "io/ioutil"
    "path/filepath"
    "runtime"
    "testing"
)

func TestOpenAutoComplete(t *testing.T) {
    openAutoComplete()
    closeAutoComplete()
    assert.True(t, true)
}

func TestInstallCompletion(t *testing.T) {
    var bashShell bashInstaller
    err := createFile("testBash.txt", util.CliShortName)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    bashShell.shellPath = "testBash.txt"
    err = bashShell.InstallCompletion("testA", "testB")
    assert.Nil(t, err)
    if err != nil {
        return
    }
    err = bashShell.InstallCompletion("testA", "testB")
    assert.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessage(util.MSG_COMMAND_AUTO_COMPLETE_SETTED_ERROR)))

    langTemp := util.Language
    util.Language = util.LangEn
    err = bashShell.InstallCompletion("testA", "testB")
    assert.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessage(util.MSG_COMMAND_AUTO_COMPLETE_SETTED_ERROR)))

    util.Language = langTemp
    util.RemovePath("testBash.txt")

}

func TestUninstallCompletion(t *testing.T) {
    var bashShell bashInstaller

    err := createFile("bashTest.txt", util.CliShortName)
    assert.Nil(t, err)
    if err == nil {
        bashShell.shellPath = "bashTest.txt"
        err = bashShell.InstallCompletion("test1", "test2")
        assert.Nil(t, err)

        err = bashShell.UninstallCompletion("test2", "test1")
        assert.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_COMMAND_AUTO_COMPLETE_UNSET_ERROR, util.CliShortName)))

        langTemp := util.Language
        util.Language = util.LangEn
        err = bashShell.UninstallCompletion("test2", "test1")
        assert.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_COMMAND_AUTO_COMPLETE_UNSET_ERROR, util.CliShortName)))
        util.Language = langTemp

        err = bashShell.UninstallCompletion("test1", "test2")
        assert.Nil(t, err)

        util.RemovePath("bashTest.txt")
    }
}

func TestCmd(t *testing.T) {
    var bashShell bashInstaller
    assert.Equal(t, "complete -C testB testA", bashShell.cmd("testA", "testB"))
}

func TestGetCliPath(t *testing.T) {
    cliPath, err := getCliPath()
    assert.Nil(t, err)
    assert.NotNil(t, cliPath)
}

func TestGetCompleteBash(t *testing.T) {
    bashShells, err := getCompleteBash()
    assert.Nil(t, err)
    if err != nil {
        return
    }
    if runtime.GOOS != "windows" {
        assert.NotNil(t, bashShells)
    } else {
        homePath, err := util.GetHomePath()
        assert.Nil(t, err)
        path := filepath.Join(homePath, ".bashrc")
        err = createFile(path, "test")
        assert.Nil(t, err)
        if err == nil {
            path = checkFilePath(homePath, ".bashrc")
            assert.Equal(t, filepath.Join(homePath, ".bashrc"), path)
            inFile := lineInFile(path, "test")
            assert.True(t, inFile)
            bashShells, err = getCompleteBash()
            assert.Nil(t, err)
            if err != nil {
                return
            }
            assert.Len(t, bashShells, 1)
            util.RemovePath(path)
        }
    }
}

func TestAppendContentToFile(t *testing.T) {
    homePath, err := util.GetHomePath()
    assert.Nil(t, err)
    path := filepath.Join(homePath, "test1.txt")
    err = createFile(path, "test1")
    assert.Nil(t, err)
    if err != nil {
        return
    }
    err = appendContentToFile(path, "test1")
    assert.Nil(t, err)
    result, err := ioutil.ReadFile(path)
    assert.Nil(t, err)
    if err != nil {
        util.RemovePath(path)
    }
    assert.Equal(t, "test1\n\ntest1\n", string(result))
    util.RemovePath(path)
}

func TestRemoveContentFromFile(t *testing.T) {
    homePath, err := util.GetHomePath()
    assert.Nil(t, err)
    path := filepath.Join(homePath, "test2.txt")
    err = createFile(path, "test2")
    assert.Nil(t, err)
    if err != nil {
        return
    }
    err = removeContentFromFile(path, "test2")
    assert.Nil(t, err)
    result, err := ioutil.ReadFile(path)
    assert.Nil(t, err)
    if err != nil {
        util.RemovePath(path)
    }
    assert.Equal(t, util.NullString, string(result))
    util.RemovePath(path)
}

func TestAutoCompleteOperationHelp(t *testing.T) {
    write.Reset()
    autoCompleteOperationHelp(config.On, write)
    assert.Contains(t, write.String(), "开启自动补全功能")
    assert.Contains(t, write.String(), util.CliShortName+" auto-complete on")

    write.Reset()
    autoCompleteOperationHelp(config.Off, write)
    assert.Contains(t, write.String(), "关闭自动补全功能")
    assert.Contains(t, write.String(), util.CliShortName+" auto-complete off")
}

func TestAutoCompleteHelp(t *testing.T) {
    write.Reset()
    autoCompleteHelp(write)
    assert.Contains(t, write.String(), "Description:\n  开启和关闭自动补全")
    assert.Contains(t, write.String(), "Usage:\n  hcloud auto-complete <operation>")
    if !util.IsWindows() {
        assert.Contains(t, write.String(), "Available Operations:\n  on\n  off\n")
    }
}
