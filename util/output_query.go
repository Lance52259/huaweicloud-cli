// Copyright (c) Huawei Technologies Co., Ltd. 2021-2023. All rights reserved.
package util

import (
	"bytes"
	"container/list"
	"errors"
	"fmt"
	"reflect"
	"sort"
	"strconv"
	"strings"
)

// 命令中指定了--cli-output、--cli-query时，根据实际情况构造格式化的输出结果
func FormatOutput(op *Output, originBody string) (string, error) {
	processedBody := unicodeToChinese(originBody)
	var data interface{}
	if err := ConvertStrToMap(processedBody, &data); err != nil {
		CLIDebug("Failed to unmarshal data. Cause: " + err.Error())
		return PrettyJsonStr(processedBody), UseTagError(GetMessageWithOneParam(MSG_OUTPUT_UNKNOW_ERROR, op.Format))
	}
	result, err := OutputDataByFormat(op, processedBody, data)
	if err != nil {
		result = PrettyJsonStr(processedBody)
	}
	return result, err
}

// 命令中指定了--cli-output、--cli-query时，构造格式化输出结果
func OutputDataByFormat(op *Output, processedBody string, data interface{}) (string, error) {
	if op.Query == NullString {
		if op.Format == TableFormat || op.Format == TsvFormat {
			op.Query = CliShortName
			data = map[string]interface{}{
				CliShortName: data,
			}
		} else {
			return PrettyJsonStr(processedBody), nil
		}
	}

	filterValue, err := getSpecifiedValue(op.Query, data, QueryWithCli)
	if err != nil {
		CLIDebug("Failed to filter JSON result. Cause: " + err.Error())
		return NullString, UseTagError(GetMessageWithOneParam(MSG_JSON_JMESPATH_QUERY_PRINT_ERROR, err.Error()))
	}
	if filterValue == nil || (!isBasicTypeValue(filterValue) && reflect.ValueOf(filterValue).Len() == 0) || filterValue == NullString {
		return NullString, UseTagError(GetMessageWithOneParam(MSG_JSON_JMESPATH_QUERY_PRINT_ERROR, GetMessage(MSG_EMPTY_DATA_TO_PRINT_ERROR)))
	}
	switch op.Format {
	case TableFormat:
		return formatTableResult(filterValue, op)
	case TsvFormat:
		buf := &bytes.Buffer{}
		formatTsvResult(filterValue, NullString, buf)
		return buf.String(), nil
	default:
		return formatJsonResult(filterValue)
	}
}

// 输出格式参数传入--cli-output、--cli-query时，处理JSON格式输出
func formatJsonResult(filterResult interface{}) (string, error) {
	jsonByte, err := ToEscapeByte(filterResult)
	if err != nil {
		CLIDebug("Failed to convert JMESPath query result to string. Cause: " + err.Error())
		return NullString, UseTagError(GetMessageWithOneParam(MSG_JSON_JMESPATH_QUERY_PRINT_ERROR, err.Error()))
	}
	return PrettyJsonStr(string(jsonByte)), nil
}

// 输出格式参数传入--cli-output、--cli-query时，处理table格式输出
func formatTableResult(filterValue interface{}, op *Output) (string, error) {
	if filterValue == nil {
		return NullString, nil
	}
	terminalWide := getTerminalWide()
	colValueKind := reflect.TypeOf(filterValue).Kind()
	var formatted string
	var err error
	if colValueKind == reflect.Array || colValueKind == reflect.Slice {
		formatted, err = arrayOrSliceTableOutput(op, filterValue, terminalWide)
	} else {
		formatted, err = mapOrBasicTableOutput(op, filterValue, terminalWide)
	}
	if err != nil {
		return formatted, UseTagError(GetMessageWithTwoParam(MSG_OUTPUT_KNOWN_ERROR, TableFormat, err.Error()))
	}
	return formatted, nil
}

func getMaxLen(data interface{}) int {
	var maxLen int
	if data == nil {
		return maxLen
	}
	arrayData, ok := data.([]interface{})
	if !ok {
		return len(fmt.Sprint(data))
	}
	for _, val := range arrayData {
		if len(fmt.Sprint(val)) > maxLen {
			maxLen = len(fmt.Sprint(val))
		}
	}
	return maxLen
}

func getBasicValueMaxLength(outputInfo *Output, filterData interface{}) (map[string]int, []string, error) {
	fields, err := handleRowNumber(outputInfo)
	if err != nil {
		return nil, nil, err
	}
	fields = append(fields, outputInfo.Query[strings.LastIndex(outputInfo.Query, Separator)+1:])
	var maxLengthMap = make(map[string]int)
	var lineLen int
	for _, paramKey := range fields {
		maxLengthMap[paramKey] = len(paramKey)
		if paramKey == TableNum {
			lineLen += maxLengthMap[paramKey]
		} else {
			if len(paramKey) < len(fmt.Sprint(filterData)) {
				maxLengthMap[paramKey] = len(fmt.Sprint(filterData))
			}
			lineLen += maxLengthMap[paramKey]
		}
	}
	maxLengthMap["lineLen"] = lineLen
	return maxLengthMap, fields, nil
}

// 输出格式参数传入--cli-output、--cli-query指定table格式输出时，table打印map或基本类型的数据
func mapOrBasicTableOutput(outputInfo *Output, filterData interface{}, terminalWide int) (string, error) {
	// 获取列宽
	var maxLengthMap map[string]int
	var fields []string
	var err error
	if reflect.TypeOf(filterData).Kind() == reflect.Map {
		maxLengthMap, fields, err = getMapElementValueMaxLength(filterData.(map[string]interface{}), outputInfo)
	} else {
		maxLengthMap, fields, err = getBasicValueMaxLength(outputInfo, filterData)
	}
	if err != nil {
		return NullString, UseTagError(err)
	}
	colLengthMap := getColWides(maxLengthMap, terminalWide)

	// 组装表头信息
	lineCols := list.New()
	if err := tableHeaderAssemble(lineCols, fields, terminalWide, QueryWithCli); err != nil {
		return NullString, UseTagError(err)
	}

	// 组装表格内容
	rowParam := RowDefinition{
		cols:   lineCols,
		colLen: colLengthMap,
		value:  filterData,
		num:    1,
	}
	lineValues := list.New()
	rowValue := getRowValue(rowParam)
	if rowValue == nil {
		return NullString, UseTagError(GetMessage(MSG_GET_TABLE_COLS_CONTENT_ERROR))
	}
	lineValues.PushBack(rowValue)

	// 打印表格
	return buildStandardTableContent(lineCols, lineValues, true), nil
}

// 输出格式参数传入--cli-output、--cli-query指定Table格式输出时，table打印数组或切片类型的数据
func arrayOrSliceTableOutput(op *Output, filterData interface{}, terminalWide int) (string, error) {
	arrayData, ok := filterData.([]interface{})
	if !ok || len(arrayData) <= 0 {
		return NullString, UseTagError(GetMessage(MSG_TABLE_OUTPUT_NOT_SLICE_ERROR))
	}
	if len(arrayData) <= 0 {
		return NullString, UseTagError(GetMessage(MSG_EMPTY_DATA_TO_PRINT_ERROR))
	}
	// 获取列宽
	maxLengthMap, fields, sp := getColumnValueMaxLength(arrayData, op)
	if sp.err != nil {
		return NullString, sp.err
	}
	if maxLengthMap == nil {
		return NullString, UseTagError(GetMessage(MSG_GET_TABLE_COLS_WIDE_ERROR))
	}

	colLengthMap := getColWides(maxLengthMap, terminalWide)

	// 组装表头信息
	lineCols := list.New()
	if err := tableHeaderAssemble(lineCols, fields, terminalWide, QueryWithCli); err != nil {
		return NullString, UseTagError(err)
	}

	// 组装表格内容
	lineValues := list.New()
	rowParam := RowDefinition{
		cols:   lineCols,
		colLen: colLengthMap,
	}
	for index, data := range arrayData {
		_, isArray := data.([]interface{})
		_, isMap := data.(map[string]interface{})
		if (isArray || isMap) && !sp.isEleTypeMultiple {
			pushRowValue(rowParam, index, lineValues, data)
		} else {
			if isMultiField(fields) {
				data = arrayData
			}
			pushRowValue(rowParam, index, lineValues, data)
			if isMultiField(fields) || sp.isEleTypeMultiple {
				break
			}
		}
	}
	// 打印表格
	return buildStandardTableContent(lineCols, lineValues, sp.isPrintTitle), nil
}

func isMultiField(fields []string) bool {
	return (IsElemInSlice(TableNum, fields) && len(fields) > 2) || (!IsElemInSlice(TableNum, fields) && len(fields) > 1)
}

func pushRowValue(rowParam RowDefinition, index int, lineValues *list.List, data interface{}) {
	rowParam.value = data
	rowParam.num = index + 1
	rowValue := getRowValue(rowParam)
	lineValues.PushBack(rowValue)
}

type specialPrint struct {
	isPrintTitle      bool
	isEleTypeMultiple bool
	err               error
}

// 获取最大列宽
func getColumnValueMaxLength(filterData []interface{}, op *Output) (map[string]int, []string, specialPrint) {
	sp := specialPrint{isPrintTitle: true, isEleTypeMultiple: false, err: nil}
	fields, err := handleRowNumber(op)
	if err != nil {
		sp.err = UseTagError(err)
		return map[string]int{}, fields, sp
	}
	if mapData, ok := filterData[0].(map[string]interface{}); ok {
		columns := make([]string, 0)
		for paramKey := range mapData {
			columns = append(columns, paramKey)
		}
		sort.Strings(columns)
		fields = append(fields, columns...)
		return getColumnsWide(fields, filterData, "[]."), fields, sp
	}
	sp.isPrintTitle = false
	isEleTypeMultiple := isDataWithDiffEleType(filterData)
	var resultMap map[string]int
	var tempFields []string
	if isEleTypeMultiple {
		sp.isEleTypeMultiple = true
		resultMap, tempFields = getSpecialTypeDataWides(filterData)
	} else {
		resultMap, tempFields = getNonKeyDataWides(filterData)
	}
	return resultMap, tempFields, sp
}

func isDataWithDiffEleType(filterData []interface{}) bool {
	var isEleTypeMultiple bool
	for i := 0; i < len(filterData)-1; i++ {
		if filterData[i] == nil {
			continue
		}
		if reflect.TypeOf(filterData[i]) != reflect.TypeOf(filterData[i+1]) {
			isEleTypeMultiple = true
			break
		}
	}
	return isEleTypeMultiple
}

func getNonKeyDataWides(filterData []interface{}) (map[string]int, []string) {
	var tempFields []string
	var resultMap = make(map[string]int)
	for index, value := range filterData {
		arrayValue, ok := value.([]interface{})
		if !ok {
			resultMap[fmt.Sprint(index)] = getMaxLen(filterData)
			if getMaxLen(filterData) < minColWide {
				resultMap[fmt.Sprint(index)] = minColWide
			}
			tempFields = append(tempFields, fmt.Sprint(index))
			break
		}
		for i := 0; i < len(arrayValue); i++ {
			if resultMap[fmt.Sprint(i)] < getMaxLen(fmt.Sprint(arrayValue[i])) {
				resultMap[fmt.Sprint(i)] = getMaxLen(fmt.Sprint(arrayValue[i]))
			}
			if resultMap[fmt.Sprint(i)] < minColWide {
				resultMap[fmt.Sprint(i)] = minColWide
			}
			if !IsElemInSlice(fmt.Sprint(i), tempFields) {
				tempFields = append(tempFields, fmt.Sprint(i))
			}
		}
	}
	var lineLen int
	for _, value := range resultMap {
		lineLen += value
	}
	resultMap["lineLen"] += lineLen
	return resultMap, tempFields
}

func getSpecialTypeDataWides(filterData []interface{}) (map[string]int, []string) {
	var tempFields []string
	var resultMap = make(map[string]int)
	for index, value := range filterData {
		resultMap[fmt.Sprint(index)] = minColWide
		if len(fmt.Sprint(value)) > minColWide {
			resultMap[fmt.Sprint(index)] = len(fmt.Sprint(value))
		}
		tempFields = append(tempFields, fmt.Sprint(index))
	}

	var lineLen int
	for _, value := range resultMap {
		lineLen += value
	}
	resultMap["lineLen"] += lineLen
	return resultMap, tempFields
}

func getColumnsWide(fields []string, data interface{}, filter string) map[string]int {
	var resultMap = make(map[string]int)
	var lineLen int
	for _, field := range fields {
		resultMap[field] = len(field)
		if field == TableNum {
			if len(field) < len(strconv.Itoa(reflect.ValueOf(data).Len())) {
				resultMap[field] = len(strconv.Itoa(reflect.ValueOf(data).Len()))
			}
			lineLen += resultMap[field]
			continue
		}
		newStr, err := getSpecifiedValue(filter+field, data, QueryWithCli)
		if err != nil {
			CLIDebug(err.Error())
		}
		maxLen := getMaxLen(newStr)
		if maxLen >= len(field) {
			resultMap[field] = maxLen
		}
		lineLen += resultMap[field]
	}
	if lineLen > 0 {
		resultMap["lineLen"] += lineLen
	}
	return resultMap
}

func getMapElementValueMaxLength(mapData map[string]interface{}, outputInfo *Output) (map[string]int, []string, error) {
	fields, err := handleRowNumber(outputInfo)
	if err != nil {
		return nil, nil, err
	}
	columns := make([]string, 0)
	for paramKey := range mapData {
		columns = append(columns, paramKey)
	}
	sort.Strings(columns)
	fields = append(fields, columns...)
	return getColumnsWide(fields, mapData, NullString), fields, nil
}

func handleRowNumber(op *Output) ([]string, error) {
	fields := make([]string, 0)
	if op.RowNumber == NullString {
		fields = append(fields, TableNum)
	} else {
		isNeedNum, err := strconv.ParseBool(op.RowNumber)
		if err != nil {
			return fields, errors.New(GetMessageWithTwoParam(MSG_PARAM_INVALID_TYPE_VALUE_ERROR, reflect.Bool.String(), NumberWithCli))
		}
		if isNeedNum {
			fields = append(fields, TableNum)
		}
	}
	return fields, nil
}

func getRowValue(rowParam RowDefinition) []string {
	row := make([]string, rowParam.cols.Len())
	col := rowParam.cols.Front()
	columnOffset := 0
	dataOffset := 0
	for col != nil {
		cur, ok := col.Value.(*Column)
		if !ok {
			continue
		}
		var rowValue string
		if cur.Name == TableNum {
			rowValue = strconv.Itoa(rowParam.num)
		} else {
			rowValue, dataOffset = getColumnValue(rowParam.value, dataOffset, cur)
		}
		cur.Width = rowParam.colLen[cur.Name]
		if len(rowValue) > cur.Width {
			valueSlice := splitValue(rowValue, cur.Width)
			rowValue = strings.Join(valueSlice, NewlineSeparator)
		}
		row[columnOffset] = rowValue
		col = col.Next()
		columnOffset++
	}
	return row
}

func getColumnValue(data interface{}, dataOffset int, cur *Column) (string, int) {
	var rowValue string
	if arrayOrSlice, ok := data.([]interface{}); ok {
		if arrayOrSlice[dataOffset] != nil {
			rowValue = fmt.Sprint(arrayOrSlice[dataOffset])
		}
		dataOffset++
	} else if mapEle, ok := data.(map[string]interface{}); ok {
		if mapEle[cur.Name] != nil {
			rowValue = fmt.Sprint(mapEle[cur.Name])
		}
	} else {
		rowValue = fmt.Sprint(data)
	}
	return rowValue, dataOffset
}

type item struct {
	itemKey   string
	itemValue interface{}
}

type itemSlice []item

// 返回长度值
func (p itemSlice) Len() int {
	return len(p)
}

// 重写交换方法
func (p itemSlice) Swap(i, j int) {
	p[i], p[j] = p[j], p[i]
}

// 重写排序方法
func (p itemSlice) Less(i, j int) bool {
	return p[i].itemKey < p[j].itemKey
}

// 输出格式参数传入--cli-output、--cli-query时，处理tsv格式输出
func formatTsvResult(data interface{}, prefix string, buf *bytes.Buffer) {
	prefix = strings.ToUpper(prefix)
	tmpPrefix := prefix
	if mapData, ok := data.(map[string]interface{}); ok {
		var toPrint itemSlice
		var tmpSlice itemSlice
		for k, v := range mapData {
			toPrint = append(toPrint, item{itemKey: k, itemValue: v})
		}
		sort.Sort(toPrint)
		for _, item := range toPrint {
			if item.itemValue == nil {
				tmpPrefix += Tabs
			} else if isBasicTypeValue(item.itemValue) {
				tmpPrefix += fmt.Sprintf("%s\t", fmt.Sprint(item.itemValue))
			} else {
				tmpSlice = append(tmpSlice, item)
			}
		}
		if tmpPrefix != prefix {
			writeContentLineToBuf(buf, strings.TrimSuffix(tmpPrefix, Tabs))
		}
		for _, item := range tmpSlice {
			formatTsvResult(item.itemValue, fmt.Sprintf("%s\t", item.itemKey), buf)
		}
	} else if arrayDate, ok := data.([]interface{}); ok {
		var tmpSlice []interface{}
		for _, value := range arrayDate {
			if value == nil {
				tmpPrefix += Tabs
			} else if isBasicTypeValue(value) {
				tmpPrefix += fmt.Sprintf("%s\t", fmt.Sprint(value))
			} else {
				tmpSlice = append(tmpSlice, value)
			}
		}
		if tmpPrefix != prefix {
			writeContentLineToBuf(buf, strings.TrimSuffix(tmpPrefix, Tabs))
		}
		for _, value := range tmpSlice {
			formatTsvResult(value, prefix, buf)
		}
	} else {
		writeContentLineToBuf(buf, fmt.Sprintf("%s%s\t", prefix, fmt.Sprint(data)))
	}
}

func isBasicTypeValue(data interface{}) bool {
	return reflect.TypeOf(data).Kind() != reflect.Array && reflect.TypeOf(data).Kind() != reflect.Slice && reflect.TypeOf(data).Kind() != reflect.Map
}

func getSpecifiedValue(tablePath string, value interface{}, paramKey string) (interface{}, error) {
	colValues, err := getPathValue(tablePath, value, paramKey)
	if err != nil {
		return nil, err
	}
	if !isEmpty(colValues) {
		return colValues, nil
	}
	return GetObject(value, tablePath, Separator), nil
}
