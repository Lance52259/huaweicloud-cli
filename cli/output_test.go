package cli

import (
    "container/list"
    "github.com/stretchr/testify/assert"
    "hwcloudcli/meta"
    "strings"
    "testing"
)

func TestSliceIndex(t *testing.T) {
    fcs := []string{"test", "slice", "index"}
    result := sliceIndex(fcs, "test")
    assert.Equal(t, 0, result)
}

func TestAlignCell(t *testing.T) {
    result := alignCell("NO.", meta.ALIGN_CENTRE, 3)
    assert.Equal(t, "NO.", result)

    result = alignCell("CreationDate", meta.ALIGN_CENTRE, 24)
    assert.Equal(t, "      CreationDate      ", result)

    result = alignCell("Location", meta.ALIGN_CENTRE, 7)
    assert.Equal(t, "Loca...", result)
}

func TestDuplicate(t *testing.T) {
    var r rune = 'a'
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
   mode,outputItems := getTableFormat(format)
   assert.Equal(t,TABLE, mode)
   assert.Equal(t,[]string{"Id","Name"}, outputItems)

    format = "csv(Id,Name)"
    mode,outputItems = getTableFormat(format)
    assert.Equal(t,CSV, mode)
    assert.Equal(t,[]string{"Id","Name"}, outputItems)

    format = "value(Id,Name)"
    mode,outputItems = getTableFormat(format)
    assert.Equal(t,VALUE, mode)
    assert.Equal(t,[]string{"Id","Name"}, outputItems)
}

func TestGetRowLineValue(t *testing.T) {
    value := map[string]interface{} {
        "Name" : "abt" ,
        "CreationDate" : "2020-06-03T08:29:03.202Z",
        "Location" : "cn-north-7",
    }
    cols := list.New()
    column := meta.Column {
        Name : "Name",
        Align : meta.ALIGN_CENTRE,
        ColPath : "{{this.Name}}",
        Max : 0,
        Label : strings.Title("Name"),
        Width : 4,
     }
    cols.PushBack(&column)
    result := getRowLineValue(value, 1, 1, cols)
    assert.Equal(t, []string{"abt"}, result)

    column = meta.Column {
        Name : "Location",
        Align : meta.ALIGN_CENTRE,
        ColPath : "{{this.Location}}",
        Max : 0,
        Label : strings.Title("Location"),
        Width : 4,
    }
    result = getRowLineValue(value, 1, 1, cols)
    assert.Equal(t, []string{"cn-north-7"}, result)
}
func TestGetRowValue(t *testing.T) {
    value := map[string]interface{} {
        "Name" : "abt" ,
        "CreationDate" : "2020-06-03T08:29:03.202Z",
        "Location" : "cn-north-7",
    }
    result := getRowValue("@index", 1, value)
    assert.Equal(t, "1", result)

    result = getRowValue("{{this.Name}}", 1, value)
    assert.Equal(t, "abt", result)

    result = getRowValue("{{this.CreationDate}}", 1, value)
    assert.Equal(t, "2020-06-03T08:29:03.202Z", result)

    value = map[string]interface{} {
        "-xmlns" : "http://obs.myhwclouds.com/doc/2015-06-30/" ,
        "Owner" : "{\"ID\": \"f5283fc157604ee7b7073a7a346714f7\"}" ,
        "Buckets" : "{\"Bucket\": [{ \"Location\": \"cn-north-7\", \"Name\": \"abt\", \"CreationDate\": \"2020-06-03T08:29:03.202Z\"},{ \"Name\": \"abv\", \"CreationDate\": \"2020-06-08T06:48:59.912Z\", \"Location\": \"cn-north-7\"},{ \"Name\": \"aosblueprints-cn-north-7-f5283fc157604ee7b7073a7a346714f7\", \"CreationDate\": \"2019-05-13T06:18:35.720Z\", \"Location\": \"cn-north-7\"}]}" ,
    }
    result = getRowValue("-xmlns", 1, value)
    assert.Equal(t, "http://obs.myhwclouds.com/doc/2015-06-30/", result)
}
