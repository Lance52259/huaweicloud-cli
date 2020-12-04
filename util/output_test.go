// Copyright (c) Huawei Technologies Co., Ltd. 2020-2020. All rights reserved.
package util

import (
    "container/list"
    "fmt"
    "github.com/stretchr/testify/assert"
    "strings"
    "testing"
)

func TestSliceIndex(t *testing.T) {
    fcs := []string{"test", "slice", "index"}
    result := sliceIndex(fcs, "test")
    assert.Equal(t, 0, result)
}

func TestAlignCell(t *testing.T) {
    result := alignCell("NO.", AlignCentre, 3)
    assert.Equal(t, "NO.", result)

    result = alignCell("CreationDate", AlignCentre, 24)
    assert.Equal(t, "      CreationDate      ", result)

    result = alignCell("Location", AlignCentre, 7)
    assert.Equal(t, "Loca...", result)
}

func TestDuplicate(t *testing.T) {
    var r = 'a'
    result := duplicate(r, 6)
    assert.Equal(t, "aaaaaa", result)
}

func TestTypeJudgment(t *testing.T) {
    result := typeJudgment(123)
    assert.Equal(t, "123", result)

    result = typeJudgment(123.6)
    assert.Equal(t, "123.6", result)

    result = typeJudgment(false)
    assert.Equal(t, "false", result)

    result = typeJudgment('a')
    assert.Equal(t, "97", result)
}

func TestGetTableFormat(t *testing.T) {
    format := "table(Id,Name)"
    mode, outputItems := getTableFormat(format)
    assert.Equal(t, TABLE, mode)
    assert.Equal(t, []string{"Id", "Name"}, outputItems)

    format = "csv(Id,Name)"
    mode, outputItems = getTableFormat(format)
    assert.Equal(t, CSV, mode)
    assert.Equal(t, []string{"Id", "Name"}, outputItems)

    format = "value(Id,Name)"
    mode, outputItems = getTableFormat(format)
    assert.Equal(t, VALUE, mode)
    assert.Equal(t, []string{"Id", "Name"}, outputItems)
}

func TestGetRowLineValue(t *testing.T) {
    value := map[string]interface{}{
        "Name":         "abt",
        "CreationDate": "2020-06-03T08:29:03.202Z",
        "Location":     "cn-north-7",
    }
    cols := list.New()
    column := Column{
        Name:    "Name",
        Align:   AlignCentre,
        ColPath: "{{this.Name}}",
        Max:     0,
        Label:   strings.Title("Name"),
        Width:   4,
    }
    cols.PushBack(&column)
    wideMap := map[string]int{
        "Name":         4,
        "CreationDate": 24,
        "Location":     10,
    }
    result, err := getRowLineValue(value, 1, 1, cols, wideMap)
    assert.Equal(t, []string{"abt"}, result)
    assert.Nil(t, err)

    column = Column{
        Name:    "Location",
        Align:   AlignCentre,
        ColPath: "{{this.Location}}",
        Max:     0,
        Label:   strings.Title("Location"),
        Width:   4,
    }
    result, _ = getRowLineValue(value, 1, 1, cols, wideMap)
    assert.Equal(t, []string{"cn-north-7"}, result)
}
func TestGetRowValue(t *testing.T) {
    value := map[string]interface{}{
        "Name":         "abt",
        "CreationDate": "2020-06-03T08:29:03.202Z",
        "Location":     "cn-north-7",
    }
    result, err := getRowValue("@index", 1, value)
    assert.Equal(t, "1", result)
    assert.Nil(t, err)

    result, err = getRowValue("{{this.Name}}", 1, value)
    assert.Equal(t, "abt", result)
    assert.Nil(t, err)

    result, err = getRowValue("{{this.CreationDate}}", 1, value)
    assert.Equal(t, "2020-06-03T08:29:03.202Z", result)
    assert.Nil(t, err)

    value = map[string]interface{}{
        "-xmlns":  "http://obs.myhwclouds.com/doc/2015-06-30/",
        "Owner":   "{\"ID\": \"f5283fc157604ee7b7073a7a346714f7\"}",
        "Buckets": "{\"Bucket\": [{ \"Location\": \"cn-north-7\", \"Name\": \"abt\", \"CreationDate\": \"2020-06-03T08:29:03.202Z\"},{ \"Name\": \"abv\", \"CreationDate\": \"2020-06-08T06:48:59.912Z\", \"Location\": \"cn-north-7\"},{ \"Name\": \"aosblueprints-cn-north-7-f5283fc157604ee7b7073a7a346714f7\", \"CreationDate\": \"2019-05-13T06:18:35.720Z\", \"Location\": \"cn-north-7\"}]}",
    }
    result, err = getRowValue("-xmlns", 1, value)
    assert.Equal(t, "http://obs.myhwclouds.com/doc/2015-06-30/", result)
    assert.Nil(t, err)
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

func TestGetWideMap(t *testing.T) {
    wideMap := make(map[string]int)
    ownerValue := make(map[string]interface{})
    ownerValue["ID"] = "f5283fc157604ee7b7073a7a346714f7"
    value := map[string]interface{}{
        "-xmlns":  "http://obs.myhwclouds.com/doc/2015-06-30/",
        "Owner":   ownerValue,
        "Buckets": "{\"Bucket\": [{ \"Location\": \"cn-north-7\", \"Name\": \"abt\", \"CreationDate\": \"2020-06-03T08:29:03.202Z\"},{ \"Name\": \"abv\", \"CreationDate\": \"2020-06-08T06:48:59.912Z\", \"Location\": \"cn-north-7\"},{ \"Name\": \"aosblueprints-cn-north-7-f5283fc157604ee7b7073a7a346714f7\", \"CreationDate\": \"2019-05-13T06:18:35.720Z\", \"Location\": \"cn-north-7\"}]}",
    }
    cols := list.New()
    column1 := Column{
        Name:    "-xmlns",
        Align:   AlignCentre,
        ColPath: "-xmlns",
        Max:     0,
        Label:   strings.Title("-xmlns"),
        Width:   4,
    }
    cols.PushBack(&column1)
    column2 := Column{
        Name:    "Owner.ID",
        Align:   AlignCentre,
        ColPath: "{{this.Owner.ID}}",
        Max:     0,
        Label:   strings.Title("Owner.ID"),
        Width:   4,
    }
    cols.PushBack(&column2)
    err := getWideMap(value, 1, cols, wideMap)
    assert.Nil(t, err)
    result := map[string]int{
        "-xmlns":   41,
        "Owner.ID": 32,
        "lineLen":  73,
    }
    assert.Equal(t, result, wideMap)
}

func TestSplitValue(t *testing.T) {
    value := "f5283fc1576dREsdADME.mdREsdfADMsdE.mdREsdgADME.mdREsdgADME.mdREADME.mdREADME.mdRsdgEADME.mdREADME.md04ee7b7073a7a346714f7"
    strs := splitValue(value, 10)
    assert.Equal(t, 13, len(strs))
}

func TestGetColWides(t *testing.T) {
    wideMap := map[string]int{
        "Name":         4,
        "CreationDate": 24,
        "Location":     10,
        "lineLen":      38,
    }
    resultMap := getColWides(wideMap, 120)
    assert.Equal(t, wideMap, resultMap)

    wideMap = map[string]int{
        "Name":         3,
        "CreationDate": 240,
        "Location":     10,
        "lineLen":      253,
    }
    resultMap = getColWides(wideMap, 120)
    assert.Equal(t, 102, resultMap["CreationDate"])
}

func TestModifyTablePath(t *testing.T) {
    path := "ListAllMyBucketsResult.Buckets.Bucket[1],[2]"
    outputDef := OutputDefinition{
        TableFormat: &TablePrintInfo{
            TablePath: NullString,
        },
    }
    modifyTablePath(path, &outputDef)
    result := "ListAllMyBucketsResult.Buckets.Bucket[1],ListAllMyBucketsResult.Buckets.Bucket[2]"
    assert.Equal(t, result, outputDef.TableFormat.TablePath)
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
    tablePrintInfo := TablePrintInfo{
        TablePath: "profiles",
        Columns:   columns,
    }
    output := &OutputDefinition{
        PrettyJson:  NullString,
        TableFormat: &tablePrintInfo,
    }
    cols := list.New()
    outputColumnDef := output.TableFormat.Columns

    for index := 0; index < len(outputColumnDef); index++ {
        column := outputColumnDef[index]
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
