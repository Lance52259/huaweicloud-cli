// Package common
// Copyright (c) Huawei Technologies Co., Ltd. 2023-2023. All rights reserved.
package common

import (
	"hwcloudcli/util"
	"strings"
)

type (
	InnerParam struct {
		Name             []string      `json:"Name,omitempty"`             // API参数名以"."分割的切片,用于区分参数名中自带的"."
		Required         bool          `json:"Required"`                   // 是否必填
		Position         string        `json:"Position,omitempty"`         // 参数位置 head/path/query/formData/cookie/body
		ParamType        string        `json:"ParamType,omitempty"`        // 参数类型 string/integer/number/float/boolean/array/object/file
		Usage            string        `json:"Usage"`                      // 使用说明
		Default          interface{}   `json:"Default,omitempty"`          // 默认值
		EnumValue        []interface{} `json:"EnumValue,omitempty"`        // 枚举值
		MinLength        float64       `json:"MinLength,omitempty"`        // string 类型 字符串最小长度
		MaxLength        float64       `json:"MaxLength,omitempty"`        // string 类型 字符串最大长度
		MinItems         float64       `json:"MinItems,omitempty"`         // array 类型 数组成员的最小个数
		MaxItems         float64       `json:"MaxItems,omitempty"`         // array 类型 数组成员的最大个数
		Minimum          float64       `json:"Minimum,omitempty"`          // integer 类型 整型最小数值
		Maximum          float64       `json:"Maximum,omitempty"`          // integer 类型 整型最大数值
		Pattern          string        `json:"Pattern,omitempty"`          // string 类型 校验规则
		SpecType         string        `json:"SpecType,omitempty"`         // string 类型 标识当前参数是oneOf/allOf/anyOf之一
		CollectionFormat string        `json:"CollectionFormat,omitempty"` // 2.0数组类型的格式
		Style            string        `json:"Style,omitempty"`            // 3.0数组类型的格式
		Format           string        `json:"Format,omitempty"`           // 参数的特殊格式
		Explode          bool          `json:"Explode,omitempty"`          // 3.0数组的每个值是否生成单独的参数
		IsPlaceholder    bool          `json:"IsPlaceholder,omitempty"`    // 参数可能未命名,此处保留参数的引用对象的名称,在参数名称为空时,将其作为参数名
		LastMatched      LastMatched   `json:"-"`                          // 获取与当前入参关联的API参数:“完全匹配”优先,多个“部分匹配”的情况下,取第一个;匹配成功后将当前入参赋值给API的LastMatched,用于自动补全和校验必填参数的逻辑
	}

	LastMatched struct {
		Total   []string
		Partial []string
	}
)

func (ip InnerParam) GetParamName() string {
	return strings.Join(ip.Name, util.Separator)
}
