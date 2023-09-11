// Copyright (c) Huawei Technologies Co., Ltd. 2022-2023. All rights reserved.
package util

import (
	"fmt"
	"github.com/stretchr/testify/assert"
	"testing"
)

var (
	dateMap = map[string]interface{}{
		"test1": map[string]interface{}{
			"testA": "\\naa", "testB": "\\\\naa", "testC": "naa", "testD": "null", "testE": EmptyMap},
		"test2": map[int]interface{}{
			1: true, 2: 33.5, 3: nil},
	}
)

func TestDeepCopyObjItems(t *testing.T) {
	jsonMap := make(map[string]interface{})
	err := ConvertStrToMap(jsonStr, &jsonMap)
	assert.Nil(t, err)

	mapStr, err := ConvertMapToJsonStr(jsonMap)
	assert.Nil(t, err)
	except := `{"Address":{"City":"New York","Street":"Carlton Rd"},"Age":12,"Citizenship":["China","USA","Canada"],"Name":"Barron Trump","Parents":[{"first":"Melania","last":"Trump"},{"Fist":"Donald","Last":"Trump"}]}`
	assert.Equal(t, except, mapStr)

	emptyMap := DeepCopyObjItems(jsonMap)
	mapStr, err = ConvertMapToJsonStr(emptyMap)
	assert.Nil(t, err)
	except = `{"Address":{"City":"","Street":""},"Age":"","Citizenship":["","",""],"Name":"","Parents":[{"first":"","last":""},{"Fist":"","Last":""}]}`
	assert.Equal(t, except, mapStr)
}

func TestIsEmpty(t *testing.T) {
	assert.True(t, isEmpty(map[string]interface{}{"aa": map[string]interface{}{"test": NullString}}))
	assert.True(t, isEmpty([]interface{}{map[string]interface{}{"aa": map[string]interface{}{"test": NullString}}}))
	assert.False(t, isEmpty([]interface{}{"test"}))
	assert.False(t, isEmpty(map[string]interface{}{"aa": "test"}))
	assert.True(t, isEmpty([]interface{}{}))
	assert.True(t, isEmpty(map[string]interface{}{}))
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
	assert.Equal(t, EmptyMap, result)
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
	xmlStr := "<?xml version=\"1.0\" encoding=\"UTF-8\" standalone=\"yes\"?><ListAllMyBucketsResult xmlns=\"docUrl\"><Owner>" +
		"<ID>testId</ID></Owner><Buckets><Bucket><Name>roma</Name><CreationDate>2020-06-12T02:48:48.083Z</CreationDate><Location>" +
		"cn-north-7</Location><BucketType>OBJECT</BucketType></Bucket><Bucket><Name>solution</Name><CreationDate>2022-03-03T01:07:33.525Z</CreationDate>" +
		"<Location>cn-north-7</Location><BucketType>OBJECT</BucketType></Bucket></Buckets></ListAllMyBucketsResult>"
	res, err := ConvertXMLtoJson(xmlStr)
	assert.Nil(t, err)
	assert.NotContains(t, res, "<?xml")
	assert.Contains(t, res, "\"Buckets\":{\"Bucket\":[{")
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
	assert.Equal(t, FalseStr, result)

	param = 3
	result, err = InterfaceToString(name, param)
	assert.Nil(t, err)
	assert.Equal(t, "3", result)

	param = []int{12, 13}
	result, err = InterfaceToString(name, param)
	EqualError(t, err, fmt.Sprint(UseError, GetMessageWithOneParam(MSG_PARAM_UNKNOW_TYPE_ERROR, name)))
	assert.Empty(t, result)
}

func TestEscapeQueryParam(t *testing.T) {
	serviceName := "HWCloudCliTest"
	result := EscapeQueryParam(serviceName)
	assert.Equal(t, serviceName, result)

	serviceName = "X X"
	result = EscapeQueryParam(serviceName)
	assert.Equal(t, "X"+SpaceUrlEncodeStr+"X", result)

	serviceName = "X X "
	result = EscapeQueryParam(serviceName)
	assert.Equal(t, "X"+SpaceUrlEncodeStr+"X"+SpaceUrlEncodeStr, result)
}

func TestEscape(t *testing.T) {
	result := escape("test")
	assert.Equal(t, "test", result)
	result = escape("test url")
	assert.Equal(t, "test"+SpaceUrlEncodeStr+"url", result)
}

func TestUnescapeByte(t *testing.T) {
	assert.True(t, unescapeByte('s'))
	assert.False(t, unescapeByte(' '))
}
