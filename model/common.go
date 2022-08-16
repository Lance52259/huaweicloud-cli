// Copyright (c) Huawei Technologies Co., Ltd. 2022-2022. All rights reserved.
package model

import (
	"hwcloudcli/config"
	"hwcloudcli/meta"
	"hwcloudcli/util"
	"strings"
)

func setParamValueType(paramValue *meta.UserParamValue, systemParam bool, sysAndApi bool) {
	if systemParam {
		paramValue.ParamType = meta.SystemTypeParam
	} else if sysAndApi {
		paramValue.ParamType = meta.SysAndApiTypeParam
	} else {
		paramValue.ParamType = meta.ApiTypeParam
	}
}

// debug模式下构造请求体时，对敏感/加密custom参数匿名处理
func ValueForDebug(param *meta.UserParamValue) string {
	if param.IsEncrypt {
		return util.AnonymousString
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

// 格式化输出：表格打印或json打印
func ProcessOutput(body string, cliContext *Context) {
	if len(body) == 0 {
		return
	}
	if cliContext.Command.Output.QueryOutput != nil {
		util.FormatOutput(cliContext.Command.Output.QueryOutput, body, cliContext.Write)
	} else if cliContext.Command.Output.OutputFormat == util.TableFormat {
		util.TableOutput(body, cliContext.Command.Output)
	} else {
		util.PrintPrettyJson(cliContext.Command.Output, body, cliContext.Write)
	}
}

func GetServiceName(service string) string {
	var name string
	if strings.Contains(service, util.OneSpaceStr) {
		arr := strings.Split(service, util.OneSpaceStr)
		for i := 0; i < len(arr); i++ {
			name += arr[i]
			if i != len(arr)-1 {
				name += "%20"
			}
		}
	} else {
		name = service
	}
	return name
}

// 提示不正确的参数列表,默认提示前三个,超过的用...代替
func BuildInvalidParamMess(userParams meta.UserParams) string {
	var param string
	var index int
	for paramKey := range userParams {
		param += paramKey
		index++
		if index < config.DefaultWrongParamNumInMess {
			param += util.Comma
		} else if len(userParams) > config.DefaultWrongParamNumInMess {
			param += config.Ellipsis
			return param
		}
	}
	return strings.TrimSuffix(param, util.Comma)
}

// 设置用户数据目录,语言,元数据使用模式
func SetDefaultPathLanguageMataMode(command *Command) error {
	if err := meta.SetDefaultPath(); err != nil {
		return err
	}
	SetLanguageAndMetaMode(command)
	meta.SetMetadataPath(command.Conf.Offline)
	return nil
}

// 设置语言,元数据使用模式
func SetLanguageAndMetaMode(command *Command) {
	conf, err := config.GetConfiguration()
	if err != nil {
		command.Conf.Language = config.GetLangByZone()
		command.Conf.Offline = config.GetOfflineByRegion()
		command.Conf.ConfigureErr = err
		return
	}
	command.Conf.Configuration = conf
	if util.IsElemInSlice(conf.Language, config.LangList) {
		command.Conf.Language = conf.Language
	} else {
		command.Conf.Language = config.GetLangByZone()
	}
	if util.IsElemInSlice(conf.Offline, config.OfflineList) {
		command.Conf.Offline = conf.Offline
	} else {
		command.Conf.Offline = config.GetOfflineByRegion()
	}
	util.SetMessageDict(command.Conf.Language)
}
