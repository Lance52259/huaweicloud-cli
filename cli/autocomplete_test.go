// Copyright (c) Huawei Technologies Co., Ltd. 2020-2020. All rights reserved.
package cli

import (
    "fmt"
    "github.com/stretchr/testify/assert"
    "hwcloudcli/config"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "os"
    "path/filepath"
    "runtime"
    "strconv"
    "testing"
    "time"
)

func TestParseCompletion(t *testing.T) {
    complete := ParseCompletion("hcloud --help css ShowPolicy ", "29")
    completion := &Complete{
        compPoint: 0,
        compLine:  "hcloud --help css ShowPolicy ",
        Args: []string{"css",
            "ShowPolicy",
            "",},
        CurrentArgs: "",
        Parameter:   []string{"--help"},
    }

    pointInt, err := strconv.Atoi("29")
    assert.Nil(t, err)

    completion.compPoint = pointInt
    assert.Equal(t, completion, complete)
}

func TestAutoCompletion(t *testing.T) {
    InnerRequestFlag = true
    meta.SetDefaultPath()
    complete := ParseCompletion("hcloud --help ", "14")
    AutoCompletion(complete)
    complete = ParseCompletion("hcloud -- ", "10")
    AutoCompletion(complete)
    complete = ParseCompletion("hcloud --help css ShowPolicy ", "29")
    AutoCompletion(complete)
    complete = ParseCompletion("hcloud HWCloudCliTest Add ", "26")
    AutoCompletion(complete)
    assert.True(t, true)
    TimeoutMap[config.ReadTimeout] = config.DefaultReadTimeout * time.Second
    TimeoutMap[config.ConnectTimeout] = config.DefaultConnectTimeout * time.Second
}

func TestParseLineForAutoCompletion(t *testing.T) {
    line1 := "hcloud css ShowPolicy "
    point1 := 22
    result1 := parseLineForAutoCompletion(line1, point1)

    expectResult1 := []string{
        "hcloud",
        "css",
        "ShowPolicy",
        "",
    }
    assert.Equal(t, expectResult1, result1)

    line2 := "hcloud    configure set "
    point2 := 24
    result2 := parseLineForAutoCompletion(line2, point2)

    expectResult2 := []string{
        "hcloud",
        "configure",
        "set",
        "",
    }
    assert.Equal(t, expectResult2, result2)

}

func TestRemoveQuote(t *testing.T) {
    args := []string{
        "\"hcloud\"",
        "\"iam\"",
        "\"UpdateDomain\"LoginPolicy\"",
    }

    paramArgs := []string{
        "--region=\"cn-north-7\"",
        "--test=\"cn-north-7\"",
    }

    args, paramArgs = removeQuote(args, paramArgs)
    expectArgs := []string{
        "hcloud",
        "iam",
        "UpdateDomainLoginPolicy",
    }
    expectParamArgs := []string{
        "--region=cn-north-7",
        "--test=\"cn-north-7\"",
    }

    assert.Equal(t, expectArgs, args)
    assert.Equal(t, expectParamArgs, paramArgs)

    args = []string{
        "'hcloud",
        "'iam'",
        "'UpdateDomain\"LoginPolicy\"",
    }

    paramArgs = []string{
        "--region='cn-north-7'",
        "--test='cn-north-7'",
    }

    args, paramArgs = removeQuote(args, paramArgs)

    expectParamArgs = []string{
        "--region=cn-north-7",
        "--test='cn-north-7'",
    }

    assert.Equal(t, expectArgs, args)
    assert.Equal(t, expectParamArgs, paramArgs)
}

func TestGetServiceParam(t *testing.T) {
    InnerRequestFlag = true
    meta.SetDefaultPath()
    args := []string{
        "HWCloudCliTest",
        "AddResource",
        "--help",
    }
    param := []string{
        "--region=br-iaas-odin1",
    }
    _, err := getServiceParam(args, param)
    assert.Nil(t, err)
}

func TestGetConfigureParam(t *testing.T) {
    argSet := []string{configureOperate, config.SetOperation}
    setResult := getConfigureParam(argSet)
    assert.Equal(t, configureSetParam, setResult)

    argList := []string{configureOperate, config.ListOperation}
    listResult := getConfigureParam(argList)
    assert.Equal(t, configureListParam, listResult)

    argShow := []string{configureOperate, config.ShowOperation}
    showResult := getConfigureParam(argShow)
    assert.Equal(t, configureShowParam, showResult)

    argDelete := []string{configureOperate, config.DeleteOperation}
    deleteResult := getConfigureParam(argDelete)
    assert.Equal(t, configureDeleteParam, deleteResult)

    argDefault := []string{configureOperate, config.DefaultProfile}
    defaultResult := getConfigureParam(argDefault)

    var expected []string
    assert.Equal(t, expected, defaultResult)
}

func TestPrintfWithFormat(t *testing.T) {
    w := os.Stdout
    expectResult := []string{
        "hcloud",
        "css",
        "ShowPolicy",
        "",
    }

    args := []string{
        "hcloud",
        "css",
        "ShowPolicy",
        "",
    }
    _, _ = PrintfWithFormat(w, "%s\n", args)
    assert.Equal(t, expectResult, args)
}

func TestGetSystemParam(t *testing.T) {
    args1 := []string{
        configureOperate,
        config.SetOperation,
        util.NullString,
    }
    serviceName := args1[0]
    currentArgs := util.NullString
    expectResult := configureSetParam
    param1 := getSystemParam(args1, currentArgs, serviceName)
    assert.Equal(t, expectResult, param1)

    args2 := []string{
        configureOperate,
        config.SetOperation,
    }
    serviceName = args2[0]
    currentArgs = config.ParamOnePrefix
    param2 := getSystemParam(args2, currentArgs, serviceName)
    assert.Equal(t, expectResult, param2)

    args3 := []string{
        metaOperate,
        util.NullString,
    }
    serviceName = args3[0]
    currentArgs = util.NullString
    expectResult = meta.MetaOption
    param3 := getSystemParam(args3, currentArgs, serviceName)
    assert.Equal(t, expectResult, param3)

    args4 := []string{
        autoCompleteOperate,
        util.NullString,
    }
    serviceName = args4[0]
    currentArgs = util.NullString
    expectResult = autoCompleteParam
    param4 := getSystemParam(args4, currentArgs, serviceName)
    assert.Equal(t, expectResult, param4)
}

func TestAddDefaultParam(t *testing.T) {
    params := []string{
        paramHelp,
    }
    params = addDefaultParam(params)

    expectResult := []string{
        paramHelp,
        paramRegion,
    }

    assert.Equal(t, expectResult, params)
}

func TestCmd(t *testing.T) {
    var bashShell bashInstaller
    assert.Equal(t, bashShell.cmd("testA", "testB"), "complete -C testB testA")
}

func TestInstallCompletion(t *testing.T) {
    var bashShell bashInstaller

    err := createFile("testBash.txt", "hcloud")
    if err == nil {
        bashShell.shellPath = "testBash.txt"
        err = bashShell.InstallCompletion("testA", "testB")
        assert.Nil(t, err)

        err = bashShell.InstallCompletion("testA", "testB")
        assert.EqualError(t, err, util.GetMessage(util.MSG_COMMAND_AUTO_COMPLETE_SETTED_ERROR, config.Language))

        _ = os.Remove("testBash.txt")
    }

}

func TestUninstallCompletion(t *testing.T) {
    var bashShell bashInstaller

    err := createFile("bashTest.txt", "hcloud")
    if err == nil {
        bashShell.shellPath = "bashTest.txt"
        err = bashShell.InstallCompletion("test1", "test2")
        assert.Nil(t, err)

        err = bashShell.UninstallCompletion("test2", "test1")
        assert.EqualError(t, err, util.GetMessage(util.MSG_COMMAND_AUTO_COMPLETE_UNSET_ERROR, config.Language))

        err = bashShell.UninstallCompletion("test1", "test2")
        assert.Nil(t, err)

        _ = os.Remove("bashTest.txt")
    }

}

func TestOpenAutoComplete(t *testing.T) {
    openAutoComplete()
    closeAutoComplete()
    assert.True(t, true)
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
        homePath, err := util.GetHomePath()
        assert.Nil(t, err)
        path := filepath.Join(homePath, ".bashrc")
        err = createFile(path, "test")
        if err == nil {
            path = checkFilePath(".bashrc")
            assert.Equal(t, filepath.Join(homePath, ".bashrc"), path)
            inFile := lineInFile(path, "test")
            assert.Equal(t, true, inFile)
            bashShells = getCompleteBash()
            assert.Len(t, bashShells, 1)
            err = os.Remove(path)
            assert.Nil(t, err)
        }
    }
}

func TestAppendContentToFile(t *testing.T) {
    homePath, err := util.GetHomePath()
    assert.Nil(t, err)
    path := filepath.Join(homePath, "test1.txt")
    err = createFile(path, "hcloud")
    if err == nil {
        err = appendContentToFile(path, "\nhcloud")
        assert.Nil(t, err)
        _ = os.Remove(path)
    }

}

func TestRemoveContentFromFile(t *testing.T) {
    homePath, err := util.GetHomePath()
    assert.Nil(t, err)
    path := filepath.Join(homePath, "test2.txt")
    err = createFile(path, "hcloud")
    if err == nil {
        err = removeContentFromFile(path, "hcloud")
        assert.Nil(t, err)
        _ = os.Remove(path)
    }
}

func TestCopyFile(t *testing.T) {
    homePath, err := util.GetHomePath()
    assert.Nil(t, err)
    path := filepath.Join(homePath, "test3.txt")
    err = createFile(path, "hcloud")
    if err == nil {
        path2 := filepath.Join(homePath, "test4.txt")
        err = createFile(path2, "hcloud")
        if err == nil {
            err = copyFile(path, path2)
            assert.Nil(t, err)
            _ = os.Remove(path2)
        }
        _ = os.Remove(path)

    }

}

func TestSpliceApiNameAndVersion(t *testing.T) {
    version := spliceApiNameAndVersion("aa", "bb")
    assert.Equal(t, "aa/bb", version)
    version = spliceApiNameAndVersion("aa", util.NullString)
    assert.Equal(t, "aa", version)
}
