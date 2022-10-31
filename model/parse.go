// Copyright (c) Huawei Technologies Co., Ltd. 2022-2022. All rights reserved.
package model

import (
	"encoding/xml"
	"fmt"
	"hwcloudcli/config"
	"hwcloudcli/meta"
	"hwcloudcli/util"
	"reflect"
	"strings"
)

type ApiRequestBodyMap map[string]interface{}

type ApiRequestBodyItem []interface{}

type xmlMapEntry struct {
	XMLName xml.Name
	Value   string `xml:",chardata"`
}

// 将Map序列化为XML格式的字符串
func (bodyMap ApiRequestBodyMap) MarshalXML(e *xml.Encoder, startElement xml.StartElement) error {
	if len(bodyMap) == 0 {
		return nil
	}
	err := e.EncodeToken(startElement)
	if err != nil {
		return err
	}
	for k, v := range bodyMap {
		switch reflect.TypeOf(v).Kind() {
		case reflect.Map:
			bodies, ok := v.(map[string]interface{})
			if !ok {
				continue
			}
			ps := xml.StartElement{Name: xml.Name{Local: k}}
			err = ApiRequestBodyMap(bodies).MarshalXML(e, ps)
			if err != nil {
				return err
			}
		case reflect.Slice, reflect.Array:
			bodies, ok := v.([]interface{})
			if !ok {
				continue
			}
			ps := xml.StartElement{Name: xml.Name{Local: k}}
			err = ApiRequestBodyItem(bodies).MarshalXML(e, ps)
			if err != nil {
				return err
			}
		default:
			valueStr, err := util.InterfaceToString(k, v)
			if err != nil {
				return err
			}
			err = e.Encode(xmlMapEntry{XMLName: xml.Name{Local: k}, Value: valueStr})
			if err != nil {
				return err
			}
		}

	}
	return e.EncodeToken(startElement.End())
}

// 将数组序列化为XML格式的字符串
func (bodyItem ApiRequestBodyItem) MarshalXML(encoder *xml.Encoder, startElement xml.StartElement) error {
	if len(bodyItem) == 0 {
		return nil
	}
	err := encoder.EncodeToken(startElement)
	if err != nil {
		return err
	}
	for _, v := range bodyItem {
		switch reflect.TypeOf(v).Kind() {
		case reflect.Map:
			bodies, ok := v.(map[string]interface{})
			if !ok {
				continue
			}
			ps := xml.StartElement{Name: xml.Name{Local: startElement.Name.Local}}
			err = ApiRequestBodyMap(bodies).MarshalXML(encoder, ps)
			if err != nil {
				return err
			}
		case reflect.Slice, reflect.Array:
			bodies, ok := v.([]interface{})
			if !ok {
				continue
			}
			ps := xml.StartElement{Name: xml.Name{Local: startElement.Name.Local}}
			err = ApiRequestBodyItem(bodies).MarshalXML(encoder, ps)
			if err != nil {
				return err
			}
		default:
			valueStr, err := util.InterfaceToString(startElement.Name.Local, v)
			if err != nil {
				return err
			}
			err = encoder.Encode(xmlMapEntry{XMLName: xml.Name{Local: startElement.Name.Local}, Value: valueStr})
			if err != nil {
				return err
			}
		}

	}

	return encoder.EncodeToken(startElement.End())
}

// 判断当前调用的接口是否是特殊接口
func IsSpecialServiceApi(service, operation string) (regionConflictApi, customizeBodyApi bool) {
	operate := service + util.RefSeparator + operation
	for _, regionConflictApi := range regionConflictApis {
		if len(regionConflictApi) >= len(operate) && strings.EqualFold(regionConflictApi[:len(operate)], operate) {
			if len(regionConflictApi) == len(operate) || regionConflictApi[len(operate)] == '/' {
				return true, false
			}
		}
	}
	for _, customizeBodyApi := range customizeBodyApis {
		if len(customizeBodyApi) >= len(operate) && strings.EqualFold(customizeBodyApi[:len(operate)], operate) {
			if len(customizeBodyApi) == len(operate) || customizeBodyApi[len(operate)] == '/' {
				return true, true
			}
		}
	}
	return false, false
}

// 交互，让用户判断当前参数是系统参数/接口参数/同时为系统参数&接口参数
func IsInCustomizeBody(paramValue *meta.InputParamValue, paramKey string, isCustomize bool) error {
	var inputStr string
	if isCustomize {
		util.WarnWithOutLineWrap(util.GetMessageWithFourParam(util.MSG_PARAMETER_POSITION_WITH_CUSTOMIZE_CONFIRM_TIP, util.CliName, paramKey, util.ParamPrefix+paramKey, util.CliName))
	} else {
		util.WarnWithOutLineWrap(util.GetMessageWithFourParam(util.MSG_PARAMETER_POSITION_CONFIRM_TIP, util.CliName, paramKey, util.ParamPrefix+paramKey, util.CliName))
	}

	if _, err := fmt.Scanln(&inputStr); err != nil {
		return util.UseTagError(err)
	}
	return handleParamType(paramValue, strings.TrimSpace(inputStr), paramKey)
}

// 根据用户交互选择的参数类型（系统参数/API参数/兼为两者）进行处理
func handleParamType(paramValue *meta.InputParamValue, inputStr string, paramKey string) error {
	if strings.EqualFold(inputStr, aTip) {
		util.Warnln(util.GetMessageWithTwoParam(util.MSG_AVOID_INTERACTION_CHANGE_PARAM_TIP, util.ParamPrefix+config.ReservedParamLib[paramKey], util.ParamPrefix+paramKey))
		paramValue.ParamType = meta.SystemTypeParam
		return nil
	}
	if strings.EqualFold(inputStr, bTip) {
		if paramKey != config.JsonInput {
			if util.IsECloudEnvironment() {
				util.Warnln(util.GetMessage(util.MSG_JSONINPUT_INVOKE_TIP_FOR_ECLOUD))
			} else {
				util.Warnln(util.GetMessageWithOneParam(util.MSG_JSONINPUT_INVOKE_TIP, util.GetSupportUrl(util.JsonInputSupport)))
			}
		}
		paramValue.ParamType = meta.ApiTypeParam
		return nil
	}
	if strings.EqualFold(inputStr, cTip) {
		util.Warnln(util.GetMessageWithOneParam(util.MSG_AVOID_INTERACTION_ADD_PARAM_TIP, util.ParamPrefix+config.ReservedParamLib[paramKey]+util.EqualSign+paramValue.Value))
		paramValue.ParamType = meta.SysAndApiTypeParam
		return nil
	}
	return util.UseTagError(util.GetMessage(util.MSG_INVALID_PARAMETER))
}

// 根据command.customProfile解析获取custom的参数值
func (ctx *Context) ParseCustomParamValue(paramValue *meta.InputParamValue, paramKey string) error {
	if paramValue.HasParsed {
		return nil
	}
	if paramValue.IsCustom {
		err := ctx.Command.SetApiCustomProfile(ctx.InputParams, paramKey)
		if err != nil {
			return util.ResetErrorMessage(err, util.GetMessageWithTwoParam(util.MSG_CUSTOM_PARAM_PARSE_ERROR, paramKey, err.Error()))
		}
		err = config.GetCustomParamValue(*(ctx.Command.Conf.CustomProfile), paramKey, paramValue)
		if err != nil {
			return err
		}
	}
	paramValue.HasParsed = true
	return nil
}
