// Package util
// Copyright (c) Huawei Technologies Co., Ltd. 2022-2023. All rights reserved.
package util

import (
	"bytes"
	"encoding/json"
	"github.com/clbanning/mxj/v2/x2j"
	"strconv"
)

// ConvertStrToMap 将字符串转为interface{}类型
func ConvertStrToMap(str string, v interface{}) error {
	return json.Unmarshal([]byte(str), v)
}

// ConvertMapToJsonStr 将interface{}转为字符串类型
func ConvertMapToJsonStr(srcMap interface{}) (string, error) {
	if srcMap == nil {
		return EmptyMap, nil
	}
	jsonStr, err := ToEscapeByte(srcMap)
	if err != nil {
		return NullString, err
	}

	return string(jsonStr), nil
}

// ToEscapeByte 将interface{}转为[]byte,并对其中的转义符进行替换
func ToEscapeByte(srcMap interface{}) ([]byte, error) {
	jsonBytes, err := json.Marshal(srcMap)
	if err != nil {
		return []byte(NullString), err
	}
	return bytes.ReplaceAll(jsonBytes, []byte("\\\\"), []byte("\\")), nil
}

// ToEscapeByteWithIndent 将interface{}转为[]byte,对其中的转义符进行替换,并按指定格式输出
func ToEscapeByteWithIndent(srcMap interface{}, prefix, indent string) ([]byte, error) {
	jsonBytes, err := ToEscapeByte(srcMap)
	if err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	err = json.Indent(&buf, jsonBytes, prefix, indent)
	if err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// ToDefaultStyleByte 将interface{}转为[]byte.因结果用于保存到本地,与Unmarshal()方法成对使用,自动修复转义问题,故此时不必对原内容转义
func ToDefaultStyleByte(srcDate interface{}) ([]byte, error) {
	return json.MarshalIndent(srcDate, NullString, Tabs)
}

// ConvertXMLtoJson 将xml形式的数据转为json形式
func ConvertXMLtoJson(xmlStr string) (string, error) {
	jsonStr, err := x2j.XmlToJson([]byte(xmlStr), false)
	if err != nil {
		return NullString, err
	}
	return string(jsonStr), nil
}

func InterfaceToString(name string, value interface{}) (string, error) {
	if s, ok := value.(string); ok {
		return s, nil
	} else if f, ok := value.(float64); ok {
		return strconv.FormatFloat(f, 'f', -1, 64), nil
	} else if b, ok := value.(bool); ok {
		return strconv.FormatBool(b), nil
	} else if i, ok := value.(int); ok {
		return strconv.Itoa(i), nil
	}
	return NullString, UseTagError(GetMessageWithOneParam(MSG_PARAM_UNKNOW_TYPE_ERROR, name))
}

// EscapeQueryParam 对query参数url编码
func EscapeQueryParam(service string) string {
	return escape(service)
}

// 处理url编码
func escape(str string) string {
	hexCount := 0
	for i := range str {
		if !unescapeByte(str[i]) {
			hexCount++
		}
	}

	if hexCount == 0 {
		return str
	}

	newBytes := make([]byte, len(str)+2*hexCount)
	j := 0
	for i := range str {
		if unescapeByte(str[i]) {
			newBytes[j] = str[i]
			j++
		} else {
			newBytes[j] = '%'
			newBytes[j+1] = "0123456789ABCDEF"[str[i]>>4]
			newBytes[j+2] = "0123456789ABCDEF"[str[i]&15]
			j += 3
		}
	}
	return string(newBytes)
}

func unescapeByte(b byte) bool {
	return isAlphaNumeric(b) || isCommonSymbol(b)
}

// 判断当前字符是字母或数字
func isAlphaNumeric(b byte) bool {
	// a - z、A - Z、0 - 9不编码
	return ('a' <= b && b <= 'z') || ('A' <= b && b <= 'Z') || ('0' <= b && b <= '9')
}

// 判断当前字符是否属于以下不需编码的字符
func isCommonSymbol(b byte) bool {
	return b == '_' || b == '-' || b == '~' || b == '.'
}
