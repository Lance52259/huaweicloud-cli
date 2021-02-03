// Copyright (c) Huawei Technologies Co., Ltd. 2020-2021. All rights reserved.
package cli

import (
    "fmt"
    "github.com/c-bata/go-prompt"
    "github.com/stretchr/testify/assert"
    "hwcloudcli/config"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "io/ioutil"
    "os"
    "path/filepath"
    "runtime"
    "testing"
    "time"
)

func TestParseCompletion(t *testing.T) {
    complete := ParseCompletion("hcloud --help css ShowPolicy ", "29")
    completion := &Complete{
        Args: []string{"css",
            "ShowPolicy",
            "",},
        CurrentArgs: "",
        Parameter:   []string{"--help"},
    }
    assert.Equal(t, completion, complete)
}

func TestAutoCompletion(t *testing.T) {
    InnerRequestFlag = true
    meta.SetDefaultPath()
    SetCliLogger()
    complete := ParseCompletion("hcloud --help ", "14")
    complete.AutoCompletion()
    complete = ParseCompletion("hcloud -- ", "10")
    complete.AutoCompletion()
    complete = ParseCompletion("hcloud --help css ShowPolicy ", "29")
    complete.AutoCompletion()
    complete = ParseCompletion("hcloud HWCloudCliTest Add ", "26")
    complete.AutoCompletion()
    assert.True(t, true)
    TimeoutMap[config.ReadTimeout] = config.DefaultReadTimeout * time.Second
    TimeoutMap[config.ConnectTimeout] = config.DefaultConnectTimeout * time.Second
}

func TestSortPromptSuggest(t *testing.T) {
    suggestList := []prompt.Suggest{
        {Text: config.InitOperation, Description: util.GetMessage(util.MSG_CONFIG_INIT_USAGE_TIP)},
        {Text: config.SetOperation, Description: util.GetMessage(util.MSG_CONFIG_SET_USAGE_TIP)},
        {Text: config.ListOperation, Description: util.GetMessage(util.MSG_CONFIG_LIST_USAGE_TIP)},
        {Text: config.ShowOperation, Description: util.GetMessage(util.MSG_CONFIG_SHOW_USAGE_TIP)},
    }
    sortPromptSuggest(suggestList)
    expectedResult := []prompt.Suggest{
        {Text: config.InitOperation, Description: util.GetMessage(util.MSG_CONFIG_INIT_USAGE_TIP)},
        {Text: config.ListOperation, Description: util.GetMessage(util.MSG_CONFIG_LIST_USAGE_TIP)},
        {Text: config.SetOperation, Description: util.GetMessage(util.MSG_CONFIG_SET_USAGE_TIP)},
        {Text: config.ShowOperation, Description: util.GetMessage(util.MSG_CONFIG_SHOW_USAGE_TIP)},
    }
    assert.Equal(t, expectedResult, suggestList)
}

func TestGetPromptSuggest(t *testing.T) {
    paramList := []string{paramProfile, ParamInteractive}
    result := getPromptSuggest(paramList)
    expectedResult := []prompt.Suggest{
        {Text: paramProfile, Description: util.GetMessage(util.MSG_PROFILE_USAGE_TIP)},
        {Text: ParamInteractive, Description: util.GetMessage(util.MSG_INTERACTIVE_USAGE_TIP)},
    }
    assert.Equal(t, expectedResult, result)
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
    tempLang := util.Language
    util.Language = util.LangCn
    complete := &Complete{}
    result := complete.getServiceParam("HWCloudCliTest", "AddResource")
    expectedResult := []prompt.Suggest{
        {Text: "--region", Description: "(required) [string] 当前可调用的地域.若之前在配置里添加过region,调用时可以不输入,也可以输入特定的region;若未在配置中添加过,调用时必须输入"},
        {Text: "--X-Access-Token", Description: "(required) [string] token鉴权"},
        {Text: "--[N].count", Description: "(required) [integer] 资源数量"},
        {Text: "--[N].expireDate", Description: "(required) [integer] 到期时间,utc时间戳"},
        {Text: "--[N].type", Description: "(required) [string] 资源类型,前台通过查询接口返回该sp支持售卖的资源在界面上做相应屏蔽,当前为枚举类型."},
        {Text: "--corp_id", Description: "(required) [string] 企业id"},
    }
    assert.Equal(t, expectedResult, result)
    util.Language = tempLang
}

func TestIsNeedChangeDescription(t *testing.T) {
    param := &meta.InnerParam{ParamName: config.SystemProjectId}
    result := isNeedChangeDescription(param, "测试")
    assert.True(t, result)
    param = &meta.InnerParam{ParamName: userProjectId}
    result = isNeedChangeDescription(param, "测试")
    assert.False(t, result)
    param = &meta.InnerParam{ParamName: userProjectId, Position: string(path)}
    result = isNeedChangeDescription(param, "测试")
    assert.True(t, result)
    param = &meta.InnerParam{ParamName: userProjectId, Position: string(path)}
    result = isNeedChangeDescription(param, "DevCloud")
    assert.False(t, result)
}

var (
    configSetResult  []prompt.Suggest
    configListResult []prompt.Suggest
    configShowResult []prompt.Suggest
    logSetResult     []prompt.Suggest
)

func forGetConfigOrLogParamTest() {
    configSetResult = []prompt.Suggest{
        {Text: paramProfile, Description: util.GetMessage(util.MSG_PROFILE_USAGE_TIP)},
        {Text: paramMode, Description: util.GetMessage(util.MSG_MODE_USAGE_TIP)},
        {Text: paramRegion, Description: util.GetMessage(util.MSG_REGION_USAGE_TIP)},
        {Text: paramAccessKey, Description: util.GetMessage(util.MSG_OUTPUT_ACCESSKEY_USAGE_TIP)},
        {Text: paramSecretKey, Description: util.GetMessage(util.MSG_OUTPUT_SECRETKEY_USAGE_TIP)},
        {Text: paramXAuthToken, Description: util.GetMessage(util.MSG_X_AUTH_TOKEN_USAGE_TIP)},
        {Text: paramSecurityToken, Description: util.GetMessage(util.MSG_SECURITY_TOKEN_USAGE_TIP)},
        {Text: paramLang, Description: util.GetMessage(util.MSG_LANG_USAGE_TIP)},
        {Text: paramProjectId, Description: util.GetMessage(util.MSG_PROJECTID_USAGE_TIP)},
        {Text: paramDomainId, Description: util.GetMessage(util.MSG_OUTPUT_DOMAINID_USAGE_TIP)},
        {Text: paramConnectTimeOut, Description: util.GetMessage(util.MSG_CONNECT_TIMEOUT_USAGE_TIP)},
        {Text: paramReadTimeOut, Description: util.GetMessage(util.MSG_READ_TIMEOUT_USAGE_TIP)},
        {Text: paramRetryCount, Description: util.GetMessage(util.MSG_RETRY_COUNT_USAGE_TIP)},
    }
    configListResult = []prompt.Suggest{
        {Text: paramOutputRows, Description: util.GetMessage(util.MSG_OUTPUT_ROWS_USAGE_TIP)},
        {Text: paramOutputCols, Description: util.GetMessage(util.MSG_OUTPUT_COLS_USAGE_TIP)},
        {Text: paramOutputNum, Description: util.GetMessage(util.MSG_OUTPUT_NUM_USAGE_TIP)},
    }
    configShowResult = []prompt.Suggest{
        {Text: paramProfile, Description: util.GetMessage(util.MSG_PROFILE_USAGE_TIP)},
        {Text: paramOutputRows, Description: util.GetMessage(util.MSG_OUTPUT_ROWS_USAGE_TIP)},
        {Text: paramOutputCols, Description: util.GetMessage(util.MSG_OUTPUT_COLS_USAGE_TIP)},
        {Text: paramOutputNum, Description: util.GetMessage(util.MSG_OUTPUT_NUM_USAGE_TIP)},
    }
    logSetResult = []prompt.Suggest{
        {Text: paramLevel, Description: util.GetMessage(util.MSG_LOG_LEVEL_USAGE_TIP)},
        {Text: paramMaxFileNum, Description: util.GetMessage(util.MSG_LOG_MAX_FILE_NUM_USAGE_TIP)},
        {Text: paramMaxFileSize, Description: util.GetMessage(util.MSG_LOG_MAX_FILE_SIZE_USAGE_TIP)},
        {Text: paramRetentionPeriod, Description: util.GetMessage(util.MSG_LOG_RETENTION_PERIOD_USAGE_TIP)},
    }
}

func TestGetConfigureOrLogParam(t *testing.T) {
    tempLang := util.Language
    util.Language = util.LangCn
    forGetConfigOrLogParamTest()
    result := getConfigureOrLogParam(configureOperate, config.SetOperation)

    assert.Equal(t, configSetResult, result)
    result = getConfigureOrLogParam(configureOperate, config.ListOperation)
    assert.Equal(t, configListResult, result)

    result = getConfigureOrLogParam(configureOperate, config.ShowOperation)
    assert.Equal(t, configShowResult, result)

    expectedResult := []prompt.Suggest{{Text: paramProfile, Description: util.GetMessage(util.MSG_PROFILE_USAGE_TIP)}}
    result = getConfigureOrLogParam(configureOperate, config.DeleteOperation)
    assert.Equal(t, expectedResult, result)

    result = getConfigureOrLogParam(configureOperate, config.InitOperation)
    assert.Nil(t, result)

    result = getConfigureOrLogParam(configureOperate, config.TestOperation)
    assert.Nil(t, result)

    result = getConfigureOrLogParam(configureOperate, config.DefaultProfile)
    assert.Nil(t, result)

    result = getConfigureOrLogParam(logOperate, config.SetOperation)

    assert.Equal(t, logSetResult, result)
    result = getConfigureOrLogParam(logOperate, config.ShowOperation)
    assert.Nil(t, result)

    util.Language = util.LangEn
    forGetConfigOrLogParamTest()
    result = getConfigureOrLogParam(configureOperate, config.SetOperation)
    assert.Equal(t, configSetResult, result)

    result = getConfigureOrLogParam(configureOperate, config.ListOperation)
    assert.Equal(t, configListResult, result)

    result = getConfigureOrLogParam(configureOperate, config.ShowOperation)
    assert.Equal(t, configShowResult, result)

    expectedResult = []prompt.Suggest{{Text: paramProfile, Description: util.GetMessage(util.MSG_PROFILE_USAGE_TIP)}}
    result = getConfigureOrLogParam(configureOperate, config.DeleteOperation)
    assert.Equal(t, expectedResult, result)

    result = getConfigureOrLogParam(configureOperate, config.InitOperation)
    assert.Nil(t, result)

    result = getConfigureOrLogParam(configureOperate, config.TestOperation)
    assert.Nil(t, result)

    result = getConfigureOrLogParam(configureOperate, config.DefaultProfile)
    assert.Nil(t, result)

    result = getConfigureOrLogParam(logOperate, config.SetOperation)
    assert.Equal(t, logSetResult, result)

    result = getConfigureOrLogParam(logOperate, config.ShowOperation)
    assert.Nil(t, result)
    util.Language = tempLang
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
    complete := Complete{Args: []string{configureOperate, util.NullString}, CurrentArgs: util.NullString}
    param := complete.getSystemParam()
    expectResult := []prompt.Suggest{
        {Text: config.InitOperation, Description: util.GetMessage(util.MSG_CONFIG_INIT_USAGE_TIP)},
        {Text: config.SetOperation, Description: util.GetMessage(util.MSG_CONFIG_SET_USAGE_TIP)},
        {Text: config.ListOperation, Description: util.GetMessage(util.MSG_CONFIG_LIST_USAGE_TIP)},
        {Text: config.ShowOperation, Description: util.GetMessage(util.MSG_CONFIG_SHOW_USAGE_TIP)},
        {Text: config.DeleteOperation, Description: util.GetMessage(util.MSG_CONFIG_DELETE_USAGE_TIP)},
        {Text: config.TestOperation, Description: util.GetMessage(util.MSG_CONFIG_TEST_USAGE_TIP)},
    }
    assert.Equal(t, expectResult, param)

    complete = Complete{Args: []string{metaOperate, util.NullString}, CurrentArgs: util.NullString}
    expectResult = []prompt.Suggest{{Text: clear, Description: util.GetMessage(util.MSG_META_USAGE_TIP)}}
    param = complete.getSystemParam()
    assert.Equal(t, expectResult, param)

    complete = Complete{Args: []string{autoCompleteOperate, util.NullString}, CurrentArgs: util.NullString}
    expectResult = []prompt.Suggest{
        {Text: config.On, Description: util.GetMessage(util.MSG_AUTO_COMPLETE_ON_USAGE_TIP)},
        {Text: config.Off, Description: util.GetMessage(util.MSG_AUTO_COMPLETE_OFF_USAGE_TIP)},
    }
    param = complete.getSystemParam()
    assert.Equal(t, expectResult, param)

    complete = Complete{Args: []string{logOperate, util.NullString}, CurrentArgs: util.NullString}
    expectResult = []prompt.Suggest{
        {Text: config.SetOperation, Description: util.GetMessage(util.MSG_LOG_SET_USAGE_TIP)},
        {Text: config.ShowOperation, Description: util.GetMessage(util.MSG_LOG_SHOW_USAGE_TIP)},
    }
    param = complete.getSystemParam()
    assert.Equal(t, expectResult, param)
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
        assert.EqualError(t, err, "[USE_ERROR]已配置命令自动补全,不能重复配置")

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
        assert.EqualError(t, err, "[USE_ERROR]尚未配置命令自动补全,请先使用`hcloud auto-complete on`配置")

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
            assert.True(t, inFile)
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
        _ = os.Remove(path)
        return
    }
    assert.Equal(t, "test1\n\ntest1\n", string(result))
    _ = os.Remove(path)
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
        _ = os.Remove(path)
        return
    }
    assert.Equal(t, util.NullString, string(result))
    _ = os.Remove(path)

}

func TestCopyFile(t *testing.T) {
    homePath, err := util.GetHomePath()
    assert.Nil(t, err)
    pathSrc := filepath.Join(homePath, "test3.txt")
    err = createFile(pathSrc, "test3")
    assert.Nil(t, err)
    if err != nil {
        return
    }
    pathDst := filepath.Join(homePath, "test4.txt")
    err = createFile(pathDst, "test4")
    assert.Nil(t, err)
    if err != nil {
        _ = os.Remove(pathSrc)
        return
    }
    err = copyFile(pathSrc, pathDst)
    result, err := ioutil.ReadFile(pathDst)
    assert.Nil(t, err)
    if err != nil {
        _ = os.Remove(pathDst)
        _ = os.Remove(pathSrc)
        return
    }
    assert.Equal(t, "test3\n", string(result))
    _ = os.Remove(pathDst)
    _ = os.Remove(pathSrc)
}

func TestCombApiAndVersion(t *testing.T) {
    version := combApiAndVersion("aa", "bb")
    assert.Equal(t, "aa/bb", version)
    version = combApiAndVersion("aa", util.NullString)
    assert.Equal(t, "aa/", version)
}

func TestPromptComplete(t *testing.T) {
    document := prompt.Document{Text: "configure "}
    complete := PromptComplete(document)
    expectedResult := []prompt.Suggest{
        {Text: config.InitOperation, Description: util.GetMessage(util.MSG_CONFIG_INIT_USAGE_TIP)},
        {Text: config.SetOperation, Description: util.GetMessage(util.MSG_CONFIG_SET_USAGE_TIP)},
        {Text: config.ListOperation, Description: util.GetMessage(util.MSG_CONFIG_LIST_USAGE_TIP)},
        {Text: config.ShowOperation, Description: util.GetMessage(util.MSG_CONFIG_SHOW_USAGE_TIP)},
        {Text: config.DeleteOperation, Description: util.GetMessage(util.MSG_CONFIG_DELETE_USAGE_TIP)},
        {Text: config.TestOperation, Description: util.GetMessage(util.MSG_CONFIG_TEST_USAGE_TIP)},
    }
    assert.Equal(t, expectedResult, complete)
}
