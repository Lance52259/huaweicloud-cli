package cli

import (
    "fmt"
    "github.com/stretchr/testify/assert"
    "hwcloudcli/util"
    "os"
    "path/filepath"
    "runtime"
    "testing"
)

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
    }

    path := filepath.Join(util.GetHomePath(), ".bashrc")
    err := createFile(path, "test")
    assert.Nil(t, err)
    path = checkFilePath(".bashrc")
    assert.Equal(t, filepath.Join(util.GetHomePath(), ".bashrc"), path)
    inFile := lineInFile(path, "test")
    assert.Equal(t, true, inFile)
    bashShells = getCompleteBash()
    if runtime.GOOS == "windows" {
        assert.Len(t, bashShells, 1)
        err = os.Remove(path)
    }else{
        err = removeContentFromFile(path, "test")
    }
    assert.Nil(t, err)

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
