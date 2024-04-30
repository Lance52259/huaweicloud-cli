// Copyright (c) Huawei Technologies Co., Ltd. 2021-2024. All rights reserved.
package util

import (
	"container/list"
	"fmt"
	"github.com/stretchr/testify/assert"
	"testing"
)

var testData = []interface{}{
	map[string]interface{}{
		"id":    "testIdOne",
		"title": "这是一个比较短的字符串+123",
	},
	map[string]interface{}{
		"id":    "testIdTwo",
		"title": "这是一个长度比较长的字符串+12+English",
	},
}

func TestGetMaxLen(t *testing.T) {
	var data interface{}
	result := getMaxLen(data)
	assert.Equal(t, 0, result)

	data = "testIdLength"
	result = getMaxLen(data)
	assert.Equal(t, 12, result)

	data = map[string]interface{}{
		"ag": map[string]interface{}{
			"description1": "test有中文+012",
		},
	}
	result = getMaxLen(data)
	assert.Equal(t, 43, result)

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
	outputInfo = &Output{Format: TableFormat, Query: "profiles[0].name", RowNumber: FalseStr}
	lenMap, fields, err = getBasicValueMaxLength(outputInfo, data)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, 4, lenMap["name"])
	assert.Equal(t, []string{"name"}, fields)

	data = "testKeyTest"
	outputInfo = &Output{Format: TableFormat, Query: "profiles[0].name", RowNumber: NullString}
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
			"isForTestNormalLengthParamOne",
			"测试字符串+English",
		},
		[]interface{}{
			"isForTestNormalLengthParamTwo",
			"稍长的测试字符串+English",
		},
	}
	outputInfo := &Output{Format: TableFormat, Query: "templates[].id", RowNumber: "aa"}
	maxLengthMap, fields, specialPrint := getColumnValueMaxLength(filterData, outputInfo)
	assert.True(t, specialPrint.isPrintTitle)
	assert.False(t, specialPrint.isEleTypeMultiple)
	assert.Len(t, maxLengthMap, 0)
	assert.Len(t, fields, 0)

	outputInfo = &Output{Format: TableFormat, Query: "templates[].id", RowNumber: NullString}
	maxLengthMap, fields, specialPrint = getColumnValueMaxLength(filterData, outputInfo)
	assert.False(t, specialPrint.isPrintTitle)
	assert.False(t, specialPrint.isEleTypeMultiple)
	assert.Len(t, maxLengthMap, 3)
	assert.NotContains(t, fields, TableNum)

	outputInfo = &Output{Format: TableFormat, Query: "templates[].[id,title]", RowNumber: NullString}
	maxLengthMap, fields, specialPrint = getColumnValueMaxLength(filterData, outputInfo)
	assert.False(t, specialPrint.isPrintTitle)
	assert.False(t, specialPrint.isEleTypeMultiple)
	assert.Len(t, maxLengthMap, 3)
	assert.NotContains(t, fields, TableNum)

	filterData = append(filterData, "aa")
	maxLengthMap, fields, specialPrint = getColumnValueMaxLength(filterData, outputInfo)
	assert.False(t, specialPrint.isPrintTitle)
	assert.True(t, specialPrint.isEleTypeMultiple)
	assert.Len(t, maxLengthMap, 4)
	assert.NotContains(t, fields, TableNum)

	filterData = testData
	outputInfo = &Output{Format: TableFormat, Query: "templates[:2]", RowNumber: NullString}
	maxLengthMap, fields, specialPrint = getColumnValueMaxLength(filterData, outputInfo)
	assert.True(t, specialPrint.isPrintTitle)
	assert.False(t, specialPrint.isEleTypeMultiple)
	assert.Equal(t, 50, maxLengthMap["title"])
	assert.Len(t, maxLengthMap, 4)
	assert.Equal(t, []string{TableNum, "id", "title"}, fields)
}

func TestGetMapElementValueMaxLength(t *testing.T) {
	mapData := map[string]interface{}{
		"id":                    "testIdParam",
		"name":                  "testNameParam",
		"description":           NullString,
		"status":                "OK",
		"enterprise_project_id": 0,
	}
	outputInfo := &Output{Format: TableFormat, Query: "vpcs[1]", RowNumber: "aa"}
	maxLengthMap, fields, err := getMapElementValueMaxLength(mapData, outputInfo)
	assert.NotNil(t, err)
	assert.Len(t, maxLengthMap, 0)
	assert.Len(t, fields, 0)

	outputInfo = &Output{Format: TableFormat, Query: "vpcs[1]", RowNumber: FalseStr}
	maxLengthMap, fields, err = getMapElementValueMaxLength(mapData, outputInfo)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, 21, maxLengthMap["enterprise_project_id"])
	assert.Len(t, maxLengthMap, 6)
	assert.Equal(t, []string{"description", "enterprise_project_id", "id", "name", "status"}, fields)

	outputInfo = &Output{Format: TableFormat, Query: "vpcs[1]", RowNumber: NullString}
	maxLengthMap, fields, err = getMapElementValueMaxLength(mapData, outputInfo)
	assert.Nil(t, err)
	assert.Equal(t, 21, maxLengthMap["enterprise_project_id"])
	assert.Len(t, maxLengthMap, 7)
	assert.Equal(t, []string{TableNum, "description", "enterprise_project_id", "id", "name", "status"}, fields)
}

func TestHandleRowNumber(t *testing.T) {
	outputInfo := &Output{Format: TableFormat, Query: "vpcs[1]", RowNumber: NullString}
	fields, err := handleRowNumber(outputInfo)
	assert.Nil(t, err)
	assert.Equal(t, []string{TableNum}, fields)

	outputInfo = &Output{Format: TableFormat, Query: "vpcs[1]", RowNumber: "aa"}
	fields, err = handleRowNumber(outputInfo)
	assert.NotNil(t, err)
	assert.Len(t, fields, 0)

	outputInfo = &Output{Format: TableFormat, Query: "vpcs[1]", RowNumber: TrueStr}
	fields, err = handleRowNumber(outputInfo)
	assert.Nil(t, err)
	assert.Len(t, fields, 1)

	outputInfo = &Output{Format: TableFormat, Query: "vpcs[1]", RowNumber: FalseStr}
	fields, err = handleRowNumber(outputInfo)
	assert.Nil(t, err)
	assert.Len(t, fields, 0)
}

func TestGetRowValueOfBasicTypeData(t *testing.T) {
	lineCols := list.New()
	err := tableHeaderAssemble(lineCols, []string{TableNum, "id"}, 120, QueryParam)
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
	if len(result) == 2 {
		assert.Equal(t, "1", result[0])
		assert.Equal(t, "0e9fe2442bd84a7a9738becff7b0070a", result[1])
	}
}

func TestGetRowValueOfSliceTypeData(t *testing.T) {
	lineCols := list.New()
	err := tableHeaderAssemble(lineCols, []string{TableNum, "name", "routes"}, 120, QueryParam)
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
	if len(result) == 3 {
		assert.Equal(t, "2", result[0])
		assert.Equal(t, "vpc_20210818091247", result[1])
		assert.Equal(t, "[map[destination:0.0.0.0/0]]", result[2])
	}
}

func TestGetRowValueOfMapData(t *testing.T) {
	lineCols := list.New()
	err := tableHeaderAssemble(lineCols, []string{TableNum, "description", "detail_url", "id", "title"}, 120, QueryParam)
	assert.Nil(t, err)
	if err != nil {
		return
	}

	rowParam := RowDefinition{
		cols: lineCols,
		value: map[string]interface{}{
			"description": NullString,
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
	if len(result) == 5 {
		assert.Equal(t, "1", result[0])
		assert.Equal(t, NullString, result[1])
		assert.Equal(t, "codelabs/samples/0e9fe2442bd84a7a9738becff7b0070a", result[2])
		assert.Equal(t, "0e9fe2442bd84a7a9738becff7b0070a", result[3])
		assert.Equal(t, "使用CLI查询华为云用户名下虚拟\n私有云VPC列表", result[4])
	}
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
	op := &Output{Format: JsonFormat}
	data := `{"vpcs":[{"i\uu534e`
	formatted, err := FormatOutput(op, data)
	EqualError(t, err, fmt.Sprint(UseError, GetMessageWithOneParam(MSG_OUTPUT_UNKNOW_ERROR, op.Format)))
	assert.Equal(t, "{\"vpcs\":[{\"i\\uu534e", formatted)

	data = `{"vpcs":[{"id":"testVpcId1","name":"vpc_1","description":"","status":"OK"},{"id":"testVpcId2","name":"vpc_2","description":"","status":"OK"}]}`
	formatted, err = FormatOutput(op, data)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	prettied := PrettyJsonStr(data)
	assert.Equal(t, prettied, formatted)

	op.Query = "vpcs[:2].id"
	formatted, err = FormatOutput(op, data)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, "[\n  \"testVpcId1\",\n  \"testVpcId2\"\n]", formatted)

	op.Format = TableFormat
	formatted, err = FormatOutput(op, data)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Contains(t, "+----------+\n|testVpcId1|\n+----------+\n|testVpcId2|\n+----------+\n", formatted)

	op.Format = TsvFormat
	op.Query = NullString
	formatted, err = FormatOutput(op, data)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Contains(t, "VPCS\t\ttestVpcId1\tvpc_1\tOK\nVPCS\t\ttestVpcId2\tvpc_2\tOK\n", formatted)

	op.Format = TableFormat
	op.Query = "vpcs[1].routes"
	formatted, err = FormatOutput(op, data)
	EqualError(t, err, fmt.Sprint(UseError, GetMessageWithOneParam(MSG_JSON_JMESPATH_QUERY_PRINT_ERROR, GetMessage(MSG_EMPTY_DATA_TO_PRINT_ERROR))))
	assert.Equal(t, prettied, formatted)

	op.Query = "vpcs[1"
	formatted, err = FormatOutput(op, data)
	EqualError(t, err, fmt.Sprint(UseError, GetMessageWithOneParam(MSG_JSON_JMESPATH_QUERY_PRINT_ERROR,
		GetMessageWithTwoParam(MSG_OUTPUT_ROWS_EXPRESSION_ERROR, QueryParam, RightBracket))))
	assert.Equal(t, prettied, formatted)
}

func TestGetNonKeyDataWides(t *testing.T) {
	wideMap, fields := getNonKeyDataWides(testData)
	assert.Len(t, fields, 1)
	assert.Equal(t, 74, wideMap["lineLen"])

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

func TestFormatTableResult(t *testing.T) {
	testArray := []interface{}{
		[]interface{}{"routes", "success"}, []interface{}{"resource", 123}}
	op := &Output{Format: TableFormat, Query: "[[]]", RowNumber: NullString}
	filterValue, err := getSpecifiedValue(op.Query, testArray, QueryParam)
	assert.Nil(t, err)
	assert.NotNil(t, filterValue)
	if err != nil || filterValue == nil {
		return
	}
	formatted, err := formatTableResult(filterValue, op)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	except := "+------+-------+--------+---+\n|routes|success|resource|123|\n+------+-------+--------+---+\n"
	assert.Equal(t, except, formatted)
	testMap := map[string]interface{}{
		"vpcs": map[string]interface{}{
			"id": "testVpcId1", "name": "vpc_1", "description": NullString, "status": "OK"}}
	op = &Output{Format: TableFormat, Query: "vpcs.id", RowNumber: FalseStr}
	filterValue, err = getSpecifiedValue(op.Query, testMap, QueryParam)
	assert.Nil(t, err)
	assert.NotNil(t, filterValue)
	if err != nil || filterValue == nil {
		return
	}
	formatted, err = formatTableResult(filterValue, op)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	except = `+----------+
|    Id    |
+----------+
|testVpcId1|
+----------+
`
	assert.Equal(t, except, formatted)
}

func TestArrayOrSliceTableOutput(t *testing.T) {
	op := &Output{Format: TableFormat, Query: EmptyArray, RowNumber: NullString}
	var testParam []interface{}
	output, err := arrayOrSliceTableOutput(op, testParam, 120)
	EqualError(t, err, fmt.Sprint(UseError, GetMessage(MSG_TABLE_OUTPUT_NOT_SLICE_ERROR)))
	assert.Equal(t, NullString, output)
	testArray := []interface{}{
		[]interface{}{"routes", "success"}, []interface{}{"resource", 123}}
	filterValue, err := getSpecifiedValue(op.Query, testArray, QueryParam)
	assert.Nil(t, err)
	assert.NotNil(t, filterValue)
	if err != nil || filterValue == nil {
		return
	}
	output, err = arrayOrSliceTableOutput(op, filterValue, 120)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	except := "+------+-------+--------+---+\n|routes|success|resource|123|\n+------+-------+--------+---+\n"
	assert.Equal(t, except, output)
}

func TestMapOrBasicTableOutput(t *testing.T) {
	testParam := map[string]interface{}{
		"testA": []interface{}{"routes", "success"}, "testB": []interface{}{"resource", 123}}
	outputInfo := &Output{Format: TableFormat, Query: "vpcs[1]", RowNumber: NullString}
	output, err := mapOrBasicTableOutput(outputInfo, testParam, 120)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	except := `+---+-------+--------+
|No.| TestA | TestB  |
+---+-------+--------+
| 1 |[routes|[resourc|
|   | succes| e 123] |
|   |  s]   |        |
+---+-------+--------+
`
	assert.Equal(t, except, output)
}
