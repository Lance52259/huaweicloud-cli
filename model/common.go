// Copyright (c) Huawei Technologies Co., Ltd. 2022-2023. All rights reserved.
package model

import (
	"hwcloudcli/config"
	"hwcloudcli/meta"
	"hwcloudcli/util"
	"strings"
)

// debug模式下构造请求体时，对敏感/加密custom参数匿名处理
func ValueForDebug(param *meta.InputParam) string {
	if param.IsEncrypt {
		return util.AnonymizeAll()
	}
	return param.Value
}

func GetParamDetail(param string) (paramKey, paramValue string) {
	if IsNoValueParam(param) {
		return param, util.NullString
	}

	if IsParam(param) {
		idx := strings.Index(param, util.EqualSign)
		if (idx > 2) && (idx < len(param)-1) {
			paramKey = param[2:idx]
			paramValue = param[idx+1:]
		} else if idx == -1 {
			// 若param中无“=”，则“--”之后的内容均为paramKey
			paramKey = param[2:]
		} else if idx == len(param)-1 {
			if param != "--=" {
				paramKey = param[2:idx]
				return
			}
			paramKey = param
		}
	}

	return
}

// 参数格式 --param
func IsParam(input string) bool {
	return strings.HasPrefix(input, util.ParamPrefix)
}

func IsNoValueParam(input string) bool {
	return util.IsElemInSliceIgnoreCase(input, cliNoValueParamList)
}

// 是否为configure命令
func IsConfigureCommand(args []string) bool {
	return len(args) > 1 && strings.EqualFold(args[1], ConfigureOperate)
}

// 参看当前参数是否包含在切片中或是否与切片中的参数加cli-前缀后重名,返回标准参数名（即无前缀参数名）
func IsContainReservedParam(name string, param []string) string {
	for _, v := range param {
		if name == v {
			return v
		}
		cliParamKey, ok := config.ReservedParamLib[v]
		if ok && name == cliParamKey {
			return v
		}
	}
	return util.NullString
}

// 提示不正确的参数列表,默认提示前三个,超过的用...代替
func BuildInvalidParamMess(params meta.InputParams) string {
	var param string
	var index int
	for paramKey := range params {
		param += paramKey
		index++
		if index < defaultWrongParamNumInMess {
			param += util.Comma
		} else if len(params) > defaultWrongParamNumInMess {
			param += config.Ellipsis
			return param
		}
	}
	return strings.TrimSuffix(param, util.Comma)
}

// 设置本地数据路径,语言,元数据使用模式,warn模式
func SetDefaultPathAndGlobalMode(cmd *Command, args []string) error {
	if err := meta.SetCliNameAndDefaultPath(); err != nil {
		return err
	}
	return SetGlobalModeFromConfiguration(cmd, IsConfigureCommand(args))
}

// 给command对象的conf属性赋值,并设置语言,元数据使用模式,warn模式
func SetGlobalModeFromConfiguration(cmd *Command, configureFlag bool) error {
	c, err := config.GetConfiguration()
	cmd.Conf = &config.Conf{Configuration: c, GetErr: err}
	if cmd.Conf.GetErr != nil {
		setDefaultGlobalVars()
		config.SetAgreePrivacyByTimeRecord(cmd.Conf)
		// 设置agree时会将cmd.Conf.GetErr置空
		if cmd.Conf.GetErr == nil || config.NoConfigExistError(cmd.Conf.GetErr.Error()) || configureFlag {
			// 读取配置文件失败时，若配置文件不存在，或当前执行configure命令（如：删除原配置文件）时，暂不提示错误
			return nil
		}
		return cmd.Conf.GetErr
	}
	// 若configure的属性值取值错误，但当前执行configure命令（如：修改或删除原配置文件）时，暂不报错
	if util.IsElemInSlice(cmd.Conf.Configuration.Language, util.LangList) {
		util.SetLanguageVars(cmd.Conf.Configuration.Language)
	} else {
		if !configureFlag {
			return util.UseTagError(util.GetMessageWithFourParam(util.MSG_CONFIG_PROPERTY_VALUE_UNSUPPORT_ERROR, "language", util.BracketSliceToString(util.LangList), util.CliShortName, config.LangWithCli))
		}
		util.SetLanguageVars(util.GetLangByZone())
	}

	if util.IsElemInSlice(cmd.Conf.Configuration.Offline, config.BoolValueList) {
		meta.SetMetadataPath(cmd.Conf.Configuration.Offline)
	} else {
		if !configureFlag {
			return util.UseTagError(util.GetMessageWithFourParam(util.MSG_CONFIG_PROPERTY_VALUE_UNSUPPORT_ERROR, "offline", util.BracketSliceToString(config.BoolValueList), util.CliShortName, config.Offline))
		}
		meta.SetMetadataPath(config.GetOfflineByRegion())
	}

	if util.IsElemInSlice(cmd.Conf.Configuration.Warning, config.BoolValueList) {
		setWarnMode(cmd.Conf.Configuration.Warning)
	} else {
		if !configureFlag {
			return util.UseTagError(util.GetMessageWithFourParam(util.MSG_CONFIG_PROPERTY_VALUE_UNSUPPORT_ERROR, "warning", util.BracketSliceToString(config.BoolValueList), util.CliShortName, config.Warning))
		}
		setWarnMode(util.TrueStr)
	}

	if !util.IsElemInSlice(cmd.Conf.Configuration.AgreePrivacy, config.BoolValueList) && !configureFlag {
		return util.UseTagError(util.GetMessageWithFourParam(util.MSG_CONFIG_PROPERTY_VALUE_UNSUPPORT_ERROR, "agreePrivacy", util.BracketSliceToString(config.BoolValueList), util.CliShortName, config.AgreePrivacyStatement))
	}
	return nil
}

// 设置warn模式
func setWarnMode(configWarnMode string) {
	util.WarnMode = strings.EqualFold(configWarnMode, util.TrueStr)
}

// 配置文件读取失败时，使用默认值赋值全局环境变量
func setDefaultGlobalVars() {
	util.SetLanguageVars(util.GetLangByZone())
	meta.SetMetadataPath(config.GetOfflineByRegion())
	setWarnMode(util.TrueStr)
}
