package util

import (
    "encoding/json"
    "errors"
    "fmt"
    "io/ioutil"
    "log"
    "reflect"
    "strconv"
    "strings"
)

type JsonData = interface{}
type JsonObject = map[string]interface{}
type JsonArray = []interface{}

var ErrGetFromNullObj = errors.New("get attribute from null object")

func LoadJson(filename string) JsonObject {
    data, e2 := ioutil.ReadFile(filename)
    if e2 != nil {
        return nil
    }

    r, err := ByteToObject(data)
    if err != nil {
        r = nil
    }

    return r
}

func ByteToObject(buff []byte) (JsonObject, error) {

    var jsonResult JsonObject
    err := json.Unmarshal(buff, &jsonResult)

    return jsonResult, err
}

func IsJsonObject(json JsonData) bool {
    t := reflect.TypeOf(json)
    return t.Kind() == reflect.Map
}

func Set(json JsonData, path string, value interface{}) {

    var childType map[string]interface{}

    for {
        idx := strings.IndexByte(path, '.')
        if idx > 0 {
            child := GetObject(json, path[:idx], Separator)
            if child == nil {
                childMap := reflect.MakeMap(reflect.TypeOf(childType))
                child = childMap.Interface()
                setDirect(json, path[:idx], child)
            }
            json = child
            path = path[idx+1:]
        } else {
            setDirect(json, path, value)
            return
        }
    }
}

func setDirect(json JsonData, name string, value interface{}) {
    if reflect.ValueOf(json).IsNil() {
        log.Print(json, " is nil, and can't set value. ")
        return
    }

    log.Print(reflect.TypeOf(json), "-->", reflect.TypeOf(value))
    switch reflect.TypeOf(json).Kind() {
    case reflect.Map:
        reflect.ValueOf(json).SetMapIndex(reflect.ValueOf(name), reflect.ValueOf(value))
    default:
        log.Print("Can't set key/value into ", json)
    }
}

func GetObject(json JsonData, path, pathSeparator string) interface{} {
    current := path
    if idx := strings.Index(path, pathSeparator); idx > 0 {
        current = path[0:idx]
    }
    var result interface{}
    if strings.HasSuffix(current, "]") {
        // for array
        start := strings.IndexByte(current, '[')
        if start == -1 {
            fmt.Println(GetMessage1(MSG_OUTPUT_ROWS_PARAM_OF_ARRAY_OR_SLICE_EXPRESSION_ERROR, Language, current[0:start]))
            return nil
        }
        idx, err := strconv.Atoi(current[start+1 : len(current)-1])
        if err != nil {
            fmt.Println(GetMessage1(MSG_OUTPUT_ROWS_PARAM_OF_ARRAY_IDX_NOT_INT_ERROR, Language, current[start+1:len(current)-1]))
            return nil
        }

        subj := GetObject(json, current[0:start], pathSeparator)
        if subj == nil {
            return nil
        }

        result, err = getByIdx(subj, idx, current[0:start])
        if err != nil {
            fmt.Println(err.Error())
            return nil
        }

    } else {
        var err error
        result, err = getByKey(json, current)
        if err != nil {
            fmt.Println(GetMessage1(MSG_OUTPUT_ROWS_PARAM_ERROR, Language, current))
            return nil
        }
    }

    if len(current) == len(path) {
        return result
    } else {
        return GetObject(result, path[len(current)+1:], pathSeparator)
    }
}

func GetString(json JsonData, path string) string {
    data := GetObject(json, path, Separator)
    if data == nil {
        return ""
    }
    switch reflect.TypeOf(data).Kind() {
    case reflect.String:
        return data.(string)
    default:
        return fmt.Sprint(data)
    }
}

func GetInt(json JsonData, path string) int {
    log.Print("Try to get Int from: ", path)
    data := GetObject(json, path, Separator)
    log.Print("The data is: ", data)

    if v, ok := data.(int); ok {
        return v
    }

    switch reflect.TypeOf(data).Kind() {
    case reflect.String:
        if v, err := strconv.Atoi(data.(string)); err != nil {
            return v
        } else {
            log.Println(err)
        }
    }
    return 0
}

func getMapValue(jsonMap map[string]interface{}, key string) (interface{}, error) {
    val, exists := jsonMap[key]

    if !exists {
        return nil, fmt.Errorf("key error: %s not found in object", key)
    }
    return val, nil
}

func getSliceValue(obj interface{}, key string) (interface{}, error) {
    res := []interface{}{}
    for i := 0; i < reflect.ValueOf(obj).Len(); i++ {
        tmp, err := getByIdx(obj, i, "")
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
            if idx >= length {
                if param == "" {
                    return nil, fmt.Errorf(GetMessage(MSG_PARAM_OF_ARRAY_OR_SLICE_OUT_RANGE_ERROR, Language))
                }
                return nil, fmt.Errorf(GetMessage3(MSG_OUTPUT_ROWS_PARAM_OF_ARRAY_OR_SLICE_OUT_RANGE_ERROR, Language, param, strconv.Itoa(length), strconv.Itoa(idx)))
            }
            return reflect.ValueOf(obj).Index(idx).Interface(), nil
        } else {
            // < 0
            _idx := length + idx
            if _idx < 0 {
                if param == "" {
                    return nil, fmt.Errorf(GetMessage(MSG_PARAM_NOT_ARRAY_OR_SLICE_ERROR, Language))
                }
                return nil, fmt.Errorf(GetMessage3(MSG_OUTPUT_ROWS_PARAM_OF_ARRAY_OR_SLICE_OUT_RANGE_ERROR, Language, param, strconv.Itoa(length), strconv.Itoa(idx)))
            }
            return reflect.ValueOf(obj).Index(_idx).Interface(), nil
        }
    default:
        if param == "" {
            return nil, fmt.Errorf(GetMessage(MSG_PARAM_NOT_ARRAY_OR_SLICE_ERROR, Language))
        }
        return nil, fmt.Errorf(GetMessage1(MSG_OUTPUT_ROWS_PARAM_NOT_ARRAY_OR_SLICE_ERROR, Language, param))
    }
}

func ProcessArrayItem(data JsonData, itemHandler func(reflect.Value)) {
    k := reflect.TypeOf(data).Kind()
    if k != reflect.Slice && k != reflect.Array {
        panic("DoArrayLoop without a JsonArray: " + k.String())
    }

    count := reflect.ValueOf(data).Len()
    for i := 0; i < count; i++ {
        itemHandler(reflect.ValueOf(data).Index(i))
    }
}

func DoObjectLoop(data JsonData, f func(key string, value string)) {
    if reflect.TypeOf(data).Kind() != reflect.Map {
        panic("DoObjectLoop without a JsonObject: " + reflect.TypeOf(data).Name())
    }

    // if obj came from stdlib json, its highly likely to be a map[string]interface{}
    // in which case we can save having to iterate the map keys to work out if the
    // key exists
    for _, kv := range reflect.ValueOf(data).MapKeys() {
        key := fmt.Sprint(kv)
        value := fmt.Sprint(reflect.ValueOf(data).MapIndex(kv).Interface())
        f(key, value)
    }

}
