// Copyright (c) Huawei Technologies Co., Ltd. 2022-2022. All rights reserved.
package util

import (
    "github.com/stretchr/testify/assert"
    "testing"
)

var (
    dateMap = map[string]interface{}{
        "test1": map[string]interface{}{
            "testA": "\\naa", "testB": "\\\\naa", "testC": "naa", "testD": "null", "testE": "{}"},
        "test2": map[int]interface{}{
            1: true, 2: 33.5, 3: nil},
    }
)

func TestJsonOperator(t *testing.T) {
    jsonMap := make(map[string]interface{})
    err := ConvertStrToMap(jsonStr, &jsonMap)
    assert.Nil(t, err)

    mapStr, err := ConvertMapToJsonStr(jsonMap)
    assert.Nil(t, err)
    FormatPrintJsonResult(mapStr, nil)

    emptyMap := DeepCopyObjItems(jsonMap)
    assert.True(t, isEmpty(emptyMap))

    jsonHasEmptyMap := make(map[string]interface{})
    err = ConvertStrToMap(jsonEmptyStr, &jsonHasEmptyMap)
    assert.Nil(t, err)

    validMap := CopyValidObjItem(jsonHasEmptyMap)
    temp, ok := validMap.(map[string]interface{})
    assert.True(t, ok)
    tempArr, ok := temp["Parents"].([]interface{})
    assert.True(t, ok)
    assert.Len(t, tempArr, 2)
    assert.Len(t, tempArr[0], 1)
}

func TestConvertMapToJsonStr(t *testing.T) {
    result, err := ConvertMapToJsonStr(dateMap)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    except := `{"test1":{"testA":"\naa","testB":"\\naa","testC":"naa","testD":"null","testE":"{}"},"test2":{"1":true,"2":33.5,"3":null}}`
    assert.Equal(t, except, result)

    result, err = ConvertMapToJsonStr(nil)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.Equal(t, "{}", result)
}

func TestToEscapeByte(t *testing.T) {
    result, err := ToEscapeByte(dateMap["test1"])
    assert.Nil(t, err)
    except := `{"testA":"\naa","testB":"\\naa","testC":"naa","testD":"null","testE":"{}"}`
    assert.Equal(t, except, string(result))
}

func TestToEscapeByteWithIndent(t *testing.T) {
    result, err := ToEscapeByteWithIndent(dateMap["test1"], NullString, Tabs)
    assert.Nil(t, err)
    except := `{
	"testA": "\naa",
	"testB": "\\naa",
	"testC": "naa",
	"testD": "null",
	"testE": "{}"
}`
    assert.Equal(t, except, string(result))
}

func TestToDefaultStyleByte(t *testing.T) {
    result, err := ToDefaultStyleByte(dateMap["test1"])
    assert.Nil(t, err)
    except := `{
	"testA": "\\naa",
	"testB": "\\\\naa",
	"testC": "naa",
	"testD": "null",
	"testE": "{}"
}`
    assert.Equal(t, except, string(result))
}

func TestConvertXMLtoJson(t *testing.T) {
    xmlStr := "<?xml version=\"1.0\" encoding=\"UTF-8\" standalone=\"yes\"?><ListAllMyBucketsResult xmlns=\"http://obs.endpoint/doc/2015-06-30/\"><Owner>" +
        "<ID>38735671cxxxxxxxxxxxxxxxc7e81228</ID></Owner><Buckets><Bucket><Name>roma</Name><CreationDate>2020-06-12T02:48:48.083Z</CreationDate><Location>" +
        "cn-north-7</Location><BucketType>OBJECT</BucketType></Bucket><Bucket><Name>solution</Name><CreationDate>2022-03-03T01:07:33.525Z</CreationDate>" +
        "<Location>cn-north-7</Location><BucketType>OBJECT</BucketType></Bucket><Bucket><Name>terraform</Name><CreationDate>2022-03-14T01:20:07.399Z</CreationDate>" +
        "<Location>cn-north-7</Location><BucketType>OBJECT</BucketType></Bucket><Bucket><Name>cdn</Name><CreationDate>2022-03-07T06:22:50.251Z</CreationDate>" +
        "<Location>cn-north-7</Location><BucketType>OBJECT</BucketType></Bucket><Bucket><Name>state</Name><CreationDate>2022-03-31T01:40:37.818Z</CreationDate>" +
        "<Location>cn-north-7</Location><BucketType>OBJECT</BucketType></Bucket></Buckets></ListAllMyBucketsResult>"
    res, err := ConvertXMLtoJson(xmlStr)
    assert.Nil(t, err)
    assert.NotContains(t, res, "<?xml")
    assert.Contains(t, res, "\"Buckets\": {\"Bucket\": [{")
}

func TestInterfaceToString(t *testing.T) {
    name := "Location"
    var param interface{}
    param = "test"
    result, err := InterfaceToString(name, param)
    assert.Nil(t, err)
    assert.Equal(t, "test", result)

    param = 3.12
    result, err = InterfaceToString(name, param)
    assert.Nil(t, err)
    assert.Equal(t, "3.12", result)

    param = false
    result, err = InterfaceToString(name, param)
    assert.Nil(t, err)
    assert.Equal(t, "false", result)

    param = 3
    result, err = InterfaceToString(name, param)
    assert.Nil(t, err)
    assert.Equal(t, "3", result)

    param = []int{12, 13}
    result, err = InterfaceToString(name, param)
    assert.EqualError(t, err, GetMessageWithOneParam(MSG_PARAM_UNKNOW_TYPE_ERROR, name))
    assert.Empty(t, result)
}
