// Copyright (c) Huawei Technologies Co., Ltd. 2021-2022. All rights reserved.
package util

import (
    "container/list"
    "encoding/json"
    "fmt"
    "io"
    "reflect"
    "sort"
    "strconv"
    "strings"
)

func FormatOutput(outputInfo *Output, result string, write io.Writer) {
    originValue, err := unicodeToChinese(result)
    if err != nil {
        originValue = result
    }
    var data interface{}
    if err := json.Unmarshal([]byte(originValue), &data); err != nil {
        CLIDebug("Failed to unmarshal data. Cause: " + err.Error())
        Warnln(GetMessageWithOneParam(MSG_OUTPUT_UNKNOW_ERROR, outputInfo.Format))
        FormatPrintJsonResult(originValue, write)
        return
    }
    if outputInfo.Query == NullString {
        if outputInfo.Format == TableFormat || outputInfo.Format == TsvFormat {
            outputInfo.Query = CliShortName
            data = map[string]interface{}{
                CliShortName: data,
            }
        } else {
            FormatPrintJsonResult(originValue, write)
            return
        }
    }

    filterValue, err := getSpecifiedValue(outputInfo.Query, data, QueryWithCli)
    if err != nil {
        CLIDebug("Failed to filter JSON result. Cause: " + err.Error())
        Warnln(GetMessageWithOneParam(MSG_JSON_JMESPATH_QUERY_PRINT_ERROR, err.Error()))
        FormatPrintJsonResult(originValue, write)
        return
    }
    if filterValue == nil || (!isBasicTypeValue(filterValue) && reflect.ValueOf(filterValue).Len() == 0) || filterValue == NullString {
        Errorln(AddUseErrorTag(GetMessage(MSG_EMPTY_DATA_TO_PRINT_ERROR)))
        return
    }

    switch outputInfo.Format {
    case TableFormat:
        TableFormatPrint(filterValue, outputInfo)
    case TsvFormat:
        TsvFormatPrint(filterValue, NullString, write)
    default:
        JsonFormatPrint(filterValue, originValue, write)
    }
}

func JsonFormatPrint(filterResult interface{}, result string, write io.Writer) {
    jsonByte, err := ToEscapeByte(filterResult)
    if err != nil {
        CLIDebug("Failed to convert JMESPath query result to string. Cause: " + err.Error())
        Warnln(GetMessageWithOneParam(MSG_JSON_JMESPATH_QUERY_PRINT_ERROR, err.Error()))
        PrintPrettyJson(&OutputInfo{}, result, write)
        return
    }
    FormatPrintJsonResult(string(jsonByte), write)
}

func TableFormatPrint(filterValue interface{}, outputInfo *Output) {
    terminalWide, err := getTerminalWide()
    if err != nil {
        Errorln(err)
        return
    }
    colValueKind := reflect.TypeOf(filterValue).Kind()
    if colValueKind == reflect.Array || colValueKind == reflect.Slice {
        arrayOrSliceTableOutput(outputInfo, filterValue, terminalWide)
    } else {
        mapOrBasicTableOutput(outputInfo, filterValue, terminalWide)
    }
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
    for _, key := range fields {
        maxLengthMap[key] = len(key)
        if key == TableNum {
            lineLen += maxLengthMap[key]
        } else {
            if len(key) < len(fmt.Sprint(filterData)) {
                maxLengthMap[key] = len(fmt.Sprint(filterData))
            }
            lineLen += maxLengthMap[key]
        }
    }
    maxLengthMap["lineLen"] = lineLen
    return maxLengthMap, fields, nil
}

// table打印map或基本类型的数据
func mapOrBasicTableOutput(outputInfo *Output, filterData interface{}, terminalWide int) {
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
        Errorln(AddUseErrorTag(err))
        return
    }
    colLengthMap := getColWides(maxLengthMap, terminalWide)

    // 组装表头信息
    lineCols := list.New()
    if err := tableHeaderAssemble(lineCols, fields, terminalWide, QueryWithCli); err != nil {
        Errorln(AddUseErrorTag(err))
        return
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
        return
    }
    lineValues.PushBack(rowValue)

    // 打印表格
    doPrintStandardTable(lineCols, lineValues, true)
}

// table打印数组或切片类型的数据
func arrayOrSliceTableOutput(outputInfo *Output, filterData interface{}, terminalWide int) {
    arrayData, ok := filterData.([]interface{})
    if !ok {
        return
    }
    if len(arrayData) <= 0 {
        Errorln(AddUseErrorTag(GetMessage(MSG_EMPTY_SLICE_ERROR)))
        return
    }

    // 获取列宽
    maxLengthMap, fields, specialPrint := getColumnValueMaxLength(arrayData, outputInfo)
    if maxLengthMap == nil {
        return
    }

    colLengthMap := getColWides(maxLengthMap, terminalWide)

    // 组装表头信息
    lineCols := list.New()
    if err := tableHeaderAssemble(lineCols, fields, terminalWide, QueryWithCli); err != nil {
        Errorln(AddUseErrorTag(err))
        return
    }

    // 组装表格内容
    lineValues := list.New()
    rowParam := RowDefinition{
        cols:   lineCols,
        colLen: colLengthMap,
    }
    for index, data := range arrayData {
        _, ok1 := data.([]interface{})
        _, ok2 := data.(map[string]interface{})
        if (ok1 || ok2) && !specialPrint["isEleTypeMultiple"] {
            pushRowValue(rowParam, index, lineValues, data)
        } else {
            if isMultiField(fields) {
                data = arrayData
            }
            pushRowValue(rowParam, index, lineValues, data)
            if isMultiField(fields) || specialPrint["isEleTypeMultiple"] {
                break
            }
        }
    }

    // 打印表格
    doPrintStandardTable(lineCols, lineValues, specialPrint["isPrintTitle"])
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

// 获取最大列宽
func getColumnValueMaxLength(filterData []interface{}, outputInfo *Output) (map[string]int, []string, map[string]bool) {
    specialPrint := map[string]bool{
        "isPrintTitle":      true,
        "isEleTypeMultiple": false,
    }
    fields, err := handleRowNumber(outputInfo)
    if err != nil {
        Errorln(AddUseErrorTag(err))
        return nil, nil, specialPrint
    }
    if mapData, ok := filterData[0].(map[string]interface{}); ok {
        columns := make([]string, 0)
        for key := range mapData {
            columns = append(columns, key)
        }
        sort.Strings(columns)
        fields = append(fields, columns...)
        return getColumnsWide(fields, filterData, "[]."), fields, specialPrint
    }
    specialPrint["isPrintTitle"] = false
    isEleTypeMultiple := isDataWithDiffEleType(filterData)
    var resultMap map[string]int
    var tempFields []string
    if isEleTypeMultiple {
        specialPrint["isEleTypeMultiple"] = true
        resultMap, tempFields = getSpecialTypeDataWides(filterData)
    } else {
        resultMap, tempFields = getNonKeyDataWides(filterData)
    }
    return resultMap, tempFields, specialPrint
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
    resultMap ["lineLen"] += lineLen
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
    resultMap ["lineLen"] += lineLen
    return resultMap, tempFields
}

func getColumnsWide(fields []string, data interface{}, filter string) map[string]int {
    var resultMap = make(map[string]int)
    var lineLen int
    for _, key := range fields {
        resultMap[key] = len(key)
        if key == TableNum {
            if len(key) < len(strconv.Itoa(reflect.ValueOf(data).Len())) {
                resultMap[key] = len(strconv.Itoa(reflect.ValueOf(data).Len()))
            }
            lineLen += resultMap[key]
            continue
        }
        newStr, err := getSpecifiedValue(filter+key, data, QueryWithCli)
        if err != nil {
            CLIDebug(err.Error())
        }
        maxLen := getMaxLen(newStr)
        if maxLen >= len(key) {
            resultMap[key] = maxLen
        }
        lineLen += resultMap[key]
    }
    if lineLen > 0 {
        resultMap ["lineLen"] += lineLen
    }
    return resultMap
}

func getMapElementValueMaxLength(mapData map[string]interface{}, outputInfo *Output) (map[string]int, []string, error) {
    fields, err := handleRowNumber(outputInfo)
    if err != nil {
        return nil, nil, err
    }
    columns := make([]string, 0)
    for key := range mapData {
        columns = append(columns, key)
    }
    sort.Strings(columns)
    fields = append(fields, columns...)
    return getColumnsWide(fields, mapData, NullString), fields, nil
}

func handleRowNumber(outputInfo *Output) ([]string, error) {
    fields := make([]string, 0)
    if outputInfo.RowNumber == NullString {
        fields = append(fields, TableNum)
    } else {
        isNeedNum, err := strconv.ParseBool(outputInfo.RowNumber)
        if err != nil {
            return fields, fmt.Errorf(GetMessageWithTwoParam(MSG_PARAM_INVALID_TYPE_VALUE_ERROR, reflect.Bool.String(), NumberWithCli))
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
    for ; col != nil; {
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
    key   string
    value interface{}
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
    return p[i].key < p[j].key
}

func TsvFormatPrint(data interface{}, prefix string, write io.Writer) {
    prefix = strings.ToUpper(prefix)
    tmpPrefix := prefix
    if mapDate, ok := data.(map[string]interface{}); ok {
        var toPrint itemSlice
        var tmpSlice itemSlice
        for key, value := range mapDate {
            toPrint = append(toPrint, item{key: key, value: value})
        }
        sort.Sort(toPrint)
        for _, item := range toPrint {
            if item.value == nil {
                tmpPrefix += Tabs
            } else if isBasicTypeValue(item.value) {
                tmpPrefix += fmt.Sprintf("%s\t", fmt.Sprint(item.value))
            } else {
                tmpSlice = append(tmpSlice, item)
            }
        }
        if tmpPrefix != prefix {
            WritePrint(write, "%s\n", strings.TrimSuffix(tmpPrefix, Tabs))
        }
        for _, item := range tmpSlice {
            TsvFormatPrint(item.value, fmt.Sprintf("%s\t", item.key), write)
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
            WritePrint(write, "%s\n", strings.TrimSuffix(tmpPrefix, Tabs))
        }
        for _, value := range tmpSlice {
            TsvFormatPrint(value, prefix, write)
        }
    } else {
        WritePrint(write, "%s%s\t\n", prefix, fmt.Sprint(data))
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
