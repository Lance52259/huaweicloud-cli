// Copyright (c) Huawei Technologies Co., Ltd. 2021-2021. All rights reserved.
package util

import (
    "bytes"
    "container/list"
    "github.com/stretchr/testify/assert"
    "testing"
)

var testData = []interface{}{
    map[string]interface{}{
        "id":    "0e9fe2442bd84a7a9738becff7b0070a",
        "title": "使用CLI查询华为云用户名下虚拟私有云VPC列表",
    },
    map[string]interface{}{
        "id":    "0e9fe2442bd84a7a9738becff7123456",
        "title": "使用CLI便捷查询ECS规格详情和规格扩展信息列表",
    },
}

func TestGetMaxLen(t *testing.T) {
    var data interface{}
    result := getMaxLen(data)
    assert.Equal(t, 0, result)

    data = "5c016f4d9e7748e59daa733244b7b6ca"
    result = getMaxLen(data)
    assert.Equal(t, 32, result)

    data = map[string]interface{}{
        "agency": map[string]interface{}{
            "description1": "last33测试fd测试测s2ud",
        },
    }
    result = getMaxLen(data)
    assert.Equal(t, 57, result)

    data = []interface{}{
        "使用CLI查询华为云用户名下虚拟私有云VPC列表",
        "使用CLI便捷查询ECS规格详情和规格扩展信息列表",
        "使用CLI便捷重装和切换弹性云服务器系统",
        "使用CLI便捷管理弹性云服务器ECS",
        "使用CLI便捷管理虚拟私有云VPC安全组",
        "使用CLI便捷管理弹性负载均衡ELB",
    }
    result = getMaxLen(data)
    assert.Equal(t, 63, result)
}

func TestGetBasicValueMaxLength(t *testing.T) {
    var data interface{}
    outputInfo := &Output{Format: TableFormat, Query: "profiles[0].name", RowNumber: "aa"}
    lenMap, fields, err := getBasicValueMaxLength(outputInfo, data)
    assert.NotNil(t, err)
    assert.Len(t, lenMap, 0)
    assert.Len(t, fields, 0)

    data = "tee"
    outputInfo = &Output{Format: TableFormat, Query: "profiles[0].name", RowNumber: "false"}
    lenMap, fields, err = getBasicValueMaxLength(outputInfo, data)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.Equal(t, 4, lenMap["name"])
    assert.Equal(t, []string{"name"}, fields)

    data = "testKeyTest"
    outputInfo = &Output{Format: TableFormat, Query: "profiles[0].name", RowNumber: ""}
    lenMap, fields, err = getBasicValueMaxLength(outputInfo, data)
    assert.Nil(t, err)
    assert.Len(t, lenMap, 3)
    assert.Equal(t, []string{TableNum, "name"}, fields)
}

func TestIsMultiField(t *testing.T) {
    data := []string{"id"}
    result := isMultiField(data)
    assert.False(t, result)

    data = []string{TableNum}
    result = isMultiField(data)
    assert.False(t, result)

    data = []string{TableNum, "id"}
    result = isMultiField(data)
    assert.False(t, result)

    data = []string{"id", "name"}
    result = isMultiField(data)
    assert.True(t, result)

    data = []string{TableNum, "id", "name"}
    result = isMultiField(data)
    assert.True(t, result)

    data = []string{"id", "name", "description"}
    result = isMultiField(data)
    assert.True(t, result)
}

func TestGetColumnValueMaxLength(t *testing.T) {
    filterData := []interface{}{
        []interface{}{
            "0e9fe2442bd84a7a9738becff7b0070a",
            "使用CLI查询华为云用户名下虚拟私有云VPC列表",
        },
        []interface{}{
            "0e9fe2442bd84a7a9738becff7123456",
            "使用CLI便捷查询ECS规格详情和规格扩展信息列表",
        },
    }
    outputInfo := &Output{Format: TableFormat, Query: "templates[].id", RowNumber: "aa"}
    maxLengthMap, fields, specialPrint := getColumnValueMaxLength(filterData, outputInfo)
    assert.True(t, specialPrint["isPrintTitle"])
    assert.False(t, specialPrint["isEleTypeMultiple"])
    assert.Len(t, maxLengthMap, 0)
    assert.Len(t, fields, 0)

    outputInfo = &Output{Format: TableFormat, Query: "templates[].id", RowNumber: ""}
    maxLengthMap, fields, specialPrint = getColumnValueMaxLength(filterData, outputInfo)
    assert.False(t, specialPrint["isPrintTitle"])
    assert.False(t, specialPrint["isEleTypeMultiple"])
    assert.Len(t, maxLengthMap, 3)
    assert.NotContains(t, fields, TableNum)

    outputInfo = &Output{Format: TableFormat, Query: "templates[].[id,title]", RowNumber: ""}
    maxLengthMap, fields, specialPrint = getColumnValueMaxLength(filterData, outputInfo)
    assert.False(t, specialPrint["isPrintTitle"])
    assert.False(t, specialPrint["isEleTypeMultiple"])
    assert.Len(t, maxLengthMap, 3)
    assert.NotContains(t, fields, TableNum)

    filterData = append(filterData, "aa")
    maxLengthMap, fields, specialPrint = getColumnValueMaxLength(filterData, outputInfo)
    assert.False(t, specialPrint["isPrintTitle"])
    assert.True(t, specialPrint["isEleTypeMultiple"])
    assert.Len(t, maxLengthMap, 4)
    assert.NotContains(t, fields, TableNum)

    filterData = testData
    outputInfo = &Output{Format: TableFormat, Query: "templates[:2]", RowNumber: ""}
    maxLengthMap, fields, specialPrint = getColumnValueMaxLength(filterData, outputInfo)
    assert.True(t, specialPrint["isPrintTitle"])
    assert.False(t, specialPrint["isEleTypeMultiple"])
    assert.Equal(t, 63, maxLengthMap["title"])
    assert.Len(t, maxLengthMap, 4)
    assert.Equal(t, []string{TableNum, "id", "title"}, fields)
}

func TestGetMapElementValueMaxLength(t *testing.T) {
    mapData := map[string]interface{}{
        "id":                    "0e9fe2442bd84a7a9738becff7123456",
        "name":                  "vpc_20210817174112",
        "description":           "",
        "status":                "OK",
        "enterprise_project_id": 0,
    }
    outputInfo := &Output{Format: TableFormat, Query: "vpcs[1]", RowNumber: "aa"}
    maxLengthMap, fields, err := getMapElementValueMaxLength(mapData, outputInfo)
    assert.NotNil(t, err)
    assert.Len(t, maxLengthMap, 0)
    assert.Len(t, fields, 0)

    outputInfo = &Output{Format: TableFormat, Query: "vpcs[1]", RowNumber: "false"}
    maxLengthMap, fields, err = getMapElementValueMaxLength(mapData, outputInfo)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.Equal(t, 21, maxLengthMap["enterprise_project_id"])
    assert.Len(t, maxLengthMap, 6)
    assert.Equal(t, []string{"description", "enterprise_project_id", "id", "name", "status"}, fields)

    outputInfo = &Output{Format: TableFormat, Query: "vpcs[1]", RowNumber: ""}
    maxLengthMap, fields, err = getMapElementValueMaxLength(mapData, outputInfo)
    assert.Nil(t, err)
    assert.Equal(t, 21, maxLengthMap["enterprise_project_id"])
    assert.Len(t, maxLengthMap, 7)
    assert.Equal(t, []string{TableNum, "description", "enterprise_project_id", "id", "name", "status"}, fields)
}

func TestHandleRowNumber(t *testing.T) {
    outputInfo := &Output{Format: TableFormat, Query: "vpcs[1]", RowNumber: ""}
    fields, err := handleRowNumber(outputInfo)
    assert.Nil(t, err)
    assert.Equal(t, []string{TableNum}, fields)

    outputInfo = &Output{Format: TableFormat, Query: "vpcs[1]", RowNumber: "aa"}
    fields, err = handleRowNumber(outputInfo)
    assert.NotNil(t, err)
    assert.Len(t, fields, 0)

    outputInfo = &Output{Format: TableFormat, Query: "vpcs[1]", RowNumber: "true"}
    fields, err = handleRowNumber(outputInfo)
    assert.Nil(t, err)
    assert.Len(t, fields, 1)

    outputInfo = &Output{Format: TableFormat, Query: "vpcs[1]", RowNumber: "false"}
    fields, err = handleRowNumber(outputInfo)
    assert.Nil(t, err)
    assert.Len(t, fields, 0)
}

func TestGetRowValueOfBasicTypeData(t *testing.T) {
    lineCols := list.New()
    err := tableHeaderAssemble(lineCols, []string{TableNum, "id"}, 120, QueryWithCli)
    assert.Nil(t, err)
    if err != nil {
        return
    }

    rowParam := RowDefinition{
        cols:  lineCols,
        value: "0e9fe2442bd84a7a9738becff7b0070a",
        num:   1,
        colLen: map[string]int{
            "id":     32,
            TableNum: 3,
        },
    }
    result := getRowValue(rowParam)
    assert.Len(t, result, 2)
    assert.Equal(t, "1", result[0])
    assert.Equal(t, "0e9fe2442bd84a7a9738becff7b0070a", result[1])
}

func TestGetRowValueOfSliceTypeData(t *testing.T) {
    lineCols := list.New()
    err := tableHeaderAssemble(lineCols, []string{TableNum, "name", "routes"}, 120, QueryWithCli)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    rowParam := RowDefinition{
        cols: lineCols,
        value: []interface{}{
            "vpc_20210818091247",
            []interface{}{
                map[string]interface{}{
                    "destination": "0.0.0.0/0",
                },
            },
        },
        num: 2,
        colLen: map[string]int{
            "name":   18,
            TableNum: 3,
            "routes": 51,
        },
    }
    result := getRowValue(rowParam)
    assert.Len(t, result, 3)
    assert.Equal(t, "2", result[0])
    assert.Equal(t, "[map[destination:0.0.0.0/0]]", result[2])
}

func TestGetRowValueOfMapData(t *testing.T) {
    lineCols := list.New()
    err := tableHeaderAssemble(lineCols, []string{TableNum, "description", "detail_url", "id", "title"}, 120, QueryWithCli)
    assert.Nil(t, err)
    if err != nil {
        return
    }

    rowParam := RowDefinition{
        cols: lineCols,
        value: map[string]interface{}{
            "description": "",
            "detail_url":  "codelabs/samples/0e9fe2442bd84a7a9738becff7b0070a",
            "id":          "0e9fe2442bd84a7a9738becff7b0070a",
            "title":       "使用CLI查询华为云用户名下虚拟私有云VPC列表",
        },
        num: 1,
        colLen: map[string]int{
            "id":          32,
            TableNum:      3,
            "description": 11,
            "title":       30,
            "detail_url":  86,
        },
    }
    result := getRowValue(rowParam)
    assert.Len(t, result, 5)
    assert.Equal(t, "1", result[0])
    assert.Equal(t, "使用CLI查询华为云用户名下虚拟\n私有云VPC列表", result[4])
}

func TestIsBasicTypeValue(t *testing.T) {
    var data interface{}
    data = "123"
    assert.True(t, isBasicTypeValue(data))
    data = true
    assert.True(t, isBasicTypeValue(data))
    data = map[string]int{"id": 32}
    assert.False(t, isBasicTypeValue(data))
    data = []string{"aa", "bb"}
    assert.False(t, isBasicTypeValue(data))
}

func TestFormatOutput(t *testing.T) {
    var write = new(bytes.Buffer)
    outputInfo := &Output{Format: JsonFormat}
    data := `{"vpcs":[{"i`
    FormatOutput(outputInfo, data, write)
    assert.Equal(t, write.String(), "{\"vpcs\":[{\"i\n")

    write.Reset()
    data = `{"vpcs":[{"id":"002d3ba2-1de6-4144-93cd-9391b3040e11","name":"vpc_20210707143342","description":"","cidr":"192.168.0.0/16","status":"OK","routes":[],"enterprise_project_id":"0"},{"id":"fa8ef900-5c9a-4a61-8866-3faccfc45209","name":"vpc_20210817174142","description":"","cidr":"192.168.0.0/16","status":"OK","routes":[],"enterprise_project_id":"0"},{"id":"fe2df263-59af-45db-a605-2409a8965198","name":"vpc_20210817173903","description":"","cidr":"192.168.0.0/16","status":"OK","routes":[],"enterprise_project_id":"0"}]}`
    FormatPrintJsonResult(data, write)
    expect := write.String()
    write.Reset()
    FormatOutput(outputInfo, data, write)
    assert.Equal(t, write.String(), expect)

    write.Reset()
    outputInfo.Query = "vpcs[:2].id"
    FormatOutput(outputInfo, data, write)
    expect = "[\n  \"002d3ba2-1de6-4144-93cd-9391b3040e11\",\n  \"fa8ef900-5c9a-4a61-8866-3faccfc45209\"\n]\n"
    assert.Equal(t, write.String(), expect)

    write.Reset()
    outputInfo.Format = TsvFormat
    FormatOutput(outputInfo, data, write)
    assert.Contains(t, write.String(), "002d3ba2-1de6-4144-93cd-9391b3040e11	fa8ef900-5c9a-4a61-8866-3faccfc45209")

    write.Reset()
    outputInfo.Query = ""
    FormatOutput(outputInfo, data, write)
    assert.Contains(t, write.String(), "VPCS	192.168.0.0/16		0	fa8ef900-5c9a-4a61-8866-3faccfc45209	vpc_20210817174142	OK")

    write.Reset()
    outputInfo.Format = TableFormat
    outputInfo.Query = "vpcs[1].routes"
    FormatOutput(outputInfo, data, write)
    assert.Contains(t, write.String(), NullString)
}

func TestGetNonKeyDataWides(t *testing.T) {
    wideMap, fields := getNonKeyDataWides(testData)
    assert.Len(t, fields, 1)
    assert.Equal(t, 110, wideMap["lineLen"])

    testParam := []interface{}{
        []interface{}{
            "routes",
            "success",
        },
        []interface{}{
            "resource",
            123,
        },
    }
    wideMap, fields = getNonKeyDataWides(testParam)
    assert.Len(t, fields, 2)
    assert.Equal(t, 15, wideMap["lineLen"])
}
