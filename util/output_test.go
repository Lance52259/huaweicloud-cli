// Copyright (c) Huawei Technologies Co., Ltd. 2020-2023. All rights reserved.
package util

import (
	"bytes"
	"container/list"
	"fmt"
	"github.com/stretchr/testify/assert"
	"strings"
	"testing"
)

var (
	paramMap1 = map[string]interface{}{
		"enterprise_project_id": "0",
		"id":                    "testId1",
		"name":                  "vpcName",
		"status":                "OK",
	}
	paramMap2 = map[string]interface{}{
		"enterprise_project_id": "0",
		"id":                    "testId2",
		"name":                  "name2",
		"status":                "OK",
	}
	paramMap3 = map[string]interface{}{
		"enterprise_project_id": "0",
		"id":                    "testId3",
		"name":                  nil,
		"status":                "OK",
	}
	paramMap4 = map[string]interface{}{
		"request_id": "testRequestId",
		"vpcs": []interface{}{
			paramMap1,
			paramMap2,
			paramMap3,
		},
	}
)

func TestDuplicate(t *testing.T) {
	var r = 'a'
	result := duplicate(r, 6)
	assert.Equal(t, "aaaaaa", result)
}

func TestAlignCellOfTable(t *testing.T) {
	result := alignCellOfTable("id", AlignCentre, 2)
	assert.Equal(t, "id ", result)

	result = alignCellOfTable(TableNum, AlignCentre, 3)
	assert.Equal(t, TableNum, result)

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

func TestIsTwoLenPunctuation(t *testing.T) {
	assert.False(t, isTwoLenPunctuation('测'))
	assert.False(t, isTwoLenPunctuation('>'))
	assert.True(t, isTwoLenPunctuation('《'))
	assert.False(t, isTwoLenPunctuation(' '))
	assert.True(t, isTwoLenPunctuation('￥'))
}

func TestGetRunePrintLen(t *testing.T) {
	assert.Equal(t, hanSingleRunePrintLen, getRunePrintLen('测'))
	assert.Equal(t, singleRunePrintLen, getRunePrintLen('>'))
	assert.Equal(t, hanSingleRunePrintLen, getRunePrintLen('《'))
	assert.Equal(t, singleRunePrintLen, getRunePrintLen(' '))
	assert.Equal(t, singleRunePrintLen, getRunePrintLen(' '))
}

func TestSplitValue(t *testing.T) {
	value := "f5283fc1576dREsdADME.mdREsdfADMsdE.mdREsdgADME.mdREsdgADME.mdREADME.mdREADME.mdRsdgEADME.mdREADME.md04ee7b7073a7a346714f7"
	str := splitValue(value, 10)
	except := "f5283fc157\n6dREsdADME\n.mdREsdfAD\nMsdE.mdREs\ndgADME.mdR\nEsdgADME.m\ndREADME.md\nREADME.mdR\nsdgEADME.m\ndREADME.md\n04ee7b7073\na7a346714f\n7"
	assert.Equal(t, except, str)

	value = "f5283fc"
	str = splitValue(value, 7)
	assert.Equal(t, value, str)

	value = "a测试test.要q测试.测t试多少字.测试l中英khj混合,再加上e英dh文sg标点khj符号,测试点e在khj中英,文混合e"
	str = splitValue(value, 77)
	except = "a测试test.要q测试.测t试多少字.测试l中英khj混合,再加上e英dh文sg标点khj符号,测\n试点e在khj中英,文混合e"
	assert.Equal(t, except, str)

	value = "a测试test。要q测试，测t试多少：测？！测试l；测￥试khj测试《测试点e是dh测&sg试点khj测试》测试点e“要khj～测试”中文版e————〔标abc〕......"
	str = splitValue(value, 10)
	except = "a测试test\n。要q测试\n，测t试多\n少：测？！\n测试l；测\n￥试khj测\n试《测试点\ne是dh测&sg\n试点khj测\n试》测试点\ne“要khj～\n测试”中文\n版e————〔\n标abc〕...\n..."
	assert.Equal(t, except, str)

	value = "测试一个比较长的没有其他字符的纯中文字符串测试一个比较长的没有其他字符的纯中文字符串来试试"
	str = splitValue(value, 77)
	except = "测试一个比较长的没有其他字符的纯中文字符串测试一个比较长的没有其他字符的纯中\n文字符串来试试"
	assert.Equal(t, except, str)

	value = "aasfdasdfafdsafsdfewst wwwwwwwwwwwwwwwwwwwwwwwwww wwwwwwwsdddddffffffffffffffffffffffffffffffrdwwwwwwwee"
	str = splitValue(value, 77)
	except = "aasfdasdfafdsafsdfewst wwwwwwwwwwwwwwwwwwwwwwwwww\u00a0wwwwwwwsdddddffffffffffffff\nffffffffffffffffrdwwwwwwwee"
	assert.Equal(t, except, str)

	value = "aasfdasdfafdsafsdfewstwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwsdddddffffffffffffffffffffffffffffffrdwwwwwwwee1111111111111"
	str = splitValue(value, 23)
	except = "aasfdasdfafdsafsdfewstw\nwwwwwwwwwwwwwwwwwwwwwww\nwwwwwwwwwsdddddffffffff\nffffffffffffffffffffffr\ndwwwwwwwee1111111111111"
	assert.Equal(t, except, str)

	value = "test"
	str = splitValue(value, 0)
	assert.Equal(t, NullString, str)
}

func TestGetPrintLen(t *testing.T) {
	printLen, hanNum := getPrintLen("Failed to using jobId.")
	assert.Equal(t, 22, printLen)
	assert.Equal(t, 0, hanNum)
	printLen, hanNum = getPrintLen("Error Message")
	assert.Equal(t, 13, printLen)
	assert.Equal(t, 0, hanNum)
	printLen, hanNum = getPrintLen("测试 test")
	assert.Equal(t, 9, printLen)
	assert.Equal(t, 2, hanNum)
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

func TestPrintTableBody(t *testing.T) {
	columns := []Column{
		{
			Name:    TableNum,
			ColPath: AtSign + "index",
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
	for i := range columns {
		cols.PushBack(&columns[i])
	}
	row := []string{"1", "3********\n*********\n*********\n****8", "10"}
	frameLines := [2]strings.Builder{}
	writeString(&frameLines[0], "+---+---------+---------+")
	buf := &bytes.Buffer{}
	writeContentLineToBuf(buf, frameLines[0].String())
	buildStandardTableBody(cols, buf, row, frameLines)
	writeContentLineToBuf(buf, frameLines[0].String())
	except := `+---+---------+---------+
| 1 |3********|   10    |
|   |*********|         |
|   |*********|         |
|   |  ****8  |         |
+---+---------+---------+
`
	assert.Equal(t, except, buf.String())
}

func TestGetSpecifiedValueForTable(t *testing.T) {
	_, err := getSpecifiedValueForTable("vpcs[0,2]", paramMap4, "output-rows")
	EqualError(t, err, GetMessageWithOneParam(MSG_OUTPUT_ROWS_SYNTAX_ERROR, "output-rows"))

	_, err = getSpecifiedValueForTable("vpcs[12]", paramMap4, "output-rows")
	EqualError(t, err, GetMessageWithFourParam(MSG_ROWS_PARAM_OUT_RANGE_ERROR, "output-rows", "vpcs", "3", "12"))

	_, err = getSpecifiedValueForTable("vpcs[1.2]", paramMap4, "output-rows")
	if err != nil {
		assert.Contains(t, err.Error(), "参数output-rows的值不正确")
	}

	_, err = getSpecifiedValueForTable("vpcC[1]", paramMap4, "output-rows")
	EqualError(t, err, GetMessageWithTwoParam(MSG_OUTPUT_ROWS_PARAM_INCORRECT_ERROR, "output-rows", "vpcC"))

	result, err := getSpecifiedValueForTable("vpcs[0:2]", paramMap4, "output-rows")
	assert.Nil(t, err)
	assert.Equal(t, []interface{}{paramMap1, paramMap2}, result)
}

func TestTableHeaderAssemble(t *testing.T) {
	colArray := []string{"cidr", "description", "enterprise_project_id", "id", "name", "routes", "status"}
	err := tableHeaderAssemble(list.New(), colArray, 120, "output-cols")
	assert.Nil(t, err)
	err = tableHeaderAssemble(nil, colArray, 12, "output-cols")
	EqualError(t, err, GetMessage(MSG_TOO_MANY_COLUMNS_TO_DISPLAY_ERROR))

	err = tableHeaderAssemble(nil, nil, 12, "output-cols")
	EqualError(t, err, GetMessageWithOneParam(MSG_MISS_TABLE_PARAM_ERROR, "output-cols"))

	err = tableHeaderAssemble(nil, []string{TableNum}, 12, "output-cols")
	EqualError(t, err, GetMessageWithOneParam(MSG_MISS_TABLE_PARAM_ERROR, "output-cols"))
}

func TestGetMaxLength(t *testing.T) {
	param := map[string]interface{}{
		CliShortName: []interface{}{paramMap1, paramMap2},
	}
	lineCols := list.New()
	for _, val := range []string{TableNum, "id", "name", "enterprise_project_id", "status", "test[,]"} {
		column := Column{
			Name:  val,
			Label: strings.Title(val),
			Width: len(val),
			Align: AlignCentre,
		}
		lineCols.PushBack(&column)
	}
	lineCols.PushBack("test")
	colParam := ColDefinition{
		cols:  lineCols,
		value: param,
		count: 2,
		path:  CliShortName + LeftBracket + Asterisk + "].",
	}
	resultMap := getMaxLength(colParam, "output-cols")
	expectMap := map[string]int{
		TableNum:                3,
		"id":                    7,
		"name":                  7,
		"enterprise_project_id": 21,
		"status":                6,
		"test[,]":               7,
		"lineLen":               51,
	}
	assert.Equal(t, expectMap, resultMap)
}

func TestGetColsRowValue(t *testing.T) {
	lineCols := list.New()
	column0 := Column{
		Name:  TableNum,
		Width: 3,
	}
	lineCols.PushBack(&column0)
	column1 := Column{
		Name:  "Names",
		Width: 4,
	}
	lineCols.PushBack(&column1)
	column2 := Column{
		Name:  "Location",
		Width: 7,
	}
	lineCols.PushBack(&column2)
	lineCols.PushBack("test")
	val := map[string]interface{}{
		"Name":     "testName",
		"Location": "cn-north-7",
	}
	colLengthMap := map[string]int{
		TableNum:   3,
		"Name":     15,
		"Location": 8,
	}
	rowParam := RowDefinition{
		cols:   lineCols,
		value:  val,
		num:    1,
		colLen: colLengthMap,
	}
	rowValue := getColsRowValue(rowParam, "output-cols")
	assert.Equal(t, []string{"1", NullString, "cn-north\n-7", NullString}, rowValue)
}

func TestGetSpecifiedValueForJson(t *testing.T) {
	inputStruct := map[string]interface{}{
		"response_header": map[string]interface{}{
			"Cache-Control": []interface{}{"no-cache", "no-store", "must-revalidate"},
			"Connection":    []interface{}{"keep-alive"},
		},
		"response_body": map[string]interface{}{
			"token": map[string]interface{}{
				"expires_at": "2021-08-07T07:39:58.055000Z",
				"methods": []interface{}{
					"testMethod"}}},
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

	_, err = getSpecifiedValueForJson("test", inputStruct, "json-filter")
	EqualError(t, err, GetMessageWithTwoParam(MSG_OUTPUT_ROWS_PARAM_INCORRECT_ERROR, "json-filter", "test"))

	_, err = getSpecifiedValueForJson("response_header.Cache-Control[", inputStruct, "json-filter")
	EqualError(t, err, GetMessageWithTwoParam(MSG_OUTPUT_ROWS_EXPRESSION_ERROR, "json-filter", RightBracket))

	res, err := getSpecifiedValueForJson("response_body.token.expires_at", inputStruct, "json-filter")
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, "2021-08-07T07:39:58.055000Z", res)

	_, err = getSpecifiedValueForJson("response_header.-Connection?", inputStruct, "json-filter")
	EqualError(t, err, GetMessageWithOneParam(MSG_OUTPUT_ROWS_CN_COLON_ERROR, "json-filter"))
}

func TestGetValue(t *testing.T) {
	outputDef := &OutputInfo{OutputFormat: "table", Fields: []string{TableNum}, FilterExpression: "vpc[2],[5]", TableRowsKey: "output-rows"}
	_, err := getValue(outputDef, paramMap4)
	EqualError(t, err, GetMessageWithTwoParam(MSG_OUTPUT_ROWS_PARAM_INCORRECT_ERROR, "output-rows", "vpc"))

	outputDef.FilterExpression = "vpcs[0],[1],[2]"
	res, err := getValue(outputDef, paramMap4)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, paramMap4["vpcs"], res)

	outputDef.FilterExpression = "vpc.id"
	_, err = getValue(outputDef, paramMap4)
	EqualError(t, err, GetMessageWithTwoParam(MSG_OUTPUT_ROWS_PARAM_INCORRECT_ERROR, "output-rows", "vpc"))

	outputDef.FilterExpression = "request_id"
	res, err = getValue(outputDef, paramMap4)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, paramMap4["request_id"], res)
}

func TestRootElementHandle(t *testing.T) {
	outputDef := &OutputInfo{OutputFormat: "table", Fields: []string{"test"}, TableColsKey: "output-cols"}
	_, err := rootElementHandle(outputDef, paramMap1)
	EqualError(t, err, GetMessageWithTwoParam(MSG_OUTPUT_ROWS_PARAM_INCORRECT_ERROR, "output-cols", "test"))

	outputDef.Fields = []string{TableNum, "id"}
	res, err := rootElementHandle(outputDef, paramMap1)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, CliShortName, outputDef.FilterExpression)
	expect := map[string]interface{}{
		"hcloud": paramMap1,
	}
	assert.Equal(t, expect, res)

	outputDef.FilterExpression = "id"
	res, err = rootElementHandle(outputDef, paramMap1)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, paramMap1, res)
}

func TestCompatibleInput(t *testing.T) {
	outputDef := &OutputInfo{OutputFormat: "table", TableRowsKey: TableNum, FilterExpression: "vpcs[[1],[2]]"}
	_, err := compatibleInput(outputDef, paramMap4)
	EqualError(t, err, GetMessageWithOneParam(MSG_OLD_INPUT_ROWS_SYNTAX_ERROR, TableNum))
	outputDef.FilterExpression = "vpcs1],[2]"
	_, err = compatibleInput(outputDef, paramMap4)
	EqualError(t, err, GetMessageWithOneParam(MSG_OUTPUT_ROWS_BRACKET_ERROR, TableNum))
	outputDef.FilterExpression = "vpcs[1],[2]"
	_, err = compatibleInput(outputDef, map[string]interface{}{"vpcs": "test01"})
	EqualError(t, err, GetMessageWithTwoParam(MSG_OUTPUT_ROWS_PARAM_NOT_ARRAY_ERROR, TableNum, "vpcs[1],[2]"))
	outputDef.FilterExpression = "vpcs[a],[2]"
	_, err = compatibleInput(outputDef, paramMap4)
	EqualError(t, err, GetMessageWithThreeParam(MSG_ROWS_PARAM_INDEX_ERROR, TableNum, "vpcs", "a"))
	outputDef.FilterExpression = "vpcs[5],[2]"
	_, err = compatibleInput(outputDef, paramMap4)
	EqualError(t, err, GetMessageWithFourParam(MSG_ROWS_PARAM_OUT_RANGE_ERROR, TableNum, "vpcs", "3", "5"))
	outputDef.FilterExpression = "vpcs[1],[2]"
	res, err := compatibleInput(outputDef, paramMap4)
	assert.Nil(t, err)
	if err == nil {
		assert.Equal(t, []interface{}{paramMap2, paramMap3}, res)
	}
}

func TestGetRealPath(t *testing.T) {
	outputDef := &OutputInfo{OutputFormat: "table", TableRowsKey: TableNum, FilterExpression: "a[1],[3]"}
	_, _, err := getRealPath("a.b[[1],[]", outputDef)
	EqualError(t, err, GetMessageWithOneParam(MSG_OUTPUT_ROWS_BRACKET_MISSING_ERROR, TableNum))
	_, _, err = getRealPath("a[1],[3,]", outputDef)
	EqualError(t, err, GetMessageWithOneParam(MSG_OLD_INPUT_ROWS_SYNTAX_ERROR, TableNum))
	res1, res2, err := getRealPath("a[1],[3]", outputDef)
	assert.Nil(t, err)
	if err == nil {
		assert.Equal(t, "a[1],[3]", res1)
		assert.Equal(t, []string{"1", "3"}, res2)
	}
}

func TestCheckFields(t *testing.T) {
	outputDef := &OutputInfo{OutputFormat: "table"}
	err := checkFields(outputDef, paramMap4)
	EqualError(t, err, GetMessageWithTwoParam(MSG_NOT_SPECIFY_COLUMN_FIELD_ERROR, NullString, NullString))

	outputDef.Fields = []string{TableNum}
	err = checkFields(outputDef, paramMap4["vpcs"])
	assert.Nil(t, err)
	assert.Contains(t, outputDef.Fields, "name")

	outputDef.Fields = []string{TableNum, "id", "name"}
	err = checkFields(outputDef, paramMap4["vpcs"])
	assert.Nil(t, err)
}

func TestCheckCols(t *testing.T) {
	outputDef := &OutputInfo{OutputFormat: "table", Fields: []string{"id"}}
	err := checkCols(paramMap4, outputDef)
	EqualError(t, err, GetMessageWithTwoParam(MSG_OUTPUT_ROWS_PARAM_INCORRECT_ERROR, NullString, "id"))

	outputDef.Fields = []string{TableNum, "vpcs"}
	err = checkCols(paramMap4, outputDef)
	assert.Nil(t, err)

	err = checkCols("test", outputDef)
	assert.Nil(t, err)

	err = checkCols(paramMap4["vpcs"], outputDef)
	EqualError(t, err, GetMessageWithTwoParam(MSG_OUTPUT_ROWS_PARAM_INCORRECT_ERROR, NullString, "vpcs"))

	outputDef.Fields = []string{"id", "name"}
	err = checkCols(paramMap4["vpcs"], outputDef)
	assert.Nil(t, err)
}

func TestGetPathValue(t *testing.T) {
	res, err := getPathValue("test", paramMap4, "output-rows")
	assert.Nil(t, err)
	assert.Nil(t, res)

	res, err = getPathValue("vpcs[].id", paramMap4, "output-rows")
	assert.Nil(t, err)
	assert.NotNil(t, res)

	_, err = getPathValue("vpcs[.id", paramMap4, "output-rows")
	EqualError(t, err, GetMessageWithTwoParam(MSG_OUTPUT_PARAM_INVAILD_ERROR, "output-rows", "SyntaxError: Expected tStar, received: tDot"))

	_, err = getPathValue("vpcs[].id]", paramMap4, "output-rows")
	EqualError(t, err, GetMessageWithOneParam(MSG_OUTPUT_ROWS_BRACKET_ERROR, "output-rows"))

	_, err = getPathValue("vpcs[].id?", paramMap4, "output-rows")
	EqualError(t, err, GetMessageWithOneParam(MSG_OUTPUT_ROWS_CN_COLON_ERROR, "output-rows"))

	_, err = getPathValue("vpcs[1,2]", paramMap4, "output-rows")
	EqualError(t, err, GetMessageWithOneParam(MSG_OUTPUT_ROWS_SYNTAX_ERROR, "output-rows"))

	_, err = getPathValue("vpcs[1", paramMap4, "output-rows")
	EqualError(t, err, GetMessageWithTwoParam(MSG_OUTPUT_ROWS_EXPRESSION_ERROR, "output-rows", RightBracket))

	_, err = getPathValue("vpcs[1:2", paramMap4, "output-rows")
	assert.Nil(t, err)
}

func TestHandleIncorrectFiled(t *testing.T) {
	err := handleIncorrectFiled("vpcs", paramMap4, "output-rows")
	EqualError(t, err, GetMessageWithTwoParam(MSG_OUTPUT_ROWS_EXPRESSION_ERROR, "output-rows", LeftBracket))

	err = handleIncorrectFiled("vpcs[", paramMap4, "output-rows")
	EqualError(t, err, GetMessageWithTwoParam(MSG_OUTPUT_ROWS_EXPRESSION_ERROR, "output-rows", RightBracket))

	err = handleIncorrectFiled("id[2]", paramMap4, "output-rows")
	EqualError(t, err, GetMessageWithTwoParam(MSG_OUTPUT_ROWS_PARAM_INCORRECT_ERROR, "output-rows", "id"))

	err = handleIncorrectFiled("1[2]", paramMap4, "output-rows")
	EqualError(t, err, GetMessageWithTwoParam(MSG_OUTPUT_PARAM_INVAILD_ERROR, "output-rows",
		"SyntaxError: Invalid token: tNumber"))

	err = handleIncorrectFiled("vpcs[2].name", paramMap4, "output-rows")
	assert.Nil(t, err)
}

func TestHandleArrayIndexError(t *testing.T) {
	err := handleArrayIndexError(paramMap4, "1", "output-rows", "vpcs[1]")
	EqualError(t, err, GetMessageWithTwoParam(MSG_OUTPUT_ROWS_PARAM_NOT_ARRAY_ERROR, "output-rows", "vpcs[1]"))

	err = handleArrayIndexError(paramMap4["vpcs"], "a", "output-rows", "vpcs[a]")
	EqualError(t, err, GetMessageWithTwoParam(MSG_OUTPUT_PARAM_INVAILD_ERROR, "output-rows",
		`strconv.Atoi: parsing "a": invalid syntax`))

	err = handleArrayIndexError(paramMap4["vpcs"], "4", "output-rows", "vpcs[4]")
	EqualError(t, err, GetMessageWithFourParam(MSG_ROWS_PARAM_OUT_RANGE_ERROR, "output-rows", "vpcs[4]", "3", "4"))

	err = handleArrayIndexError(paramMap4["vpcs"], "0", "output-rows", "vpcs[0]")
	assert.Nil(t, err)
}

func TestGetArrayIndexValue(t *testing.T) {
	_, err := getArrayIndexValue("vpcs", paramMap4, "output-rows")
	EqualError(t, err, GetMessageWithTwoParam(MSG_OUTPUT_ROWS_EXPRESSION_ERROR, "output-rows", LeftBracket))

	_, err = getArrayIndexValue("test[1]", paramMap4, "output-rows")
	EqualError(t, err, GetMessageWithTwoParam(MSG_OUTPUT_ROWS_PARAM_INCORRECT_ERROR, "output-rows", "test"))

	_, err = getArrayIndexValue("vpcs[1", paramMap4, "output-rows")
	EqualError(t, err, GetMessageWithTwoParam(MSG_OUTPUT_ROWS_EXPRESSION_ERROR, "output-rows", RightBracket))

	_, err = getArrayIndexValue("vpcs[?]", paramMap4, "output-rows")
	EqualError(t, err, GetMessageWithTwoParam(MSG_OUTPUT_PARAM_INVAILD_ERROR, "output-rows",
		"SyntaxError: Invalid token: tRbracket"))

	_, err = getArrayIndexValue("vpcs[1[]", paramMap4, "output-rows")
	EqualError(t, err, GetMessageWithTwoParam(MSG_OUTPUT_PARAM_INVAILD_ERROR, "output-rows",
		`strconv.Atoi: parsing "1[": invalid syntax`))

	_, err = getArrayIndexValue("vpcs[0]", paramMap4, "output-rows")
	assert.Nil(t, err)
}

func TestGetCurLen(t *testing.T) {
	cur := &Column{Width: 3}
	res := getCurLen(cur, paramMap4)
	assert.Equal(t, 221, res)

	res = getCurLen(cur, paramMap4["vpcs"])
	assert.Equal(t, 62, res)
}

func TestGetBasicKindMaxLen(t *testing.T) {
	outputDef := &OutputInfo{Fields: []string{TableNum, "enterprise_project_id"}, FilterExpression: "enterprise_project_id"}
	res := getBasicKindMaxLen(outputDef, paramMap1["enterprise_project_id"])
	assert.Equal(t, map[string]int{TableNum: 3, "enterprise_project_id": 21, "lineLen": 24}, res)
}

func TestGetBasicKind(t *testing.T) {
	outputDef := &OutputInfo{Fields: []string{}, FilterExpression: "enterprise_project_id", TableColsKey: "output-cols"}
	str, err := getBasicKind(outputDef, nil, 120)
	assert.Equal(t, NullString, str)
	EqualError(t, err, fmt.Sprint(UseError, GetMessageWithOneParam(MSG_MISS_TABLE_PARAM_ERROR, "output-cols")))

	outputDef = &OutputInfo{Fields: []string{"enterprise_project_id"}, FilterExpression: "test", TableColsKey: "output-cols"}
	str, err = getBasicKind(outputDef, nil, 120)
	assert.Equal(t, NullString, str)
	EqualError(t, err, fmt.Sprint(UseError, GetMessageWithTwoParam(MSG_OUTPUT_ROWS_PARAM_INCORRECT_ERROR, "output-cols", "enterprise_project_id")))

	outputDef = &OutputInfo{Fields: []string{"enterprise_project_id"}, FilterExpression: "enterprise_project_id", TableColsKey: "output-cols"}
	str, err = getBasicKind(outputDef, nil, 120)
	assert.Contains(t, str, "|Enterprise_project_id|")
	assert.Nil(t, err)

	outputDef = &OutputInfo{Fields: []string{TableNum, "enterprise_project_id"}, FilterExpression: "test", TableColsKey: "output-cols"}
	str, err = getBasicKind(outputDef, nil, 120)
	assert.Equal(t, NullString, str)
	EqualError(t, err, fmt.Sprint(UseError, GetMessageWithTwoParam(MSG_OUTPUT_ROWS_PARAM_INCORRECT_ERROR, "output-cols", "enterprise_project_id")))

	outputDef = &OutputInfo{Fields: []string{TableNum, "enterprise_project_id", "aa"}, FilterExpression: "test", TableColsKey: "output-cols"}
	str, err = getBasicKind(outputDef, nil, 120)
	assert.Equal(t, NullString, str)
	EqualError(t, err, fmt.Sprint(UseError, GetMessageWithOneParam(MSG_PARAM_INVALID_VALUE_ERROR, "output-cols")))
}

func TestGetTerminalWide(t *testing.T) {
	terminalWide := getTerminalWide()
	assert.Equal(t, 120, terminalWide)
}

func TestCompleteColumns(t *testing.T) {
	outputDef := &OutputInfo{Fields: []string{TableNum, "enterprise_project_id"}, FilterExpression: "enterprise_project_id", TableRowsKey: "output-rows"}
	err := completeColumns(outputDef, paramMap1)
	EqualError(t, err, GetMessageWithTwoParam(MSG_NOT_SPECIFY_COLUMN_FIELD_ERROR, "output-rows", "enterprise_project_id"))

	var param []interface{}
	err = completeColumns(outputDef, param)
	EqualError(t, err, GetMessageWithTwoParam(MSG_NOT_SPECIFY_COLUMN_FIELD_ERROR, "output-rows", "enterprise_project_id"))

	err = completeColumns(outputDef, paramMap4["vpcs"])
	assert.Nil(t, err)

	param = append(param, "test")
	err = completeColumns(outputDef, param)
	assert.Nil(t, err)
}

func TestTableOutput(t *testing.T) {
	outputTest := `{
  "request_id": "testRequestId",
  "vpcs": [
    {"id": "testVpcId1","name": "vpc-55cb"},
    {"id": "testVpcId2","name": "huaweicloud_vpc_01"
    }],
  "page_info": {
    "previous_marker": "testPreviousMarker",
    "current_count": 18
  }}`
	opi := &OutputInfo{
		OutputFormat:     TableFormat,
		TableRowsKey:     "output-rows",
		TableColsKey:     "cli-output-cols",
		Fields:           []string{TableNum, "id"},
		FilterExpression: "vpcs[]"}
	tableRes, err := TableOutput(opi, outputTest)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	except := `+---+----------+
|No.|    Id    |
+---+----------+
| 1 |testVpcId1|
+---+----------+
| 2 |testVpcId2|
+---+----------+
`
	assert.Equal(t, except, tableRes)
	opi.FilterExpression = "vpc[]"
	tableRes, err = TableOutput(opi, outputTest)
	EqualError(t, err, fmt.Sprint(UseError, GetMessageWithTwoParam(MSG_OUTPUT_KNOWN_ERROR, TableFormat,
		GetMessageWithTwoParam(MSG_OUTPUT_ROWS_PARAM_INCORRECT_ERROR, opi.TableRowsKey, "vpc"))))
	assert.Equal(t, PrettyJsonStr(outputTest), tableRes)
}

func TestSystemCmdOutput_complex(t *testing.T) {
	opi := &OutputInfo{OutputFormat: RawFormat, QueryOutput: &Output{Format: TsvFormat, Query: "response_body.token.catalog[0].endpoints[0].[interface,region,region_id,url]"}}
	bodyStr := `{"response_body": {"token": {"expires_at": "2021-08-07T02:44:04.178000Z","methods": ["test"],"catalog": [
                {"endpoints": [{"id": "testId","interface": "public","region": "br-iaas-odin1","region_id": "br-iaas-odin1","url": "requestSchema://test.endpoint/v1/testId"}],
                "name": "dss","type": "dss"}]}}}`
	ProcessOutput(bodyStr, opi, write)
	except := "public\tbr-iaas-odin1\tbr-iaas-odin1\trequestSchema://test.endpoint/v1/testId\n\n"
	assert.Equal(t, except, write.String())
	write.Reset()
	opi = &OutputInfo{OutputFormat: RawFormat, FilterExpression: "response_body.token.catalog[0].endpoints[0].[interface,region,region_id,url]"}
	ProcessOutput(bodyStr, opi, write)
	except = LeftBracket + NewlineSeparator + `  "public",` + NewlineSeparator + `  "br-iaas-odin1",` + NewlineSeparator +
		`  "br-iaas-odin1",` + NewlineSeparator + `  "requestSchema://test.endpoint/v1/testId"` + NewlineSeparator +
		RightBracket + NewlineSeparator
	assert.Equal(t, except, write.String())
	write.Reset()
	opi = &OutputInfo{OutputFormat: TableFormat, Fields: []string{TableNum, "interface", "region", "region_id", "url"},
		FilterExpression: "response_body.token.catalog[0].endpoints[0]"}
	ProcessOutput(bodyStr, opi, write)
	except = `+---+---------+-------------+-------------+---------------------------------------+
|No.|Interface|   Region    |  Region_id  |                  Url                  |
+---+---------+-------------+-------------+---------------------------------------+
| 1 | public  |br-iaas-odin1|br-iaas-odin1|requestSchema://test.endpoint/v1/testId|
+---+---------+-------------+-------------+---------------------------------------+

`
	assert.Equal(t, except, write.String())
	write.Reset()
}

func TestQuoteSpecialKey(t *testing.T) {
	v := quoteSpecialColKey("test")
	assert.Equal(t, "test", v)
	v = quoteSpecialColKey("test case")
	assert.Equal(t, `"test case"`, v)
	v = quoteSpecialColKey("中文")
	assert.Equal(t, `"中文"`, v)
	v = quoteSpecialColKey(`"test中文"`)
	assert.Equal(t, `"test中文"`, v)
}

func TestGetTableLines_En(t *testing.T) {
	opi := &OutputInfo{
		OutputFormat: TableFormat,
		FilterExpression: `[].{"Product Name":product_short,"Error Code":error_code,"Error Message":error_message,` +
			`"Description":error_description,"Action":error_solution}`,
		Fields: []string{TableNum, "Product Name", "Error Code", "Error Message", "Description", "Action"},
	}
	es := []interface{}{
		map[string]interface{}{
			"error_code":        "Common.0011",
			"error_description": "Failed to query JobVO using jobId.",
			"error_message":     "query job fail.",
			"error_solution": "Check whether the jobId value is correct. If the jobId value is correct," +
				" check whether the request is delivered to the target EVS service node. " +
				"If the request has been delivered, contact customer service to locate the fault.",
			"product_short": "EVS",
		}}
	tableLines, err := GetTableLines(opi, es)
	assert.Nil(t, err)
	except := `+---+------------+-----------+---------------+----------------------------------+----------------------------------+
|No.|Product Name|Error Code | Error Message |           Description            |              Action              |
+---+------------+-----------+---------------+----------------------------------+----------------------------------+
| 1 |    EVS     |Common.0011|query job fail.|Failed to query JobVO using jobId.|Check whether the jobId value is c|
|   |            |           |               |                                  |orrect. If the jobId value is corr|
|   |            |           |               |                                  |ect, check whether the request is |
|   |            |           |               |                                  |delivered to the target EVS servic|
|   |            |           |               |                                  |e node. If the request has been de|
|   |            |           |               |                                  |livered, contact customer service |
|   |            |           |               |                                  |       to locate the fault.       |
+---+------------+-----------+---------------+----------------------------------+----------------------------------+
`
	assert.Equal(t, except, tableLines)
}

func TestGetTableLines_Cn(t *testing.T) {
	opi := &OutputInfo{
		OutputFormat: TableFormat,
		FilterExpression: `[].{"产品名称":product_short,"错误码":error_code,"错误信息":error_message,` +
			`"描述":error_description,"处理措施":error_solution}`,
		Fields: []string{TableNum, "产品名称", "错误码", "错误信息", "描述", "处理措施"},
	}
	es := []interface{}{
		map[string]interface{}{
			"error_code":        "Common.0011",
			"error_description": "租户ID错误。租户ID就是项目ID。",
			"error_message":     "query job fail.",
			"error_solution": "确认jobId是否正确？！如jobId正确则确认请求是否发到（对应的）《EVS服务节点》，" +
				"如请求已发送，则联系客服定位原因；若请求未发送，请联系客服将请求发到对应的【EVS服务节点，如：test】。",
			"product_short": "EVS",
		},
		map[string]interface{}{
			"error_code":        "Common.0011",
			"error_description": "通过JobID查询JobVO错误。",
			"error_message":     "query job fail.",
			"error_solution": "确认〔jobId〕是否正确、如jobId正确则确认请求是否发到对应的「EVS服务节点」，" +
				"〈＆如请求已发送，则联系客服定位原因～〉;若请求未发送，请联系客服将请求发到对应的『EVS服务节点』。",
			"product_short": "EVS",
		},
	}
	tableLines, err := GetTableLines(opi, es)
	assert.Nil(t, err)
	except := `+---+--------+-----------+---------------+------------------------------------+------------------------------------+
|No.|产品名称|  错误码   |   错误信息    |                描述                |              处理措施              |
+---+--------+-----------+---------------+------------------------------------+------------------------------------+
| 1 |  EVS   |Common.0011|query job fail.|   租户ID错误。租户ID就是项目ID。   |确认jobId是否正确？！如jobId正确则确|
|   |        |           |               |                                    |认请求是否发到（对应的）《EVS服务节 |
|   |        |           |               |                                    |点》，如请求已发送，则联系客服定位原|
|   |        |           |               |                                    |因；若请求未发送，请联系客服将请求发|
|   |        |           |               |                                    |到对应的【EVS服务节点，如：test】。 |
+---+--------+-----------+---------------+------------------------------------+------------------------------------+
| 2 |  EVS   |Common.0011|query job fail.|      通过JobID查询JobVO错误。      |确认〔jobId〕是否正确、如jobId正确则|
|   |        |           |               |                                    |确认请求是否发到对应的「EVS服务节点 |
|   |        |           |               |                                    |」，〈＆如请求已发送，则联系客服定位|
|   |        |           |               |                                    |原因～〉;若请求未发送，请联系客服将 |
|   |        |           |               |                                    |  请求发到对应的『EVS服务节点』。   |
+---+--------+-----------+---------------+------------------------------------+------------------------------------+
`
	assert.Equal(t, except, tableLines)
}
