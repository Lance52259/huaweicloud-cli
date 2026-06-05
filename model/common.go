// Package model
// Copyright (c) Huawei Technologies Co., Ltd. 2022-2026. All rights reserved.
package model

import (
	"hwcloudcli/common"
	"hwcloudcli/config"
	"hwcloudcli/util"
	"strings"
)

// ValueForDebug debug模式下构造请求体时，对敏感/加密custom参数匿名处理
func ValueForDebug(param *common.InputParam) string {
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
		// 参数为"--key=value"的类型,按照规则分为key、value,2的含义为去掉字符串开始的"--"
		if (idx > 2) && (idx < len(param)-1) {
			paramKey = param[2:idx]
			paramValue = param[idx+1:]
		} else if idx == -1 {
			// 若param中无"="，则"--"之后的内容均为paramKey
			paramKey = param[2:]
		} else if idx == len(param)-1 {
			if param != util.ParamPrefix+util.EqualSign {
				paramKey = param[2:idx]
				return
			}
			paramKey = param
		}
	}

	return
}

// IsParam 参数格式 --params
func IsParam(input string) bool {
	return strings.HasPrefix(input, util.ParamPrefix)
}

func IsNoValueParam(input string) bool {
	return util.IsElemInSliceIgnoreCase(input, cliNoValueParamList)
}

// IsConfigureCommand 是否为configure命令
func IsConfigureCommand(args []string) bool {
	return len(args) > 1 && strings.EqualFold(args[1], ConfigureOperate)
}

// IsContainReservedParam 参看当前参数是否包含在切片中或是否与切片中的参数加cli-前缀后重名,返回标准参数名（即无前缀参数名）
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

// BuildInvalidParamMess 提示不正确的参数列表,默认提示前三个,超过的用...代替
func BuildInvalidParamMess(params common.InputParams) string {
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

// SetDefaultPathAndGlobalMode 设置本地数据路径,语言,元数据使用模式,warn模式
func SetDefaultPathAndGlobalMode(cmd *Command, args []string) error {
	if err := common.SetCliNameAndDefaultPath(); err != nil {
		return err
	}
	return SetGlobalModeByConfiguration(cmd, IsConfigureCommand(args))
}

// SetGlobalModeByConfiguration 给command对象的conf属性赋值,并设置语言,元数据使用模式,warn模式
func SetGlobalModeByConfiguration(command *Command, configureFlag bool) error {
	command.Conf = &config.Conf{}
	command.Conf.GetLocalConfiguration()
	if command.Conf.GetErr != nil {
		if config.NoConfigExistError(command.Conf.GetErr.Error()) || configureFlag {
			// 若读取配置文件失败且当前执行configure命令（如：删除原配置文件）时，暂不报错，在实际执行configure命令时处理
			config.SetAgreePrivacyByTimeRecord(command.Conf)
			setDefaultGlobalVars()
			return nil
		}
		return command.Conf.GetErr
	}
	return command.Conf.Configuration.SetGlobalVarsByConfigureAndCheck(configureFlag)
}

// 配置文件读取失败时，使用默认值赋值全局环境变量
func setDefaultGlobalVars() {
	util.SetLanguageVars(util.MsgLang)
	common.SetMetadataPath(util.FalseStr)
	util.SetWarnMode(util.TrueStr)
}

// GetSysCommand 获取支持的系统命令
func GetSysCommand() []string {
	newSystemCommand := []string{ConfigureOperate, UpdateOperate, MetaOperate, VersionOperate,
		AutoCompleteOperate, LogOperate}
	// 只有中国站支持template命令
	if util.IsElemInSlice(util.Station, util.SupportTemplateStation) {
		newSystemCommand = append(newSystemCommand, TemplateOperate)
	}
	// 仅中国站、国际站、G42支持obs命令 所有环境的交互模式下均不支持obs命令
	if util.IsElemInSlice(util.Station, util.SupportObsStation) && !util.InteractiveMode {
		newSystemCommand = append(newSystemCommand, ObsOperate)
	}
	return newSystemCommand
}

// GetSystemParamMap 获取支持的系统命令对应的参数
func GetSystemParamMap() map[string]map[string]func() []string {
	systemParamMap := map[string]map[string]func() []string{
		ConfigureOperate: {
			config.InitOperation:   config.GetNonParams,
			config.SetOperation:    config.GetConfigureSetParams,
			config.ShowOperation:   config.GetConfigureShowParams,
			config.DeleteOperation: config.GetConfigureDeleteParams,
			config.ListOperation:   config.GetConfigureListParams,
			config.TestOperation:   config.GetNonParams,
			config.ClearOperation:  config.GetNonParams,
		},
		LogOperate: {
			config.ShowOperation: config.GetNonParams,
			config.SetOperation:  config.GetLogSetParams,
		},
		TemplateOperate: {
			config.ListOperation:     config.GetTemplateListParams,
			config.DownloadOperation: config.GetTemplateDownloadParams,
		},
		MetaOperate: {
			config.ClearOperation:    config.GetNonParams,
			config.DownloadOperation: config.GetMetaDownloadParams,
		},
		UpdateOperate: {
			util.NullString: config.GetUpdateParams,
		},
	}

	if util.IsElemInSlice(util.Station, util.SupportSsoStation) {
		systemParamMap[ConfigureOperate][config.SsoOperation] = config.GetConfigureSsoParams
	}

	return systemParamMap
}
