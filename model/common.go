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
	if len(args) <= 1 {
		return false
	}
	return strings.EqualFold(args[1], ConfigureOperate)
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

func EscapeQueryParam(service string) string {
	return escape(service)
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

// 设置本地数据目录,语言,元数据使用模式
func SetDefaultPathLanguageMataMode(command *Command) error {
	if err := meta.SetDefaultPath(); err != nil {
		return err
	}
	SetLanguageAndMetaMode(command)
	meta.SetMetadataPath(command.Conf.Configuration.Offline)
	return nil
}

// 设置语言,元数据使用模式
func SetLanguageAndMetaMode(command *Command) {
	c, err := config.GetConfiguration()
	if err != nil {
		command.Conf.ConfigureErr = err
		// 获取configure对象失败时给AgreePrivacy字段赋默认值
		config.SetAgreePrivacyByTimeRecord(command.Conf)
		return
	}
	command.Conf.Configuration = c
	if util.IsElemInSlice(c.Language, util.LangList) {
		util.SetMessageDict(command.Conf.Configuration.Language)
	} else {
		command.Conf.Configuration.Language = config.GetLangByZone()
	}
	if !util.IsElemInSlice(c.Offline, config.BoolValueList) {
		command.Conf.Configuration.Offline = config.GetOfflineByRegion()
	}
}
