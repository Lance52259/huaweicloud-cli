// Copyright (c) Huawei Technologies Co., Ltd. 2021-2021. All rights reserved.
package cli

import (
    "github.com/c-bata/go-prompt"
    "github.com/stretchr/testify/assert"
    "hwcloudcli/config"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "testing"
)

var (
    currentInnerParams = []meta.InnerParam{
        {ParamName: "aa"},
        {ParamName: "id.[N]", ParamType: string(arrayStringType)},
        {ParamName: "id.[N].[N]", ParamType: string(arrayStringType), MaxItems: 2},
        {ParamName: "id.{*}"},
        {ParamName: "test.{*}.[N]", ParamType: string(arrayStringType)},
        {ParamName: "group.[N].id", ParamType: string(arrayStringType)},
        {ParamName: "test.test1"},
    }
)

func TestGetHiddenParams(t *testing.T) {
    compCommand := &Command{service: "HWCloudCliTest", definition: &meta.ApiDefinition{Params: currentInnerParams}, isAutoComplete: true}
    complete := Complete{Parameter: []string{"--region=cc", "--id.1=cc", "--idd.aa=ww", "--test.test1=uu"}}
    itemParamMap := make(map[string]string, len(complete.Parameter))
    userDefinedParamMap := make(map[string]string, len(complete.Parameter))
    _, _, err := complete.getHiddenParams(compCommand, &itemParamMap, &userDefinedParamMap)
    assert.NotNil(t, err)

    complete.Parameter = []string{"--region=cc", "--id.{*}=ss", "--help", "--dryrun"}
    itemParamMap = make(map[string]string, len(complete.Parameter))
    userDefinedParamMap = make(map[string]string, len(complete.Parameter))
    hidden, hasRegion, err := complete.getHiddenParams(compCommand, &itemParamMap, &userDefinedParamMap)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.True(t, hasRegion)
    assert.ElementsMatch(t, append(hiddenParams, "region", "--help", "--dryrun"), hidden)
    assert.Len(t, itemParamMap, 0)
    assert.Len(t, userDefinedParamMap, 1)
}

func TestGetHiddenParamsArray(t *testing.T) {
    compCommand := &Command{service: "HWCloudCliTest", definition: &meta.ApiDefinition{Params: currentInnerParams}, isAutoComplete: true}
    complete := Complete{Parameter: []string{"--aa=bb", "--id.1=cc", "--id.{*}=vv", "--group.1.id=rr", "--group.2.id=rr"}}
    itemParamMap := make(map[string]string, len(complete.Parameter))
    userDefinedParamMap := make(map[string]string, len(complete.Parameter))
    hidden, hasRegion, err := complete.getHiddenParams(compCommand, &itemParamMap, &userDefinedParamMap)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.False(t, hasRegion)
    assert.ElementsMatch(t, append(hiddenParams, "aa"), hidden)
    assert.Len(t, itemParamMap, 2)
    assert.Equal(t, "id.1", itemParamMap["id.[N]"])
    assert.Equal(t, "group.2.id", itemParamMap["group.[N].id"])
    assert.Len(t, userDefinedParamMap, 1)

    complete.Parameter = []string{"--aa=bb", "--id.1=cc", "--id.{*}=vv", "--group.[N].id=rr"}
    itemParamMap = make(map[string]string, len(complete.Parameter))
    userDefinedParamMap = make(map[string]string, len(complete.Parameter))
    _, _, err = complete.getHiddenParams(compCommand, &itemParamMap, &userDefinedParamMap)
    assert.NotNil(t, err)

    complete.Parameter = []string{"--region=cc", "--group.2.id=rr", "--group.1.id=rr", "--group.3.id=rr", "--id.{*}=vv", "--test.test1=uu"}
    itemParamMap = make(map[string]string, len(complete.Parameter))
    userDefinedParamMap = make(map[string]string, len(complete.Parameter))
    hidden, hasRegion, err = complete.getHiddenParams(compCommand, &itemParamMap, &userDefinedParamMap)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.True(t, hasRegion)
    assert.ElementsMatch(t, append(hiddenParams, "region", "test.test1"), hidden)
    assert.Len(t, itemParamMap, 1)
    assert.Equal(t, "group.3.id", itemParamMap["group.[N].id"])
    assert.Len(t, userDefinedParamMap, 1)

    compCommand.service = meetingServer
    complete.Parameter = []string{"--aa=bb", "--id.1=cc", "--id.2=rc", "--id.{*}=vv", "--id.nn=vv", "--test.bb.1=mm"}
    itemParamMap = make(map[string]string, len(complete.Parameter))
    userDefinedParamMap = make(map[string]string, len(complete.Parameter))
    hidden, hasRegion, err = complete.getHiddenParams(compCommand, &itemParamMap, &userDefinedParamMap)
    assert.Nil(t, err)
    if err == nil {
        assert.False(t, hasRegion)
        assert.ElementsMatch(t, append(denyAkSkHiddenParams, "aa"), hidden)
        assert.Len(t, itemParamMap, 1)
        assert.Equal(t, "id.2", itemParamMap["id.[N]"])
        assert.Len(t, userDefinedParamMap, 2)
    }
}

func TestItemParamKey(t *testing.T) {
    itemParamMap := map[string]string{}
    param := meta.InnerParam{
        ParamName: "a.[N].b",
        ParamType: string(arrayStringType),
        MaxItems:  3,
    }
    suggests := ItemParamKey(itemParamMap, param, "test description")
    assert.Len(t, suggests, 1)
    assert.Equal(t, "--a.1.b", suggests[0].Text)

    itemParamMap["a.[N].b"] = "a.1.b"
    suggests = ItemParamKey(itemParamMap, param, "test description")
    assert.Len(t, suggests, 1)
    assert.Equal(t, "--a.2.b", suggests[0].Text)

    itemParamMap["a.[N].b"] = "a.3.b"
    suggests = ItemParamKey(itemParamMap, param, "test description")
    assert.Len(t, suggests, 0)

    itemParamMap = map[string]string{"a.[N].b.[N]": "a.1.b.2"}
    param.ParamName = "a.[N].b.[N]"
    suggests = ItemParamKey(itemParamMap, param, "test description")
    assert.Len(t, suggests, 2)
    assert.Equal(t, "--a.1.b.3", suggests[0].Text)
    assert.Equal(t, "--a.2.b.1", suggests[1].Text)

    itemParamMap = map[string]string{"[N].a.[N].b.[N]": "1.a.1.b.3"}
    param.ParamName = "[N].a.[N].b.[N]"
    suggests = ItemParamKey(itemParamMap, param, "test description")
    assert.Len(t, suggests, 2)
    assert.Equal(t, "--1.a.2.b.1", suggests[0].Text)
    assert.Equal(t, "--2.a.1.b.1", suggests[1].Text)
}

func TestGetApiParamPrompts(t *testing.T) {
    complete := &Complete{Parameter: []string{}}
    compCommand := &Command{service: "HWCloudCliTest", definition: &meta.ApiDefinition{Params: currentInnerParams}, isAutoComplete: true}
    prompts := complete.getApiParamPrompts(compCommand, []prompt.Suggest{}, "category")
    assert.Len(t, prompts, 8)

    complete.Parameter = []string{"--cli-region=aa"}
    prompts = complete.getApiParamPrompts(compCommand, []prompt.Suggest{}, "category")
    assert.Len(t, prompts, 7)

    complete.Parameter = []string{"--region=aa"}
    prompts = complete.getApiParamPrompts(compCommand, []prompt.Suggest{}, "category")
    assert.Len(t, prompts, 7)

    complete.Parameter = []string{"--region=aa", "--id.1=cc"}
    prompts = complete.getApiParamPrompts(compCommand, []prompt.Suggest{}, "category")
    assert.Len(t, prompts, 7)

    complete.Parameter = []string{"--region=aa", "--id.1.1=cc"}
    prompts = complete.getApiParamPrompts(compCommand, []prompt.Suggest{}, "category")
    assert.Len(t, prompts, 8)

    complete.Parameter = []string{"--region=aa", "--aa=bb", "--id.1.1=cc", "--id.1.2=cc"}
    prompts = complete.getApiParamPrompts(compCommand, []prompt.Suggest{}, "category")
    assert.Len(t, prompts, 6)

    complete.Parameter = []string{"--region=aa", "--aa=bb", "--id.1.1=cc", "--id.1.2=cc", "--test.{*}.1=yy"}
    prompts = complete.getApiParamPrompts(compCommand, []prompt.Suggest{}, "category")
    assert.Len(t, prompts, 6)

    complete.Parameter = []string{"--region=aa", "--aa=bb", "--id.1.1=cc", "--id.1.2=cc", "--test.{*}.bb=yy"}
    prompts = complete.getApiParamPrompts(compCommand, []prompt.Suggest{}, "category")
    assert.Len(t, prompts, 0)
}

func TestCheckInputParamAllow(t *testing.T) {
    var innerParams []meta.InnerParam
    paramValue := util.NullString
    paramMap := map[string]string{}
    for _, value := range []string{"--hElp", "-Y", "--dryRun"} {
        matchedParam, isItemParam := checkInputParamAllow(value, paramValue, paramMap, innerParams)
        assert.Equal(t, value, matchedParam)
        assert.False(t, isItemParam)
    }
    matchedParam, isItemParam := checkInputParamAllow("dryRun", paramValue, paramMap, innerParams)
    assert.Equal(t, util.NullString, matchedParam)
    assert.False(t, isItemParam)
    innerParams = []meta.InnerParam{
        {ParamName: "b.c.c", Position: paramPositionBody},
        {ParamName: "c.d", Position: paramPositionQuery},
    }
    matchedParam, isItemParam = checkInputParamAllow(config.Region, paramValue, paramMap, innerParams)
    assert.Equal(t, util.NullString, matchedParam)
    assert.False(t, isItemParam)
    paramMap[config.RegionWithCli] = "cn-xxxx-3"
    matchedParam, isItemParam = checkInputParamAllow(config.Region, paramValue, paramMap, innerParams)
    assert.Equal(t, config.Region, matchedParam)
    assert.False(t, isItemParam)

    paramValue = "test"
    innerParams = []meta.InnerParam{
        {ParamName: "a.[N].b", ParamType: string(arrayStringType)},
        {ParamName: "a.{*}.b"},
    }
    matchedParam, isItemParam = checkInputParamAllow("a.1.b", paramValue, paramMap, innerParams)
    assert.Equal(t, "a.[N].b", matchedParam)
    assert.True(t, isItemParam)

    matchedParam, isItemParam = checkInputParamAllow("a.[N].b", paramValue, paramMap, innerParams)
    assert.Equal(t, util.NullString, matchedParam)
    assert.False(t, isItemParam)

    matchedParam, isItemParam = checkInputParamAllow("a.cc.b", paramValue, paramMap, innerParams)
    assert.Equal(t, "a.{*}.b", matchedParam)
    assert.False(t, isItemParam)

    matchedParam, isItemParam = checkInputParamAllow("a.cc.b.3", paramValue, paramMap, innerParams)
    assert.Equal(t, util.NullString, matchedParam)
    assert.False(t, isItemParam)
}

func TestCheckItemParamKeyValid(t *testing.T) {
    param := meta.InnerParam{ParamName: "{*}.[N].bb"}
    paramKey, isItemParam := checkItemParamKeyValid("aa.[N].bb", param)
    assert.Equal(t, util.NullString, paramKey)
    assert.False(t, isItemParam)

    paramKey, isItemParam = checkItemParamKeyValid("aa.2.bb", param)
    assert.Equal(t, "{*}.[N].bb", paramKey)
    assert.False(t, isItemParam)

    param.ParamName = "{*}.{*}.bb"
    paramKey, isItemParam = checkItemParamKeyValid("aa.[N].bb", param)
    assert.Equal(t, "{*}.{*}.bb", paramKey)
    assert.False(t, isItemParam)

    param.ParamName = "[N].[N].bb"
    paramKey, isItemParam = checkItemParamKeyValid("1.2.bb", param)
    assert.Equal(t, "[N].[N].bb", paramKey)
    assert.True(t, isItemParam)

    param.ParamName = "aa.cc.bb"
    paramKey, isItemParam = checkItemParamKeyValid("aa.cc.bb", param)
    assert.Equal(t, "aa.cc.bb", paramKey)
    assert.False(t, isItemParam)

}

func TestReplaceSpecialCharacters(t *testing.T) {
    characters := replaceSpecialCharacters("测试特殊符号替换")
    assert.Equal(t, "测试特殊符号替换", characters)
    characters = replaceSpecialCharacters("测试\t特殊\t符号\t替换\t")
    assert.Equal(t, "测试特殊符号替换", characters)
    characters = replaceSpecialCharacters("•测试特殊符号替换1,•测试特殊符号替换2")
    assert.Equal(t, "测试特殊符号替换1,测试特殊符号替换2", characters)
}
