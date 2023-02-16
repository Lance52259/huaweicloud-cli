// Copyright (c) Huawei Technologies Co., Ltd. 2020-2022. All rights reserved.
package util

import (
	"bytes"
	"container/list"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/jmespath/go-jmespath"
	"golang.org/x/term"
	"io"
	"os"
	"reflect"
	"strconv"
	"strings"
	"unicode"
)

var minColWide = 3

// 当命令中指定--cli-output-rows、--cli-output-cols时，将originBody字符串表格化输出
func TableOutput(outputDef *OutputInfo, originBody string) (string, error) {
	processedBody := unicodeToChinese(originBody)
	var value interface{}
	if err := json.Unmarshal([]byte(processedBody), &value); err != nil {
		CLIDebug("An error occurred when outputting table data. Cause: " + err.Error())
		return PrettyJsonStr(processedBody), UseTagError(GetMessageWithTwoParam(MSG_OUTPUT_KNOWN_ERROR, TableFormat, err.Error()))
	}
	tableLines, err := GetTableLines(outputDef, value)
	if err != nil {
		return PrettyJsonStr(processedBody), UseTagError(GetMessageWithTwoParam(MSG_OUTPUT_KNOWN_ERROR, TableFormat, err.Error()))
	}
	return tableLines, nil
}

// 当命令中指定--cli-output-rows、--cli-output-cols时，从value中获取table格式的字符串
func GetTableLines(outputDef *OutputInfo, value interface{}) (string, error) {
	// 根元素处理
	handled, err := rootElementHandle(outputDef, value)
	if err != nil {
		return NullString, UseTagError(err)
	}
	// 获取指定层级的值
	specifiedValue, err := getValue(outputDef, handled)
	if err != nil {
		return NullString, UseTagError(err)
	}
	// 获取终端宽度
	terminalWide := getTerminalWide()
	colValueKind := reflect.TypeOf(specifiedValue).Kind()
	if operationFunc, ok := getLineColsAndValues[colValueKind]; ok {
		return operationFunc(outputDef, specifiedValue, terminalWide)
	} else {
		// 不支持的类型
		return NullString, CliTagError(GetMessageWithOneParam(MSG_UNSUPPORTED_PRINT_ERROR, colValueKind.String()))
	}
}

// 当命令中指定--cli-output-rows、--cli-output-cols时，获取表格化输出指定层级的值
func getValue(outputDef *OutputInfo, value interface{}) (interface{}, error) {
	var specifiedValue interface{}
	var err error
	// 兼容旧版本--output-rows="vpcs[2],[5]"格式的输入
	if strings.Contains(outputDef.FilterExpression, "],[") {
		specifiedValue, err = compatibleInput(outputDef, value)
		if err != nil {
			return nil, err
		}
	} else {
		specifiedValue, err = getSpecifiedValueForTable(outputDef.FilterExpression, value, outputDef.TableRowsKey)
		if err != nil {
			return nil, err
		}
	}
	return specifiedValue, nil
}

// 当命令中指定--cli-output-rows、--cli-output-cols时，处理表格化输出的根元素
func rootElementHandle(outputDef *OutputInfo, value interface{}) (interface{}, error) {
	if outputDef.FilterExpression != NullString {
		return value, nil
	}
	Warnln(GetMessage(MSG_ROOT_ELEMENT_EXPLAIN_ERROR))
	for _, col := range outputDef.Fields {
		if col == TableNum {
			continue
		}
		if _, err := getSpecifiedValueForTable(col, value, outputDef.TableColsKey); err != nil {
			return nil, err
		}
	}
	valueTemp := map[string]interface{}{
		CliShortName: value,
	}
	outputDef.FilterExpression = CliShortName
	return valueTemp, nil
}

// 兼容旧版本--output-rows="ListAllMyBucketsResult.Buckets.Bucket[2],[5]"格式的输入
func compatibleInput(outputDef *OutputInfo, value interface{}) (interface{}, error) {
	tempPath, indexArray, err := getRealPath(outputDef.FilterExpression, outputDef)
	if err != nil {
		return nil, err
	}
	specifiedValue, err := getSpecifiedValueForTable(outputDef.FilterExpression, value, outputDef.TableRowsKey)
	if err != nil {
		return nil, err
	}
	if reflect.TypeOf(specifiedValue).Kind() != reflect.Array && reflect.TypeOf(specifiedValue).Kind() != reflect.Slice {
		return nil, errors.New(GetMessageWithTwoParam(MSG_OUTPUT_ROWS_PARAM_NOT_ARRAY_ERROR, outputDef.TableRowsKey, tempPath))
	}
	var tempValues []interface{}
	if specValues, ok := specifiedValue.([]interface{}); ok {
		currentField := tempPath[:strings.Index(tempPath, LeftBracket)]
		for _, v := range indexArray {
			index, err := strconv.Atoi(v)
			if err != nil {
				return nil, errors.New(GetMessageWithThreeParam(MSG_ROWS_PARAM_INDEX_ERROR, outputDef.TableRowsKey, currentField, v))
			}
			currentFieldLen := reflect.ValueOf(specifiedValue).Len()
			if index >= currentFieldLen {
				return nil, errors.New(GetMessageWithFourParam(MSG_ROWS_PARAM_OUT_RANGE_ERROR, outputDef.TableRowsKey, currentField, strconv.Itoa(currentFieldLen), v))
			}
			tempValues = append(tempValues, specValues[index])
		}
	}
	return tempValues, nil
}

func getRealPath(path string, outputDef *OutputInfo) (string, []string, error) {
	var indexArray []string
	if oldInput := strings.Index(path, "],["); oldInput > 0 {
		dots := 0
		if strings.Contains(path, Separator) {
			lastDots := strings.LastIndex(path, Separator)
			dots = lastDots + 1
			path = path[dots:]
		}
		tempPathBrackets := strings.Index(path, LeftBracket)
		indexStr := path[tempPathBrackets:]
		indexNumbers := strings.ReplaceAll(strings.ReplaceAll(indexStr, LeftBracket, NullString), RightBracket, NullString)
		if (len(indexStr)-len(indexNumbers))%2 != 0 {
			return NullString, indexArray, fmt.Errorf(GetMessageWithOneParam(MSG_OUTPUT_ROWS_BRACKET_MISSING_ERROR, outputDef.TableRowsKey))
		}
		indexArray = strings.Split(indexNumbers, Comma)
		if (len(indexStr)-len(indexNumbers))/2 != len(indexArray) {
			return NullString, indexArray, fmt.Errorf(GetMessageWithOneParam(MSG_OLD_INPUT_ROWS_SYNTAX_ERROR, outputDef.TableRowsKey))
		}
		outputDef.FilterExpression = outputDef.FilterExpression[:dots+tempPathBrackets]
	}
	return path, indexArray, nil
}

// 当命令中指定--cli-output-rows、--cli-output-cols时，表格化输出，打印map类型数据
func getMapKind(outputDef *OutputInfo, specifiedValue interface{}, terminalWide int) (string, error) {
	CLIDebug("Printing map data…")
	// 校验cols中字段
	if err := checkCols(specifiedValue, outputDef); err != nil {
		return NullString, UseTagError(err)
	}

	lineCols := list.New()
	// 组装表头信息
	if err := tableHeaderAssemble(lineCols, outputDef.Fields, terminalWide, outputDef.TableColsKey); err != nil {
		return NullString, UseTagError(err)
	}

	// 获取列宽
	colParam := ColDefinition{
		cols:  lineCols,
		value: specifiedValue,
		count: 0,
		path:  NullString,
	}
	maxLengthMap := getMaxLength(colParam, outputDef.TableColsKey)
	if maxLengthMap == nil {
		return NullString, UseTagError(GetMessage(MSG_GET_TABLE_COLS_WIDE_ERROR))
	}
	colLengthMap := getColWides(maxLengthMap, terminalWide)
	// 组装表格内容
	rowParam := RowDefinition{
		cols:   lineCols,
		value:  specifiedValue,
		num:    1,
		colLen: colLengthMap,
	}
	rowValue := getColsRowValue(rowParam, outputDef.TableColsKey)
	if rowValue == nil {
		return NullString, UseTagError(GetMessage(MSG_GET_TABLE_COLS_CONTENT_ERROR))
	}
	lineValues := list.New()
	lineValues.PushBack(rowValue)
	return buildStandardTableContent(lineCols, lineValues, true), nil
}

// 当命令中指定--cli-output-rows、--cli-output-cols时，表格化输出，打印数组或切片类型的数据
func getArrayKind(outputDef *OutputInfo, specifiedValue interface{}, terminalWide int) (string, error) {
	CLIDebug("Printing array or slice data…")
	count := reflect.ValueOf(specifiedValue).Len()
	if count <= 0 {
		return NullString, UseTagError(GetMessage(MSG_TABLE_OUTPUT_NOT_SLICE_ERROR))
	}
	if err := checkFields(outputDef, specifiedValue); err != nil {
		return NullString, UseTagError(err)
	}
	lineCols := list.New()
	// 组装表头信息
	if err := tableHeaderAssemble(lineCols, outputDef.Fields, terminalWide, outputDef.TableColsKey); err != nil {
		return NullString, UseTagError(err)
	}
	// 获取列宽
	var values = make(map[string]interface{})
	values[CliShortName] = specifiedValue

	colParam := ColDefinition{
		cols:  lineCols,
		value: values,
		count: count,
		path:  CliShortName + "[" + Asterisk + "].",
	}
	maxLengthMap := getMaxLength(colParam, outputDef.TableColsKey)
	if maxLengthMap == nil {
		return NullString, UseTagError(GetMessage(MSG_GET_TABLE_COLS_WIDE_ERROR))
	}
	colLengthMap := getColWides(maxLengthMap, terminalWide)

	// 组装表格内容
	lineValues := list.New()
	rowParam := RowDefinition{
		cols:   lineCols,
		colLen: colLengthMap,
	}
	for index := 0; index < count; index++ {
		rowParam.value = specifiedValue.([]interface{})[index]
		rowParam.num = index + 1
		rowValue := getColsRowValue(rowParam, outputDef.TableColsKey)
		if rowValue == nil {
			return NullString, UseTagError(GetMessage(MSG_GET_TABLE_COLS_CONTENT_ERROR))
		}
		lineValues.PushBack(rowValue)
	}
	return buildStandardTableContent(lineCols, lineValues, true), nil
}

func checkFields(outputDef *OutputInfo, specifiedValue interface{}) error {
	// 补全待打印的列
	if len(outputDef.Fields) == 0 || len(outputDef.Fields) == 1 && strings.EqualFold(outputDef.Fields[0], TableNum) {
		return completeColumns(outputDef, specifiedValue)
	} else {
		// 校验cols中字段
		return checkCols(specifiedValue, outputDef)
	}
}

func checkCols(specifiedValue interface{}, outputDef *OutputInfo) error {
	if valMap, ok := specifiedValue.(map[string]interface{}); ok {
		for _, v := range outputDef.Fields {
			if v == TableNum {
				continue
			}
			if _, ok := valMap[v]; !ok {
				return fmt.Errorf(GetMessageWithTwoParam(MSG_OUTPUT_ROWS_PARAM_INCORRECT_ERROR, outputDef.TableColsKey, v))
			}
		}
		return nil
	}
	specifiedValueSlice, ok := specifiedValue.([]interface{})
	if !ok {
		return nil
	}
	var mapKeys []string
	for _, value := range specifiedValueSlice {
		if valMap, ok := value.(map[string]interface{}); ok {
			for paramKey := range valMap {
				mapKeys = append(mapKeys, paramKey)
			}
		}
	}
	for _, v := range outputDef.Fields {
		if v == TableNum {
			continue
		}
		if !IsElemInSlice(v, mapKeys) {
			return fmt.Errorf(GetMessageWithTwoParam(MSG_OUTPUT_ROWS_PARAM_INCORRECT_ERROR, outputDef.TableColsKey, v))
		}
	}
	return nil
}

// 当命令中指定--cli-output-rows、--cli-output-cols时，表格化输出，打印普通类型数据
func getBasicKind(outputDef *OutputInfo, specifiedValue interface{}, terminalWide int) (string, error) {
	CLIDebug("Printing basic data…")
	lineCols := list.New()
	paths := strings.Split(outputDef.FilterExpression, Separator)
	if len(outputDef.Fields) == 0 {
		return NullString, UseTagError(GetMessageWithOneParam(MSG_MISS_TABLE_PARAM_ERROR, outputDef.TableColsKey))

	}
	if len(outputDef.Fields) == 1 && outputDef.Fields[0] != TableNum && outputDef.Fields[0] != paths[len(paths)-1] {
		return NullString, UseTagError(GetMessageWithTwoParam(MSG_OUTPUT_ROWS_PARAM_INCORRECT_ERROR, outputDef.TableColsKey, outputDef.Fields[0]))
	}
	if len(outputDef.Fields) == 2 && outputDef.Fields[0] == TableNum && outputDef.Fields[1] != paths[len(paths)-1] {
		return NullString, UseTagError(GetMessageWithTwoParam(MSG_OUTPUT_ROWS_PARAM_INCORRECT_ERROR, outputDef.TableColsKey, outputDef.Fields[1]))
	}
	if len(outputDef.Fields) == 2 && outputDef.Fields[0] != TableNum || len(outputDef.Fields) > 2 {
		return NullString, UseTagError(GetMessageWithOneParam(MSG_PARAM_INVALID_VALUE_ERROR, outputDef.TableColsKey))
	}

	// 组装表头信息
	if err := tableHeaderAssemble(lineCols, outputDef.Fields, terminalWide, outputDef.TableColsKey); err != nil {
		return NullString, UseTagError(err)
	}

	maxLengthMap := getBasicKindMaxLen(outputDef, specifiedValue)
	colLengthMap := getColWides(maxLengthMap, terminalWide)

	// 组装表格内容
	row := make([]string, len(outputDef.Fields))
	getBasicKindRowValue(lineCols, specifiedValue, colLengthMap, row)
	lineValues := list.New()
	lineValues.PushBack(row)

	return buildStandardTableContent(lineCols, lineValues, true), nil
}

// 组装表头信息
func tableHeaderAssemble(lineCols *list.List, colArray []string, terminalWide int, colsParamKey string) error {
	if len(colArray) == 1 && colArray[0] == TableNum || len(colArray) == 0 {
		return fmt.Errorf(GetMessageWithOneParam(MSG_MISS_TABLE_PARAM_ERROR, colsParamKey))
	}
	if len(colArray)+1+len(colArray)*minColWide > terminalWide {
		return fmt.Errorf(GetMessage(MSG_TOO_MANY_COLUMNS_TO_DISPLAY_ERROR))
	}
	var width int
	for _, val := range colArray {
		chineseWordCount := (len(val) - len([]rune(val)))/2
		// 计算表头的文字长度，如果包含中文，打印时一个中文实际等于两个英文的宽度，故长度计算时多加一倍中文长度
		if width = len([]rune(val))+chineseWordCount; width < minColWide {
			width = minColWide
		}
		column := Column{
			Name:  val,
			Label: strings.Title(val),
			Width: width,
			Align: AlignCentre,
		}
		lineCols.PushBack(&column)
	}
	return nil
}

func getSpecifiedValueForTable(tablePath string, value interface{}, paramKey string) (interface{}, error) {
	value, err := getSpecifiedValueForJson(tablePath, value, paramKey)
	if err != nil {
		return nil, err
	}
	if value == nil {
		return nil, fmt.Errorf(GetMessageWithOneParam(MSG_NOT_ROOT_ELEMENT_ERROR, paramKey))
	}
	return value, nil
}

func getSpecifiedValueForJson(tablePath string, value interface{}, paramKey string) (interface{}, error) {
	colValues, err := getPathValue(tablePath, value, paramKey)
	if err != nil {
		return nil, err
	}
	if colValues != nil {
		return colValues, nil
	}
	paths := strings.Split(tablePath, Separator)
	pathsLen := len(paths)
	for index, path := range paths {
		val, err := jmespath.Search(path, value)
		if err == nil {
			if val != nil {
				value = val
				continue
			}
			if !strings.Contains(path, RightBracket) && !strings.Contains(path, LeftBracket) {
				return nil, fmt.Errorf(GetMessageWithTwoParam(MSG_OUTPUT_ROWS_PARAM_INCORRECT_ERROR, paramKey, path))
			}
			if err := handleIncorrectFiled(path, value, paramKey); err != nil {
				return nil, err
			}
			return nil, fmt.Errorf(GetMessageWithTwoParam(MSG_OUTPUT_ROWS_PARAM_INCORRECT_ERROR, paramKey, path))
		}
		valMap, ok := value.(map[string]interface{})
		if !ok {
			if index == pathsLen-1 {
				value = fmt.Sprint(value)
				continue
			}
			return nil, fmt.Errorf(GetMessageWithTwoParam(MSG_OUTPUT_ROWS_PARAM_INCORRECT_ERROR, paramKey, path))
		}
		if strings.Contains(path, RightBracket) || strings.Contains(path, LeftBracket) {
			if value, err = getArrayIndexValue(path, valMap, paramKey); err != nil {
				return nil, err
			}
		} else if value, ok = valMap[path]; !ok {
			return nil, fmt.Errorf(GetMessageWithTwoParam(MSG_OUTPUT_ROWS_PARAM_INCORRECT_ERROR, paramKey, path))
		}

	}
	return value, nil
}

func getPathValue(tablePath string, value interface{}, paramKey string) (interface{}, error) {
	colValues, err := jmespath.Search(tablePath, value)
	if err == nil {
		if colValues == nil {
			return nil, nil
		}
		return colValues, nil
	}
	if strings.Contains(err.Error(), "tNumber") || strings.Contains(err.Error(), "Expected identifier, lbracket, or lbrace") {
		return nil, nil
	}
	if strings.Contains(err.Error(), "Expected tRbracket, received: tComma") {
		return nil, fmt.Errorf(GetMessageWithOneParam(MSG_OUTPUT_ROWS_SYNTAX_ERROR, paramKey))
	}
	if strings.Contains(err.Error(), "SyntaxError: Unknown char:") {
		return nil, fmt.Errorf(GetMessageWithOneParam(MSG_OUTPUT_ROWS_CN_COLON_ERROR, paramKey))
	}
	if strings.Contains(err.Error(), "Unexpected token at the end of the expression: tRbracket") {
		return nil, fmt.Errorf(GetMessageWithOneParam(MSG_OUTPUT_ROWS_BRACKET_ERROR, paramKey))
	}
	if strings.Contains(err.Error(), "Expected tRbracket, received: tEOF") {
		return nil, fmt.Errorf(GetMessageWithTwoParam(MSG_OUTPUT_ROWS_EXPRESSION_ERROR, paramKey, RightBracket))
	}
	return nil, fmt.Errorf(GetMessageWithTwoParam(MSG_OUTPUT_PARAM_INVAILD_ERROR, paramKey, err.Error()))
}

func handleIncorrectFiled(path string, value interface{}, paramKey string) error {
	indexOfLeft := strings.Index(path, LeftBracket)
	if indexOfLeft < 0 {
		return fmt.Errorf(GetMessageWithTwoParam(MSG_OUTPUT_ROWS_EXPRESSION_ERROR, paramKey, LeftBracket))
	}
	indexOfRight := strings.Index(path, RightBracket)
	if indexOfRight < 0 {
		return fmt.Errorf(GetMessageWithTwoParam(MSG_OUTPUT_ROWS_EXPRESSION_ERROR, paramKey, RightBracket))
	}
	// 检查数组字段是否正确
	tempPath := path[:indexOfLeft]
	if tempPath != NullString {
		val, err := jmespath.Search(tempPath, value)
		if err != nil {
			return fmt.Errorf(GetMessageWithTwoParam(MSG_OUTPUT_PARAM_INVAILD_ERROR, paramKey, err.Error()))
		}
		if val == nil {
			return fmt.Errorf(GetMessageWithTwoParam(MSG_OUTPUT_ROWS_PARAM_INCORRECT_ERROR, paramKey, tempPath))
		}
		value = val
	}
	// 检查数组字段索引是否正确
	pathValue := path[indexOfLeft+1 : indexOfRight]
	return handleArrayIndexError(value, pathValue, paramKey, tempPath)
}

func handleArrayIndexError(val interface{}, pathValue, paramKey, tempPath string) error {
	if valArray, ok := val.([]interface{}); ok {
		index, err := strconv.Atoi(pathValue)
		if err != nil {
			return fmt.Errorf(GetMessageWithTwoParam(MSG_OUTPUT_PARAM_INVAILD_ERROR, paramKey, err.Error()))
		}
		if index >= len(valArray) {
			return fmt.Errorf(GetMessageWithFourParam(MSG_ROWS_PARAM_OUT_RANGE_ERROR, paramKey, tempPath, strconv.Itoa(len(valArray)), pathValue))
		}
		return nil
	}
	return fmt.Errorf(GetMessageWithTwoParam(MSG_OUTPUT_ROWS_PARAM_NOT_ARRAY_ERROR, paramKey, tempPath))
}

func getArrayIndexValue(path string, valMap map[string]interface{}, paramKey string) (interface{}, error) {
	indexOfLeft := strings.Index(path, LeftBracket)
	if indexOfLeft < 0 {
		return nil, fmt.Errorf(GetMessageWithTwoParam(MSG_OUTPUT_ROWS_EXPRESSION_ERROR, paramKey, LeftBracket))
	}
	// 检查数组字段是否正确
	tempPath := path[:indexOfLeft]
	arrayValue, ok := valMap[tempPath]
	if !ok {
		return nil, fmt.Errorf(GetMessageWithTwoParam(MSG_OUTPUT_ROWS_PARAM_INCORRECT_ERROR, paramKey, tempPath))
	}
	// 检查数组字段索引是否正确
	indexOfRight := strings.Index(path, RightBracket)
	if indexOfRight < 0 || indexOfRight < indexOfLeft {
		return nil, fmt.Errorf(GetMessageWithTwoParam(MSG_OUTPUT_ROWS_EXPRESSION_ERROR, paramKey, RightBracket))
	}
	pathValue := path[indexOfLeft : indexOfRight+1]
	val, err := getPathValue(pathValue, arrayValue, paramKey)
	if err != nil {
		return nil, err
	}
	if val == nil {
		if err := handleArrayIndexError(arrayValue, path[indexOfLeft+1:indexOfRight], paramKey, path); err != nil {
			return nil, err
		}
		return nil, fmt.Errorf(GetMessageWithTwoParam(MSG_OUTPUT_ROWS_PARAM_NOT_ARRAY_ERROR, paramKey, path))
	}
	return val, nil
}

// 获取终端宽度,获取失败时默认宽度120
func getTerminalWide() int {
	terminalWide, _, err := term.GetSize(int(os.Stdout.Fd()))
	if err != nil {
		Warnln(GetMessage(MSG_OUTPUT_CHANGE_TERMINAL_ERROR))
		terminalWide = 120
	}
	return terminalWide
}

// 若获取的表格总宽超过终端宽度，则重新定义各列的宽度
func getColWides(wideMap map[string]int, terminalWide int) (resultMap map[string]int) {
	lineLen := wideMap["lineLen"]
	delete(wideMap, "lineLen")
	if lineLen+len(wideMap)+1 <= terminalWide {
		resultMap = wideMap
		return
	}
	resultMap = make(map[string]int)
	getWides(wideMap, resultMap, terminalWide)
	return
}

func getWides(wideMap, resultMap map[string]int, totalWide int) {
	if len(wideMap) <= 0 {
		return
	}
	var lens int
	var colCount int
	avg := (totalWide - len(wideMap) - 2) / len(wideMap)
	flag := true
	for j, k := range wideMap {
		if k <= avg {
			resultMap[j] = k
			lens += k
			delete(wideMap, j)
			flag = false
			colCount++
		}
	}
	if flag {
		for j := range wideMap {
			resultMap[j] = avg
		}
		return
	}
	totalWide = totalWide - lens - colCount - 2
	getWides(wideMap, resultMap, totalWide)
}

// 同时根据表头和表体的内容，获取该列的长度，并获取表格总列宽
func getMaxLength(colParam ColDefinition, colsParamKey string) map[string]int {
	var resultMap = make(map[string]int)
	var lineLen int
	col := colParam.cols.Front()
	for col != nil {
		cur, ok := col.Value.(*Column)
		if !ok {
			col = col.Next()
			continue
		}
		resultMap[cur.Name] = cur.Width
		if cur.Name == TableNum {
			if cur.Width < len(strconv.Itoa(colParam.count)) {
				resultMap[cur.Name] = len(strconv.Itoa(colParam.count))
			}
			lineLen += resultMap[cur.Name]
			col = col.Next()
			continue
		}
		filedValue, err := getSpecifiedValueForTable(colParam.path+quoteSpecialColKey(cur.Name), colParam.value, colsParamKey)
		if err != nil {
			resultMap[cur.Name] = cur.Width
			lineLen += resultMap[cur.Name]
			col = col.Next()
			continue
		}
		resultMap[cur.Name] = getCurLen(cur, filedValue)
		lineLen += resultMap[cur.Name]
		col = col.Next()
	}
	if lineLen > 0 {
		resultMap["lineLen"] += lineLen
	}
	return resultMap
}

func getCurLen(cur *Column, filedValue interface{}) int {
	length := cur.Width
	if slice, ok := filedValue.([]interface{}); ok {
		for _, v := range slice {
			value := fmt.Sprint(v)
			if len(value) > length {
				length = len(value)
			}
		}
	} else {
		valStr := fmt.Sprint(filedValue)
		if len(valStr) > length {
			length = len(valStr)
		}
	}
	return length
}

// 组装表格头部信息
func getStandardTableFrameLines(cols *list.List) (frameLines [2]strings.Builder, frameLineMap map[int]strings.Builder) {
	var maxCount int
	for e := cols.Front(); e != nil; {
		result := alignCellOfTable(e.Value.(*Column).Label, AlignCentre, e.Value.(*Column).Width)
		count := len(strings.Split(result, NewlineSeparator))
		if count > maxCount {
			maxCount = count
		}
		e = e.Next()
	}
	writeRune(&frameLines[0], '+')
	frameLineMap = make(map[int]strings.Builder)
	for k := 0; k < maxCount; k++ {
		writeRune(&frameLines[1], '|')
		for e := cols.Front(); e != nil; {
			if k == maxCount-1 {
				writeString(&frameLines[0], strings.Repeat(ParamOnePrefix, e.Value.(*Column).Width))
			}
			value := alignCellOfTable(e.Value.(*Column).Label, AlignCentre, e.Value.(*Column).Width)
			valueSlice := strings.Split(value, NewlineSeparator)
			if len(valueSlice) > k {
				writeString(&frameLines[1], alignCellOfTable(valueSlice[k], AlignCentre, e.Value.(*Column).Width))
				writeRune(&frameLines[1], '|')
			} else {
				value := strings.Repeat(OneSpaceStr, e.Value.(*Column).Width)
				writeString(&frameLines[1], value)
				writeRune(&frameLines[1], '|')
			}
			e = e.Next()
			if k == maxCount-1 {
				writeRune(&frameLines[0], '+')
			}
		}
		frameLineMap[k] = frameLines[1]
		frameLines[1].Reset()
	}
	return
}

// 居中处理：超过限定长度换行，否则通过补空格来居中
func alignCellOfTable(val string, mode AlignMode, width int) (result string) {
	if width < minColWide {
		width = minColWide
	}
	chineseWordCount := (len(val) - len([]rune(val))) / 2
	if chineseWordCount > 0 {
		englishWordCount := len([]rune(val)) - chineseWordCount
		blankCount := width - chineseWordCount*2 - englishWordCount
		if blankCount > 1 {
			result = duplicate(' ', blankCount/2) + val + duplicate(' ', (blankCount+1)/2)
		} else {
			result = val + duplicate(' ', blankCount)
		}
	} else {
		valueLen := len(val)
		if width > valueLen {
			padding := getPadding(mode, width, valueLen)
			result = duplicate(' ', padding) + val + duplicate(' ', width-valueLen-padding)
		} else if width == valueLen {
			result = val
		} else {
			valueSlice := splitValue(val, width)
			result = strings.Join(valueSlice, NewlineSeparator)
		}
	}
	return
}
func duplicate(r rune, len int) string {
	var sb strings.Builder
	for i := 0; i < len; i++ {
		writeRune(&sb, r)
	}
	return sb.String()
}

func getPadding(mode AlignMode, width int, valueLen int) (padding int) {
	switch mode {
	case alignLeft:
		padding = 0
	case AlignCentre:
		padding = (width - valueLen) / 2
	default:
		padding = width - valueLen
	}
	return
}

func getBasicKindRowValue(lineCols *list.List, specifiedValue interface{}, colLengthMap map[string]int, row []string) {
	col := lineCols.Front()
	offset := 0
	for col != nil {
		cur, ok := col.Value.(*Column)
		if !ok {
			continue
		}
		var fieldValues interface{}
		if cur.Name == TableNum {
			fieldValues = strconv.Itoa(1)
		} else if specifiedValue != nil {
			fieldValues = specifiedValue
		}
		cur.Width = colLengthMap[cur.Name]
		rowValue := fmt.Sprint(fieldValues)
		if len(rowValue) > cur.Width {
			valueSlice := splitValue(rowValue, cur.Width)
			rowValue = strings.Join(valueSlice, NewlineSeparator)
		}
		row[offset] = rowValue
		col = col.Next()
		offset++
	}
}

func getBasicKindMaxLen(outputDef *OutputInfo, specifiedValue interface{}) map[string]int {
	var maxLengthMap = make(map[string]int)
	var totalLen int
	fields := strings.Join(outputDef.Fields, Comma)
	if strings.Contains(fields, TableNum) {
		maxLengthMap[TableNum] = len(TableNum)
		totalLen += len(TableNum)
	}
	index := strings.LastIndex(outputDef.FilterExpression, Separator)
	colsFiled := outputDef.FilterExpression[index+1:]
	maxLengthMap[colsFiled] = len(fmt.Sprint(specifiedValue))
	if len(colsFiled) > maxLengthMap[colsFiled] {
		maxLengthMap[colsFiled] = len(colsFiled)
	}
	totalLen += maxLengthMap[colsFiled]
	maxLengthMap["lineLen"] = totalLen
	return maxLengthMap
}

func getColsRowValue(rowParam RowDefinition, colsParamKey string) []string {
	row := make([]string, rowParam.cols.Len())
	col := rowParam.cols.Front()
	offset := 0
	for col != nil {
		cur, ok := col.Value.(*Column)
		if !ok {
			col = col.Next()
			offset++
			continue
		}
		var fieldValues interface{}
		if cur.Name == TableNum {
			fieldValues = strconv.Itoa(rowParam.num)
		} else {
			var err error
			fieldValues, err = getSpecifiedValueForTable(quoteSpecialColKey(cur.Name), rowParam.value, colsParamKey)
			if err != nil {
				row[offset] = NullString
				col = col.Next()
				offset++
				continue
			}
		}
		cur.Width = rowParam.colLen[cur.Name]
		rowValue := fmt.Sprint(fieldValues)
		if len(rowValue) > cur.Width {
			valueSlice := splitValue(rowValue, cur.Width)
			rowValue = strings.Join(valueSlice, NewlineSeparator)
		}
		row[offset] = rowValue
		col = col.Next()
		offset++
	}
	return row
}

// --cli-output-cols指定表格输出的列时，如果指定的列名是中文，或其中包含空格的英文，需要给其加引号，才能通过JMESPath表达式拿到对应的数据
func quoteSpecialColKey(colKey string) string {
	if (containsChinese(colKey) || strings.Contains(colKey, OneSpaceStr)) && !strings.HasPrefix(colKey, "\"") {
		return strconv.Quote(colKey)
	}
	return colKey
}

func containsChinese(colKey string) bool {
	for _, v := range colKey {
		if unicode.Is(unicode.Han, v) {
			return true
		}
	}
	return false
}

func completeColumns(outputDef *OutputInfo, specifiedValue interface{}) error {
	obj, ok := specifiedValue.([]interface{})
	if !ok || len(obj) == 0 {
		// 不是数组需指定要打印的列字段
		index := strings.LastIndex(outputDef.FilterExpression, Separator)
		col := outputDef.FilterExpression[index+1:]
		return fmt.Errorf(GetMessageWithTwoParam(MSG_NOT_SPECIFY_COLUMN_FIELD_ERROR, outputDef.TableRowsKey, col))
	}
	jsonMap, ok := obj[0].(map[string]interface{})
	if ok {
		for paramKey := range jsonMap {
			outputDef.Fields = append(outputDef.Fields, paramKey)
		}
	} else {
		currentField := outputDef.FilterExpression[strings.LastIndex(outputDef.FilterExpression, Separator)+1:]
		outputDef.Fields = append(outputDef.Fields, currentField)
	}

	return nil
}

func substr(value string, wide int, str string) (result []byte) {
	chineseCount := (len(value) - len([]rune(value))) / 2
	englishCount := len([]rune(value)) - chineseCount
	if len(str) <= wide+chineseCount {
		return []byte(str)
	} else {
		if chineseCount*2+englishCount == wide {
			return []byte(value)
		}
		temp := str[:wide+chineseCount]
		result = substr(temp, wide, str)
	}
	return
}

func substrByByte(str string, wide int) string {
	tempStrToSub := substr(str[:wide], wide, str)
	offset := 0
	for i := len(tempStrToSub) - 1; i >= 0; i-- {
		switch {
		case tempStrToSub[i] <= 127:
			return string(tempStrToSub[:i+1])
		case tempStrToSub[i] >= 128 && tempStrToSub[i] <= 191:
			offset++
		case tempStrToSub[i] >= 192 && tempStrToSub[i] <= 253:
			length := getTempLen(tempStrToSub, i)
			if offset+1 == length {
				return string(tempStrToSub[:i+length])
			}
			return string(tempStrToSub[:i])
		}
	}
	return NullString
}

func getTempLen(tempStrToSub []byte, i int) int {
	length := 0
	switch {
	case tempStrToSub[i]&252 == 252:
		length = 6
	case tempStrToSub[i]&248 == 248:
		length = 5
	case tempStrToSub[i]&240 == 240:
		length = 4
	case tempStrToSub[i]&224 == 224:
		length = 3
	default:
		length = 2
	}
	return length
}

// 按指定宽度切割字符串
func splitValue(value string, averageWide int) (valueSlice []string) {
	for {
		if len(value) >= averageWide {
			strValue := substrByByte(value, averageWide)
			valueSlice = append(valueSlice, strValue)
			if len(strValue) == len(value) {
				break
			}
			value = value[len(strValue):]
		}
		if len(value) < averageWide {
			valueSlice = append(valueSlice, value)
			break
		}
	}
	return
}

// 向buffer中写入一行内容
func writeContentLineToBuf(buf *bytes.Buffer, content string) {
	buf.WriteString(content + "\n")
}

// 构建表格化输出的各行内容
func buildStandardTableContent(cols *list.List, values *list.List, isPrintTitle bool) string {
	buf := &bytes.Buffer{}
	// 打印表头
	frameLines, frameLine := getStandardTableFrameLines(cols)
	if isPrintTitle {
		writeContentLineToBuf(buf, frameLines[0].String())
		for i := 0; i < len(frameLine); i++ {
			value := frameLine[i]
			writeContentLineToBuf(buf, value.String())
		}
	}
	writeContentLineToBuf(buf, frameLines[0].String())
	// 打印内容
	value := values.Front()
	for value != nil {
		row, ok := value.Value.([]string)
		// row表示各列表头下的行内容
		if !ok {
			value = value.Next()
			continue
		}
		buildStandardTableBody(cols, buf, row, frameLines)
		value = value.Next()
		if value != nil {
			writeContentLineToBuf(buf, frameLines[0].String())
		}
	}
	writeContentLineToBuf(buf, frameLines[0].String())
	return buf.String()
}

// 打印表格体内容：cols中包含当前的表头信息，row中包含当前的表格内容信息，frameLines是输出模板；其中frameLines[0]是行分割线，frameLines[1]是各行要打印的内容
func buildStandardTableBody(cols *list.List, buf *bytes.Buffer, row []string, frameLines [2]strings.Builder) {
	var ins = 1
	for _, v := range row {
		// 获取内容打印的最大行数，即总行数
		count := strings.Count(v, NewlineSeparator) + 1
		if ins < count {
			ins = count
		}
	}
	frameLines[1].Reset()
	writeRune(&frameLines[1], '|')
	for k := 0; k < ins; k++ {
		// 遍历表格体内容的总行数，组装表格体中每行要打印的内容
		i := 0
		for e := cols.Front(); e != nil; {
			// 组装当前行的每一列要打印的内容，各列间的内容用竖线隔开
			valueSlice := strings.Split(row[i], NewlineSeparator)
			if len(valueSlice) > k {
				// k表示当前行，如果len(valueSlice) > k表示当前行有内容，则把当前内容按对应的表头的规范追加写入frameLines[1]中
				writeString(&frameLines[1], alignCellOfTable(valueSlice[k], e.Value.(*Column).Align, e.Value.(*Column).Width))
			} else {
				// k表示当前行数，当前行没有内容时，就给frameLines[1]中追加写入与当前表头等宽的空格
				value := strings.Repeat(OneSpaceStr, e.Value.(*Column).Width)
				writeString(&frameLines[1], value)
			}
			writeRune(&frameLines[1], '|')
			// e表示表头的各列，i表示表格体各列；e.Next()与i++实际上是一一对应的
			e = e.Next()
			i++
		}
		// 打印当前行的内容
		writeContentLineToBuf(buf, frameLines[1].String())
		// 清空当前行的内容
		frameLines[1].Reset()
		// 给当前行先写入一个行开始符
		writeRune(&frameLines[1], '|')
	}
}

func writeString(b *strings.Builder, s string) {
	_, err := b.WriteString(s)
	if err != nil {
		Errorln(CliTagError(err))
	}
}

func writeRune(b *strings.Builder, r rune) {
	_, err := b.WriteRune(r)
	if err != nil {
		Errorln(CliTagError(err))
	}
}

// 格式化输出: 对originBody过滤并以 table/json/tsv 输出过滤结果
func ProcessOutput(originBody string, opi *OutputInfo, write io.Writer) {
	if len(originBody) == 0 {
		return
	}
	result, err := GetOutputStr(opi, originBody)
	if err != nil {
		Warnln(err.Error())
	}
	WritePrint(write, "%s\n", result)
}

func GetOutputStr(opi *OutputInfo, originBody string) (string, error) {
	if opi.QueryOutput != nil {
		// 命令中指定了--cli-output、--cli-query时
		return FormatOutput(opi.QueryOutput, originBody)
	} else if opi.OutputFormat == TableFormat {
		// 命令中指定了--cli-output-rows、--cli-output-cols时
		return TableOutput(opi, originBody)
	} else if opi.OutputFormat == RawFormat {
		// 命令中指定了--cli-json-filter时
		return JsonOutput(opi, originBody)
	} else {
		return originBody, CliTagError(GetMessageWithOneParam(MSG_UNSUPPORTED_PRINT_FORMAT_ERROR, opi.OutputFormat))
	}
}
