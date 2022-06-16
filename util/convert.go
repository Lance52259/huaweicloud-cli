// Copyright (c) Huawei Technologies Co., Ltd. 2022-2022. All rights reserved.
package util

import (
    "bytes"
    "encoding/json"
    "fmt"
    x2j "github.com/basgys/goxml2json"
    "strconv"
    "strings"
)

// 将字符串转为interface{}类型
func ConvertStrToMap(str string, v interface{}) error {
    var strData = []byte(str)
    err := json.Unmarshal(strData, v)
    if err != nil {
        return err
    }

    return nil
}

// 将interface{}转为字符串类型
func ConvertMapToJsonStr(srcMap interface{}) (string, error) {
    if srcMap == nil {
        return "{}", nil
    }
    jsonStr, err := ToEscapeByte(srcMap)
    if err != nil {
        return NullString, err
    }

    return string(jsonStr), nil
}

// 将interface{}转为[]byte,并对其中的转义符进行替换
func ToEscapeByte(srcMap interface{}) ([]byte, error) {
    jsonBytes, err := json.Marshal(srcMap)
    if err != nil {
        return []byte(NullString), err
    }
    return bytes.ReplaceAll(jsonBytes, []byte("\\\\"), []byte("\\")), nil
}

// 将interface{}转为[]byte,对其中的转义符进行替换,并按指定格式输出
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

// 将interface{}转为[]byte.因结果用于保存到本地,与Unmarshal()方法成对使用,自动修复转义问题,故此时无需对原内容转义
func ToDefaultStyleByte(srcDate interface{}) ([]byte, error) {
    return json.MarshalIndent(srcDate, NullString, Tabs)
}

// 将xml形式的数据转为json形式（obs服务的接口返回为xml形式）
func ConvertXMLtoJson(xmlStr string) (string, error) {
    xml := strings.NewReader(xmlStr)
    jsonStr, err := x2j.Convert(xml)
    if err != nil {
        return NullString, err
    }
    return jsonStr.String(), nil
}

func InterfaceToString(name string, value interface{}) (string, error) {
    if result, ok := value.(string); ok {
        return result, nil
    } else if v, ok := value.(float64); ok {
        return strconv.FormatFloat(v, 'f', -1, 64), nil
    } else if v, ok := value.(bool); ok {
        return strconv.FormatBool(v), nil
    } else if v, ok := value.(int); ok {
        return strconv.Itoa(v), nil
    }
    return NullString, fmt.Errorf(GetMessageWithOneParam(MSG_PARAM_UNKNOW_TYPE_ERROR, name))
}
