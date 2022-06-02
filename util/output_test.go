// Copyright (c) Huawei Technologies Co., Ltd. 2020-2022. All rights reserved.
package util

import (
    "container/list"
    "fmt"
    "github.com/stretchr/testify/assert"
    "strings"
    "testing"
)

var (
    paramMap1 = map[string]interface{}{
        "enterprise_project_id": "0",
        "id":                    "572f8f24-b416-4e75-9664-b6d992ca2907",
        "name":                  "vpcTemp",
        "status":                "OK",
    }
    paramMap2 = map[string]interface{}{
        "enterprise_project_id": "0",
        "id":                    "8ebec58f-e06c-4bba-865c-ce8383df85c7",
        "name":                  "amber",
        "status":                "OK",
    }
    paramMap3 = map[string]interface{}{
        "enterprise_project_id": "0",
        "id":                    "dea077a2-2454-4830-96b8-4bcf29bbc04f",
        "name":                  "vpc-default",
        "status":                "OK",
    }
)

func TestDuplicate(t *testing.T) {
    var r = 'a'
    result := duplicate(r, 6)
    assert.Equal(t, "aaaaaa", result)
}

func TestAlignCellOfTable(t *testing.T) {
    result := alignCellOfTable("id", AlignCentre, 3)
    assert.Equal(t, "id ", result)

    result = alignCellOfTable("NO.", AlignCentre, 3)
    assert.Equal(t, "NO.", result)

    result = alignCellOfTable("CreationDate", AlignCentre, 24)
    assert.Equal(t, "      CreationDate      ", result)

    result = alignCellOfTable("StorageClassNameOfSafe", AlignCentre, 20)
    assert.Equal(t, "StorageClassNameOfSa\nfe", result)

    result = alignCellOfTable("a还是dsvg.低b阿斯.顿t是多少封.杀封l杀发khj射点,发射点e发dh射sg点发khj射点,发", AlignCentre, 77)
    assert.Equal(t, "a还是dsvg.低b阿斯.顿t是多少封.杀封l杀发khj射点,发射点e发dh射sg点发khj射点,发 ", result)

    result = alignCellOfTable("射点e发khj射点,发射点e", AlignCentre, 77)
    assert.Equal(t, "                           射点e发khj射点,发射点e                            ", result)
}

func TestGetPadding(t *testing.T) {
    result := getPadding(AlignCentre, 5, 3)
    assert.Equal(t, 1, result)

    result = getPadding(alignLeft, 5, 3)
    assert.Equal(t, 0, result)

    result = getPadding(alignRight, 5, 3)
    assert.Equal(t, 2, result)
}

func TestSplitValue(t *testing.T) {
    value := "f5283fc1576dREsdADME.mdREsdfADMsdE.mdREsdgADME.mdREsdgADME.mdREADME.mdREADME.mdRsdgEADME.mdREADME.md04ee7b7073a7a346714f7"
    str := splitValue(value, 10)
    assert.Len(t, str, 13)
}

func TestGetColWides(t *testing.T) {
    wideMap := map[string]int{
        "Name":         4,
        "CreationDate": 24,
        "Location":     10,
        "lineLen":      38,
    }
    resultMap := getColWides(wideMap, 120)
    delete(wideMap, "lineLen")
    assert.Equal(t, wideMap, resultMap)

    wideMap = map[string]int{
        "Name":         3,
        "CreationDate": 240,
        "Location":     10,
        "lineLen":      253,
    }
    resultMap = getColWides(wideMap, 120)
    assert.Equal(t, 100, resultMap["CreationDate"])
}

func TestSubstrByByte(t *testing.T) {
    value := "a还是dsvg.低b阿斯.顿t是多少封.杀封l杀发khj射点,发射点e发dh射sg点发khj射点,发射点e发khj射点,发射点e"
    result := substrByByte(value, 77)
    str := "a还是dsvg.低b阿斯.顿t是多少封.杀封l杀发khj射点,发射点e发dh射sg点发khj射点,发"
    assert.Equal(t, result, str)

    value = "你花松平定吉萨大沙地哦啥还是滴哦乌黑柔儿无人问津看蔷薇科外婆覅的某品牌覅个人欧珀二五额方式"
    result = substrByByte(value, 77)
    str = "你花松平定吉萨大沙地哦啥还是滴哦乌黑柔儿无人问津看蔷薇科外婆覅的某品牌覅个人"
    assert.Equal(t, result, str)

    value = "aasfdasdfafdsafsdfewstwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwsdddddffffffffffffffffffffffffffffffrdwwwwwwwee"
    result = substrByByte(value, 77)
    str = "aasfdasdfafdsafsdfewstwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwsdddddffffffffffffffff"
    assert.Equal(t, result, str)

}

func TestPrintTableBody(t *testing.T) {
    columns := []Column{
        {
            Name:    "NO.",
            ColPath: "@index",
            Align:   AlignCentre,
            Width:   3,
            Max:     0,
        },
        {
            Name:    "domainId",
            ColPath: "{{this.domainId}}",
            Align:   AlignCentre,
            Width:   9,
            Max:     0,
        },
        {
            Name:    "readTimeout",
            ColPath: "{{this.readTimeout}}",
            Align:   AlignCentre,
            Width:   9,
            Max:     0,
        },
    }
    cols := list.New()
    for index := 0; index < len(columns); index++ {
        column := columns[index]
        cols.PushBack(&column)
    }
    row := []string{"1", "38735671c\n2*******5\n1*******e\n81228", "10"}
    frameLines := [2]strings.Builder{}
    writeString(&frameLines[0], "+---+---------+---------+")
    fmt.Println(frameLines[0].String())
    printTableBody(cols, row, frameLines)
    fmt.Println(frameLines[0].String())
    assert.True(t, true)
}

func TestGetSpecifiedValueForTable(t *testing.T) {
    var val []interface{}
    val = append(val, paramMap1, paramMap2, paramMap3)
    var param = map[string]interface{}{
        "vpcs": val,
    }
    if _, err := getSpecifiedValueForTable("vpcs[0,2]", param, "output-rows"); err != nil {
        assert.Equal(t, GetMessageWithOneParam(MSG_OUTPUT_ROWS_SYNTAX_ERROR, "output-rows"), err.Error())
    }
    _, err := getSpecifiedValueForTable("vpcs[12]", param, "output-rows")
    assert.NotNil(t, err)
    _, err = getSpecifiedValueForTable("vpcs[1.2]", param, "output-rows")
    assert.NotNil(t, err)
    if _, err = getSpecifiedValueForTable("vpcC[1]", param, "output-rows"); err != nil {
        assert.Equal(t, GetMessageWithTwoParam(MSG_OUTPUT_ROWS_PARAM_INCORRECT_ERROR, "output-rows", "vpcC"), err.Error())
    }
    result, _ := getSpecifiedValueForTable("vpcs[0:2]", param, "output-rows")
    assert.Equal(t, val[:2], result)
}

func TestTableHeaderAssemble(t *testing.T) {
    colArray := []string{"cidr", "description", "enterprise_project_id", "id", "name", "routes", "status"}
    err := tableHeaderAssemble(list.New(), colArray, 120, "output-cols")
    assert.Nil(t, err)
    err = tableHeaderAssemble(nil, colArray, 12, "output-cols")
    assert.NotNil(t, err)
    err = tableHeaderAssemble(nil, nil, 12, "output-cols")
    assert.NotNil(t, err)
    err = tableHeaderAssemble(nil, []string{"No."}, 12, "output-cols")
    assert.NotNil(t, err)
}

func TestGetMaxLength(t *testing.T) {
    var val []interface{}
    val = append(append(val, paramMap1), paramMap2)
    var param = map[string]interface{}{
        CliShortName: val,
    }
    lineCols := list.New()
    for _, val := range []string{"id", "name", "enterprise_project_id", "status"} {
        column := Column{
            Name:  val,
            Label: strings.Title(val),
            Width: len(val),
            Align: AlignCentre,
        }
        lineCols.PushBack(&column)
    }
    colParam := ColDefinition{
        cols:  lineCols,
        value: param,
        count: 2,
        path:  CliShortName + "[*].",
    }
    resultMap := getMaxLength(colParam, "output-cols")
    expectMap := map[string]int{
        "id":                    36,
        "name":                  7,
        "enterprise_project_id": 21,
        "status":                6,
        "lineLen":               70,
    }
    assert.Equal(t, expectMap, resultMap)
}

func TestGetColsRowValue(t *testing.T) {
    lineCols := list.New()
    column1 := Column{
        Name:  "Name",
        Width: 4,
    }
    lineCols.PushBack(&column1)
    column2 := Column{
        Name:  "Location",
        Width: 7,
    }
    lineCols.PushBack(&column2)
    val := map[string]interface{}{
        "Name":     "abv202006180909",
        "Location": "cn-north-7",
    }
    colLengthMap := map[string]int{
        "No.":      3,
        "Name":     15,
        "Location": 10,
    }
    rowParam := RowDefinition{
        cols:   lineCols,
        value:  val,
        num:    1,
        colLen: colLengthMap,
    }
    rowValue := getColsRowValue(rowParam, "output-cols")
    assert.Equal(t, []string{"abv202006180909", "cn-north-7"}, rowValue)
}

func TestGetSpecifiedValueForJson(t *testing.T) {
    inputStruct := map[string]interface{}{
        "response_header": map[string]interface{}{
            "Cache-Control": []interface{}{"no-cache", "no-store", "must-revalidate",},
            "Connection":    []interface{}{"keep-alive",},
        },
        "response_body": map[string]interface{}{
            "token": map[string]interface{}{
                "expires_at": "2021-08-07T07:39:58.055000Z",
                "methods": []interface{}{
                    "password",},},},
    }
    valueForJson, err := getSpecifiedValueForJson("response_header.Cache-Control[0]", inputStruct, "json-filter")
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.Equal(t, "no-cache", valueForJson)

    valueForJson, err = getSpecifiedValueForJson("response_header.Cache-Control", inputStruct, "json-filter")
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.Equal(t, []interface{}{"no-cache", "no-store", "must-revalidate"}, valueForJson)
}
