package cli

import (
    "github.com/stretchr/testify/assert"
    "hwcloudcli/config"
    "hwcloudcli/util"
    "os"
    "testing"
)

func TestGetBashName(t *testing.T) {
    var bashShell bashInstaller
    assert.Equal(t, "bash", bashShell.GetBashName())
}

func TestCmd(t *testing.T) {
    var bashShell bashInstaller
    assert.Equal(t, bashShell.cmd("testA", "testB"), "complete -C testB testA")
}

func TestInstallCompletion(t *testing.T) {
    var bashShell bashInstaller

    err := createFile("testBash.txt", "hcloud")
    assert.Nil(t, err)

    bashShell.shellPath = "testBash.txt"
    err = bashShell.InstallCompletion("testA", "testB")
    assert.Nil(t, err)

    err = bashShell.InstallCompletion("testA", "testB")
    assert.EqualError(t, err, util.GetMessage(util.MSG_COMMAND_AUTO_COMPLETE_SETTED_ERROR, config.Language))

    err = os.Remove("testBash.txt")
    assert.Nil(t, err)
}

func TestUninstallCompletion(t *testing.T) {
    var bashShell bashInstaller

    err := createFile("bashTest.txt", "hcloud")
    assert.Nil(t, err)

    bashShell.shellPath = "bashTest.txt"
    err = bashShell.InstallCompletion("test1", "test2")
    assert.Nil(t, err)

    err = bashShell.UninstallCompletion("test2", "test1")
    assert.EqualError(t, err, util.GetMessage(util.MSG_COMMAND_AUTO_COMPLETE_UNSET_ERROR, config.Language))

    err = bashShell.UninstallCompletion("test1", "test2")
    assert.Nil(t, err)

    err = os.Remove("bashTest.txt")
    assert.Nil(t, err)
}

func TestOpenAutoComplete(t *testing.T) {
    singleCmd := make([]string, 0)
    openAutoComplete(singleCmd)

    closeAutoComplete(singleCmd)
}
