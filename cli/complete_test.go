package cli

import (
    "fmt"
    "github.com/stretchr/testify/assert"
    "hwcloudcli/config"
    "hwcloudcli/util"
    "os"
    "path/filepath"
    "runtime"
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

func createFile(name string, content string) error {
    f, err := os.Create(name)
    if err != nil {
        return err
    }
    defer f.Close()
    _, err = f.WriteString(fmt.Sprintf("%s\n", content))
    return err
}

func TestGetCliPath(t *testing.T) {
    cliPath, err := getCliPath()
    assert.Nil(t, err)
    assert.NotNil(t, cliPath)
}

func TestGetCompleteBash(t *testing.T) {
    bashShells := getCompleteBash()
    if runtime.GOOS != "windows" {
        assert.NotNil(t, bashShells)
    } else {
        path := filepath.Join(util.GetHomePath(), ".bashrc")
        err := createFile(path, "test")
        assert.Nil(t, err)
        path = checkFilePath(".bashrc")
        assert.Equal(t, filepath.Join(util.GetHomePath(), ".bashrc"), path)
        inFile := lineInFile(path, "test")
        assert.Equal(t, true, inFile)
        bashShells = getCompleteBash()
        assert.Len(t, bashShells, 1)
        err = os.Remove(path)
        assert.Nil(t, err)
    }
}

func TestAppendContentToFile(t *testing.T) {
    path := filepath.Join(util.GetHomePath(), "test1.txt")
    err := createFile(path, "hcloud")
    assert.Nil(t, err)

    err = appendContentToFile(path, "\nhcloud")
    assert.Nil(t, err)
    os.Remove(path)
}

func TestRemoveContentFromFile(t *testing.T) {
    path := filepath.Join(util.GetHomePath(), "test2.txt")
    err := createFile(path, "hcloud")
    assert.Nil(t, err)

    err = removeContentFromFile(path, "hcloud")
    assert.Nil(t, err)
    os.Remove(path)
}

func TestCopyFile(t *testing.T) {
    path := filepath.Join(util.GetHomePath(), "test3.txt")
    err := createFile(path, "hcloud")
    assert.Nil(t, err)

    path2 := filepath.Join(util.GetHomePath(), "test4.txt")
    err = createFile(path2, "hcloud")
    assert.Nil(t, err)

    err = copyFile(path, path2)
    assert.Nil(t, err)

    os.Remove(path)
    os.Remove(path2)
}
