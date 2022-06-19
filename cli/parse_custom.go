// Copyright (c) Huawei Technologies Co., Ltd. 2021-2022. All rights reserved.
package cli

import (
    "fmt"
    "hwcloudcli/config"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "os"
    "strings"
)

// 根据command.customProfile解析获取custom的参数值
func parseCustomParamValue(paramValue *meta.UserParamValue, command *Command, params meta.UserParams, paramKey string) error {
    if paramValue.HasParsed {
        return nil
    }
    if paramValue.IsCustom {
        if command.customProfile == nil {
            profile, err := getApiCommandCustomProfile(*command, params, paramKey)
            if err != nil {
                return util.ResetErrorMessage(err, util.GetMessageWithTwoParam(util.MSG_CUSTOM_PARAM_PARSE_ERROR, paramKey, err.Error()))
            }
            command.customProfile = &profile
        }
        err := config.GetCustomParamValue(*(command.customProfile), paramKey, paramValue)
        if err != nil {
            return err
        }
    }
    paramValue.HasParsed = true
    return nil
}

// 在transformInputParam方法之前根据当前命令行的参数获取profile
func getApiCommandCustomProfile(command Command, params meta.UserParams, paramKey string) (config.Profile, error) {
    var profileKey string
    var profileName *meta.UserParamValue
    if paramKey == config.ProfileFieldWithCli || paramKey == config.ProfileField {
        // 如果当前入参是profile或者cli-profile，不必再提示“优先使用xxx”，但此时可能是在解析作为api参数的profile，故还是要按优先级处理
        profileKey, profileName = config.GetReservedParamValue(params, config.ProfileField)
    } else {
        profileKey, profileName = config.GetReservedParamValueAndWarning(params, config.ProfileField, command.isAutoComplete)
    }
    if profileKey != util.NullString {
        return getApiCommandCustomProfileByParam(profileKey, command, profileName)
    }
    return config.LoadCurrentProfile()
}

func getApiCommandCustomProfileByParam(profileKey string, command Command, profileName *meta.UserParamValue) (config.Profile, error) {
    if profileKey == config.ProfileFieldWithCli {
        return config.GetCustomProfileByProfileName(profileKey, profileName)
    }
    if profileName.ParamType == util.NullString {
        if command.isAutoComplete || command.isHelp {
            // 自动补全时,无cli-profile参数的情况下,直接返回当前接口中的profile值
            return config.GetCustomProfileByProfileName(profileKey, profileName)
        }
        _, customizeBodyApi := isSpecialServiceApi(command.service, command.operation)
        if !customizeBodyApi {
            profileName.ParamType = meta.SysAndApiTypeParam
            // 非特殊接口不需要询问用户参数位置归属,直接根据profile的名称返回profile的值
            return config.GetCustomProfileByProfileName(profileKey, profileName)
        }

        systemParam, both, err := isInCustomizeBody(config.ProfileField, profileName.Value, customizeBodyApi)
        if err != nil {
            return config.Profile{}, err
        }

        if systemParam {
            profileName.ParamType = meta.SystemTypeParam
        } else if both {
            profileName.ParamType = meta.SysAndApiTypeParam
        } else {
            profileName.ParamType = meta.ApiTypeParam
        }
    }
    if profileName.ParamType == meta.SystemTypeParam || profileName.ParamType == meta.SysAndApiTypeParam {
        return config.GetCustomProfileByProfileName(profileKey, profileName)
    } else {
        return config.LoadCurrentProfile()
    }
}

// 当检测到jsonInput文件中有custom参数时，由用户确认是否继续解析和执行当前命令
func executionWhenCustomInJsonInput(ctx *Context, val string, isBodyParam bool) error {
    if ctx.confirmCustomJsonInput {
        return nil
    }
    if isBodyParam {
        if !strings.Contains(val, config.CustomPrefix) {
            return nil
        }
    } else {
        if !config.IsCustom(val) {
            return nil
        }
    }
    util.WarnWithOutLineWrap(util.GetMessageWithOneParam(util.MSG_CAN_NOT_USE_CUSTOM_IN_JSONINPUT_TIP, ctx.command.jsonInputInfo.key))
    flag, err := config.ReadUserConfirm()
    if err != nil {
        return fmt.Errorf(util.GetMessage(util.MSG_INVALID_PARAMETER))
    }
    if !flag {
        util.Warnln(util.GetMessage(util.MSG_CANCELED_COMMAND_EXECUTION_TIP))
        util.CliLogWarning(util.GetMessage(util.MSG_CANCELED_COMMAND_EXECUTION_TIP))
        // 此处返回空错误，标识进程结束
        os.Exit(0)
    }
    ctx.confirmCustomJsonInput = true
    return nil
}

// dryRun模式下构造请求体时，对敏感/加密custom参数匿名处理
func valueForDryRun(param *meta.UserParamValue) string {
    if isDryRun() && param.IsEncrypt {
        return util.AnonymousString
    }
    return param.Value
}

// debug模式下构造请求体时，对敏感/加密custom参数匿名处理
func valueForDebug(param *meta.UserParamValue) string {
    if param.IsEncrypt {
        return util.AnonymousString
    }
    return param.Value
}
