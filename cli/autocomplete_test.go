package cli

import (
    "github.com/stretchr/testify/assert"
    "hwcloudcli/config"
    "hwcloudcli/meta"
    "os"
    "strconv"
    "testing"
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
    assert.Equal(t, nil, err)

    completion.compPoint = pointInt
    assert.Equal(t, completion, complete)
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

func TestGetServiceParam(t *testing.T) {
    InnerRequestFlag = true
    meta.SetDefaultPath()
    args := []string{
        "ecs",
        "CreateServers",
        "--help",
    }
    param := []string{
        "--region=br-iaas-odin1",
    }
    _, err := getServiceParam(args, param)
    assert.Equal(t, nil, err)
}

func TestGetConfigureParam(t *testing.T) {
    argSet := []string{CONFIGURE, config.SET}
    setResult := getConfigureParam(argSet)
    assert.Equal(t, configureSetParam, setResult)

    argList := []string{CONFIGURE, config.LIST}
    listResult := getConfigureParam(argList)
    assert.Equal(t, configureListParam, listResult)

    argShow := []string{CONFIGURE, config.SHOW}
    showResult := getConfigureParam(argShow)
    assert.Equal(t, configureShowParam, showResult)

    argDelete := []string{CONFIGURE, config.DELETE}
    deleteResult := getConfigureParam(argDelete)
    assert.Equal(t, configureDeleteParam, deleteResult)

    argDefault := []string{CONFIGURE, config.DefaultProfile}
    defaultResult := getConfigureParam(argDefault)

    var expected []string
    assert.Equal(t, expected, defaultResult)
}

func TestRemoveParam(t *testing.T) {
    expectResult := []string{
        "hcloud",
        "css",
        "ShowPolicy",
        "",
    }

    args := []string{
        "hcloud",
        "--help",
        "css",
        "ShowPolicy",
        "",
    }
    args = removeParam(args, 1)
    assert.Equal(t, expectResult, args)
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
        CONFIGURE,
        config.SET,
        config.NullString,
    }
    serviceName := args1[0]
    currentArgs := config.NullString
    expectResult := configureSetParam
    param1 := getSystemParam(args1, currentArgs, serviceName)
    assert.Equal(t, expectResult, param1)

    args2 := []string{
        CONFIGURE,
        config.SET,
    }
    serviceName = args2[0]
    currentArgs = config.ParamOnePrefix
    param2 := getSystemParam(args2, currentArgs, serviceName)
    assert.Equal(t, expectResult, param2)

    args3 := []string{
        META,
        config.NullString,
    }
    serviceName = args3[0]
    currentArgs = config.NullString
    expectResult = meta.MetaOption
    param3 := getSystemParam(args3, currentArgs, serviceName)
    assert.Equal(t, expectResult, param3)

    args4 := []string{
        AUTOCOMPLETE,
        config.NullString,
    }
    serviceName = args4[0]
    currentArgs = config.NullString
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
