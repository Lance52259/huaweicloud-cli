// Copyright (c) Huawei Technologies Co., Ltd. 2021-2022. All rights reserved.
package cli

import (
    "github.com/c-bata/go-prompt"
    "hwcloudcli/config"
    "hwcloudcli/util"
    "sort"
    "strings"
)

func sortPromptSuggest(result []prompt.Suggest) {
    sort.Slice(result, func(i, j int) bool {
        if result[i].Text == util.ParamPrefix+config.RegionWithCli {
            return true
        }
        if result[j].Text == util.ParamPrefix+config.RegionWithCli {
            return false
        }
        iHasPrefix := strings.HasPrefix(result[i].Description, "(required) ")
        jHasPrefix := strings.HasPrefix(result[j].Description, "(required) ")
        if iHasPrefix && jHasPrefix {
            return result[i].Text < result[j].Text
        }

        if iHasPrefix {
            return true
        }

        if jHasPrefix {
            return false
        }

        return result[i].Text < result[j].Text
    })
}

func buildConfigureOperateSuggests() []prompt.Suggest {
    configOperationSuggests := []prompt.Suggest{
        {Text: config.InitOperation, Description: util.GetMessage(util.MSG_CONFIG_INIT_USAGE_TIP)},
        {Text: config.SetOperation, Description: util.GetMessage(util.MSG_CONFIG_SET_USAGE_TIP)},
        {Text: config.ListOperation, Description: util.GetMessage(util.MSG_CONFIG_LIST_USAGE_TIP)},
        {Text: config.ShowOperation, Description: util.GetMessage(util.MSG_CONFIG_SHOW_USAGE_TIP)},
        {Text: config.DeleteOperation, Description: util.GetMessage(util.MSG_CONFIG_DELETE_USAGE_TIP)},
        {Text: config.TestOperation, Description: util.GetMessage(util.MSG_CONFIG_TEST_USAGE_TIP)},
        {Text: config.ClearOperation, Description: util.GetMessage(util.MSG_CONFIG_CLEAR_USAGE_TIP)},
    }
    if util.InteractiveMode {
        return configOperationSuggests[1:]
    }
    return configOperationSuggests
}

// 返回meta命令的operation提示
func buildMetaOperateSuggests() []prompt.Suggest {
    return []prompt.Suggest{
        {Text: config.DownloadOperation, Description: util.GetMessage(util.MSG_META_DOWNLOAD_USAGE_TIP)},
        {Text: config.ClearOperation, Description: util.GetMessage(util.MSG_META_CLEAR_USAGE_TIP)},
    }
}

func buildAutoCompleteOperateSuggests() []prompt.Suggest {
    return []prompt.Suggest{
        {Text: config.On, Description: util.GetMessage(util.MSG_AUTO_COMPLETE_ON_USAGE_TIP)},
        {Text: config.Off, Description: util.GetMessage(util.MSG_AUTO_COMPLETE_OFF_USAGE_TIP)},
    }
}

func buildLogOperateMap() []prompt.Suggest {
    return []prompt.Suggest{
        {Text: config.SetOperation, Description: util.GetMessage(util.MSG_LOG_SET_USAGE_TIP)},
        {Text: config.ShowOperation, Description: util.GetMessage(util.MSG_LOG_SHOW_USAGE_TIP)},
    }
}

func buildSystemCommandSuggest() []prompt.Suggest {
    systemCommandSuggest := []prompt.Suggest{
        {Text: configureOperate, Description: util.GetMessage(util.MSG_CONFIG_HELP_TIP)},
        {Text: updateOperate, Description: util.GetMessageWithOneParam(util.MSG_UPDATE_USAGE_TIP, util.CliName)},
        {Text: metaOperate, Description: util.GetMessage(util.MSG_META_USAGE_TIP)},
        {Text: versionOperate, Description: util.GetMessage(util.MSG_VERSION_USAGE_TIP)},
        {Text: autoCompleteOperate, Description: util.GetMessage(util.MSG_AUTO_COMPLETE_HELP_TIP)},
        {Text: logOperate, Description: util.GetMessage(util.MSG_LOG_HELP_TIP)},
        {Text: templateOperate, Description: util.GetMessage(util.MSG_TEMPLATE_HELP_TIP)},
    }
    if config.IsInternational() {
        return systemCommandSuggest[:len(systemCommandSuggest)-1]
    }
    return systemCommandSuggest
}

func buildTemplateOperateSuggests() []prompt.Suggest {
    return []prompt.Suggest{
        {Text: config.ListOperation, Description: util.GetMessage(util.MSG_TEMPLATE_LIST_USAGE_TIP)},
        {Text: config.DownloadOperation, Description: util.GetMessage(util.MSG_TEMPLATE_DOWNLOAD_USAGE_TIP)},
    }
}
