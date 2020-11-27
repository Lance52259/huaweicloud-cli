// Copyright (c) Huawei Technologies Co., Ltd. 2020-2020. All rights reserved.
package util

import (
    "errors"
    "fmt"
    "reflect"
    "strconv"
    "strings"
)

type JsonData = interface{}

var ErrGetFromNullObj = errors.New("get attribute from null object")

// 返回object形式的指定位置的值
func GetObject(json JsonData, path, pathSeparator string) interface{} {
    current := path
    if idx := strings.Index(path, pathSeparator); idx > 0 {
        current = path[0:idx]
    }
    var result interface{}
    if strings.HasSuffix(current, "]") {
        start := strings.IndexByte(current, '[')
        if start == -1 {
            UseError.Errorln(GetMessageWithOneParam(MSG_OUTPUT_ROWS_PARAM_OF_ARRAY_OR_SLICE_EXPRESSION_ERROR, Language, current[0:start]))
            return nil
        }
        idx, err := strconv.Atoi(current[start+1 : len(current)-1])
        if err != nil {
            UseError.Errorln(GetMessageWithOneParam(MSG_OUTPUT_ROWS_PARAM_OF_ARRAY_IDX_NOT_INT_ERROR, Language, current[start+1:len(current)-1]))
            return nil
        }
        subj := GetObject(json, current[0:start], pathSeparator)
        if subj == nil {
            return nil
        }
        result, err = getByIdx(subj, idx, current[0:start])
        if err != nil {
            UseError.Errorln(err.Error())
            return nil
        }
    } else {
        var err error
        result, err = getByKey(json, current)
        if err != nil {
            UseError.Errorln(GetMessageWithOneParam(MSG_OUTPUT_ROWS_PARAM_ERROR, Language, current))
            return nil
        }
    }
    if len(current) == len(path) {
        return result
    } else {
        return GetObject(result, path[len(current)+1:], pathSeparator)
    }
}

// 返回string形式的指定位置的值
func GetString(json JsonData, path string) string {
    data := GetObject(json, path, Separator)
    if data == nil {
        return NullString
    }
    switch reflect.TypeOf(data).Kind() {
    case reflect.String:
        return data.(string)
    default:
        return fmt.Sprint(data)
    }
}

func getMapValue(jsonMap map[string]interface{}, key string) (interface{}, error) {
    val, exists := jsonMap[key]

    if !exists {
        return nil, fmt.Errorf("key error: %s not found in object", key)
    }
    return val, nil
}

func getSliceValue(obj interface{}, key string) (interface{}, error) {
    var res []interface{}
    for i := 0; i < reflect.ValueOf(obj).Len(); i++ {
        tmp, err := getByIdx(obj, i, NullString)
        if err != nil {
            return res, nil
        }
        if v, err := getByKey(tmp, key); err == nil {
            res = append(res, v)
        }
    }
    return res, nil
}

func getByKey(obj interface{}, key string) (interface{}, error) {
    if reflect.TypeOf(obj) == nil {
        return nil, ErrGetFromNullObj
    }
    switch reflect.TypeOf(obj).Kind() {

    case reflect.Map:
        // if obj came from stdlib json, its highly likely to be a map[string]interface{}
        // in which case we can save having to iterate the map keys to work out if the
        // key exists
        if jsonMap, ok := obj.(map[string]interface{}); ok {
            return getMapValue(jsonMap, key)
        }
        for _, kv := range reflect.ValueOf(obj).MapKeys() {
            kt := fmt.Sprint(kv)
            if kt == key {
                return reflect.ValueOf(obj).MapIndex(kv).Interface(), nil
            }
        }

        return nil, fmt.Errorf("key error: %s not found in object", key)
    case reflect.Slice:
        // slice we should get from all objects in it.
        return getSliceValue(obj, key)
    default:
        return nil, fmt.Errorf("object is not map")
    }
}

func getByIdx(obj interface{}, idx int, param string) (interface{}, error) {
    switch reflect.TypeOf(obj).Kind() {
    case reflect.Slice:
        length := reflect.ValueOf(obj).Len()
        if idx >= 0 {
            if idx < length {
                return reflect.ValueOf(obj).Index(idx).Interface(), nil
            }

            if param == NullString {
                return nil, fmt.Errorf(GetMessageWithTwoParam(MSG_PARAM_OF_ARRAY_OR_SLICE_OUT_RANGE_ERROR, Language, strconv.Itoa(length), strconv.Itoa(idx)))
            }
            return nil, fmt.Errorf(GetMessageWithThreeParam(MSG_OUTPUT_ROWS_PARAM_OF_ARRAY_OR_SLICE_OUT_RANGE_ERROR, Language, param, strconv.Itoa(length), strconv.Itoa(idx)))
        } else {
            // 当_idx小于零时
            _idx := length + idx
            if _idx >= 0 {
                return reflect.ValueOf(obj).Index(_idx).Interface(), nil
            }

            if param == NullString {
                return nil, fmt.Errorf(GetMessageWithTwoParam(MSG_PARAM_OF_ARRAY_OR_SLICE_OUT_RANGE_ERROR, Language, strconv.Itoa(length), strconv.Itoa(idx)))
            }
            return nil, fmt.Errorf(GetMessageWithThreeParam(MSG_OUTPUT_ROWS_PARAM_OF_ARRAY_OR_SLICE_OUT_RANGE_ERROR, Language, param, strconv.Itoa(length), strconv.Itoa(idx)))

        }
    default:
        if param == NullString {
            return nil, fmt.Errorf(GetMessage(MSG_PARAM_NOT_ARRAY_OR_SLICE_ERROR, Language))
        }
        return nil, fmt.Errorf(GetMessageWithOneParam(MSG_OUTPUT_ROWS_PARAM_NOT_ARRAY_OR_SLICE_ERROR, Language, param))
    }
}
