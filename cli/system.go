// Copyright (c) Huawei Technologies Co., Ltd. 2020-2020. All rights reserved.
package cli

import (
    "hwcloudcli/config"
    "hwcloudcli/util"
    "net/http"
    "strings"
)

// 判断是否是version、update、mate命令
func IsSingleSystemCommand(command string) bool {
    return strings.EqualFold(command, versionOperate) || strings.EqualFold(command, updateOperate) || strings.EqualFold(command, metaOperate)
}

// 判断是否是configure、auto-complete命令
func IsMultiLevelSystemCommand(command string) bool {
    return strings.EqualFold(command, configureOperate) || strings.EqualFold(command, autoCompleteOperate)
}

// 判断是否是系统命令
func IsSystemCommand(command string) bool {
    return IsSingleSystemCommand(command) || IsMultiLevelSystemCommand(command)
}

// 校验传入的命令是否是hcloud和hcloud --help
func PreCheckInput(input []string) bool {
    // hcloud
    if len(input) < 2 {
        return false
    }

    // hcloud --help
    if len(input) == 2 && input[1] == paramHelp {
        return false
    }

    return true
}

func restInvokeApi(url string, method string, contentType string) (*http.Response, error) {
    request, err := http.NewRequest(strings.ToUpper(method), url, nil)
    if err != nil {
        return nil, util.CliError.FomatError(util.GetMessageWithOneParam(util.MSG_UPDATE_FAILED_ERROR, config.Language, err.Error()))
    }

    request.URL.Scheme = tagHttps
    request.Header.Add(contentTypeKey, contentType)

    response, err := sendRequest(request, false)
    if err != nil {
        return nil, util.OpenApiError.FomatError(err)
    }

    return response, nil
}
