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

    suggestList = []prompt.Suggest{
        {Text: util.ParamPrefix + userProjectId, Description: userProjectId},
        {Text: util.ParamPrefix + config.RegionWithCli, Description: config.RegionWithCli},
    }
    sortPromptSuggest(suggestList)
    assert.Equal(t, util.ParamPrefix+config.RegionWithCli, suggestList[0].Text)

    suggestList = []prompt.Suggest{
        {Text: util.ParamPrefix + config.RegionWithCli, Description: config.RegionWithCli},
        {Text: util.ParamPrefix + userProjectId, Description: userProjectId},
    }
    sortPromptSuggest(suggestList)
    assert.Equal(t, util.ParamPrefix+config.RegionWithCli, suggestList[0].Text)

    suggestList = []prompt.Suggest{
        {Text: "--agency.name", Description: "(required) 委托名"},
        {Text: "--agency.duration", Description: "委托的期限"},
    }
    sortPromptSuggest(suggestList)
    assert.Equal(t, "--agency.name", suggestList[0].Text)

    suggestList = []prompt.Suggest{
        {Text: "--agency.name", Description: "委托名"},
        {Text: "--agency.duration", Description: "(required) 委托的期限"},
    }
    sortPromptSuggest(suggestList)
    assert.Equal(t, "--agency.duration", suggestList[0].Text)

    suggestList = []prompt.Suggest{
        {Text: "--agency.name", Description: "(required) 委托名"},
        {Text: "--agency.duration", Description: "(required) 委托的期限"},
    }
    sortPromptSuggest(suggestList)
    assert.Equal(t, "--agency.duration", suggestList[0].Text)
}

func TestBuildConfigureOperateSuggests(t *testing.T) {
    suggest := buildConfigureOperateSuggests()
    assert.Len(t, suggest, 7)
    assert.Equal(t, config.InitOperation, suggest[0].Text)
    assert.Equal(t, util.GetMessage(util.MSG_CONFIG_INIT_USAGE_TIP), suggest[0].Description)

    temp := util.InteractiveMode
    util.InteractiveMode = true
    suggest = buildConfigureOperateSuggests()
    assert.Len(t, suggest, 6)
    assert.NotContains(t, suggest, prompt.Suggest{Text: config.InitOperation, Description: util.GetMessage(util.MSG_CONFIG_INIT_USAGE_TIP)})
    util.InteractiveMode = temp
}

func TestBuildAutoCompleteOperateSuggests(t *testing.T) {
    suggest := buildAutoCompleteOperateSuggests()
    assert.Len(t, suggest, 2)
    assert.Equal(t, config.On, suggest[0].Text)
    assert.Equal(t, util.GetMessage(util.MSG_AUTO_COMPLETE_ON_USAGE_TIP), suggest[0].Description)
}

func TestBuildSystemCommandSuggest(t *testing.T) {
    suggest := buildSystemCommandSuggest()
    assert.Len(t, suggest, 7)
    assert.Equal(t, configureOperate, suggest[0].Text)
    assert.Equal(t, util.GetMessage(util.MSG_CONFIG_HELP_TIP), suggest[0].Description)
    assert.Equal(t, templateOperate, suggest[6].Text)
    assert.Equal(t, util.GetMessage(util.MSG_TEMPLATE_HELP_TIP), suggest[6].Description)

    temp := meta.Environment
    meta.Environment = meta.InternationalEnvironment
    suggest = buildSystemCommandSuggest()
    assert.Len(t, suggest, 6)
    assert.NotContains(t, suggest, prompt.Suggest{Text: templateOperate, Description: util.GetMessage(util.MSG_TEMPLATE_HELP_TIP)})
    meta.Environment = temp

}

func TestBuildMetaOperateSuggests(t *testing.T) {
    suggest := buildMetaOperateSuggests()
    assert.Len(t, suggest, len(config.MetaCmd))
    assert.Equal(t, config.DownloadOperation, suggest[0].Text)
    assert.Equal(t, config.ClearOperation, suggest[1].Text)
    assert.Equal(t, util.GetMessage(util.MSG_META_CLEAR_USAGE_TIP), suggest[1].Description)
}

func TestBuildTemplateOperateSuggests(t *testing.T) {
    suggest := buildTemplateOperateSuggests()
    assert.Len(t, suggest, 2)
    assert.Contains(t, suggest, prompt.Suggest{Text: config.ListOperation, Description: util.GetMessage(util.MSG_TEMPLATE_LIST_USAGE_TIP)})
    assert.Contains(t, suggest, prompt.Suggest{Text: config.DownloadOperation, Description: util.GetMessage(util.MSG_TEMPLATE_DOWNLOAD_USAGE_TIP)})
}
