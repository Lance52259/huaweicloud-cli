// Copyright (c) Huawei Technologies Co., Ltd. 2020-2022. All rights reserved.
package util

import (
    "container/list"
    "encoding/json"
    "fmt"
    "github.com/jmespath/go-jmespath"
    "golang.org/x/term"
    "os"
    "reflect"
    "strconv"
    "strings"
)

var minColWide = 3

/*
    * --output-cols="Name,CreationDate,Location"  定义列
    * --output-rows="ListAllMyBucketsResult.Buckets.Bucket[0]"  定义行
    *  hcloud OBS GetAllMyBucket --region="cn-north-7"  --output-cols="Name,CreationDate,Location"  --output-rows="ListAllMyBucketsResult.Buckets.Bucket"
    *  Example:
   	┌───┬─────────────────────────────────────────────────────────┬────────────────────────┬──────────┐
   	│No.│                          Name                           │      CreationDate      │ Location │
   	├───┼─────────────────────────────────────────────────────────┼────────────────────────┼──────────┤
   	│ 1 │                           abt                           │2020-06-03T08:29:03.202Z│cn-north-7│
   	├ ─ ┼ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ┼ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─┼─ ─ ─ ─ ─ ┤
   	│ 2 │                           abv                           │2020-06-08T06:48:59.912Z│cn-north-7│
   	├ ─ ┼ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ┼ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─┼─ ─ ─ ─ ─ ┤
   	│ 3 │aosblueprints-cn-north-7-f5283fc157604ee7b7073a7a346714f7│2019-05-13T06:18:35.720Z│cn-north-7│
   	└───┴─────────────────────────────────────────────────────────┴────────────────────────┴──────────┘
*/
func TableOutput(body string, outputDef *OutputInfo) {
    var value interface{}
    if err := json.Unmarshal([]byte(body), &value); err != nil {
        CLIDebug("An error occurred when outputting table data. Cause: " + err.Error())
        Warnln(GetMessageWithOneParam(MSG_OUTPUT_UNKNOW_ERROR, TableFormat))
        outputDef.FilterExpression = NullString
        PrintPrettyJson(outputDef, body, nil)
        return
    }
    // 根元素处理
    value, err := rootElementHandle(outputDef, value)
    if err != nil {
        UseError.Errorln(err)
        return
    }

    // 获取指定层级的值
    specifiedValue, err := getValue(outputDef, value)
    if err != nil {
        UseError.Errorln(err)
        return
    }

    // 获取终端宽度
    terminalWide, err := getTerminalWide()
    if err != nil {
        CliError.Errorln(err)
        return
    }

    colValueKind := reflect.TypeOf(specifiedValue).Kind()
    if operationFunc, ok := getLineColsAndValues[colValueKind]; ok {
        operationFunc(outputDef, specifiedValue, terminalWide)
    } else {
        // 不支持的类型
        CliError.Errorln(GetMessageWithOneParam(MSG_UNSUPPORTED_PRINT_ERROR, colValueKind.String()))
    }
}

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
        return nil, fmt.Errorf(GetMessageWithTwoParam(MSG_OUTPUT_ROWS_PARAM_NOT_ARRAY_ERROR, outputDef.TableRowsKey, tempPath))
    }
    var tempValues []interface{}
    if specValues, ok := specifiedValue.([]interface{}); ok {
        currentField := tempPath[:strings.Index(tempPath, LeftBracket)]
        for _, v := range indexArray {
            index, err := strconv.Atoi(v)
            if err != nil {
                return nil, fmt.Errorf(GetMessageWithThreeParam(MSG_ROWS_PARAM_INDEX_ERROR, outputDef.TableRowsKey, currentField, v))
            }
            currentFieldLen := reflect.ValueOf(specifiedValue).Len()
            if index >= currentFieldLen {
                return nil, fmt.Errorf(GetMessageWithFourParam(MSG_ROWS_PARAM_OUT_RANGE_ERROR, outputDef.TableRowsKey, currentField, strconv.Itoa(currentFieldLen), v))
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

// 打印map类型数据
func getMapKind(outputDef *OutputInfo, specifiedValue interface{}, terminalWide int) {
    CLIDebug("Printing map data…")
    // 校验cols中字段
    if err := checkCols(specifiedValue, outputDef); err != nil {
        UseError.Errorln(err)
        return
    }

    lineCols := list.New()
    // 组装表头信息
    if err := tableHeaderAssemble(lineCols, outputDef.Fields, terminalWide, outputDef.TableColsKey); err != nil {
        UseError.Errorln(err)
        return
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
        return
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
        return
    }
    lineValues := list.New()
    lineValues.PushBack(rowValue)
    doPrintStandardTable(lineCols, lineValues, true)
}

// 打印数组或切片类型的数据
func getArrayKind(outputDef *OutputInfo, specifiedValue interface{}, terminalWide int) {
    CLIDebug("Printing array or slice data…")
    count := reflect.ValueOf(specifiedValue).Len()
    if count <= 0 {
        UseError.Errorln(GetMessage(MSG_EMPTY_SLICE_ERROR))
        return
    }
    if err := checkFields(outputDef, specifiedValue); err != nil {
        UseError.Errorln(err)
        return
    }
    lineCols := list.New()
    // 组装表头信息
    if err := tableHeaderAssemble(lineCols, outputDef.Fields, terminalWide, outputDef.TableColsKey); err != nil {
        UseError.Errorln(err)
        return
    }
    // 获取列宽
    var values = make(map[string]interface{})
    values[CliShortName] = specifiedValue

    colParam := ColDefinition{
        cols:  lineCols,
        value: values,
        count: count,
        path:  CliShortName + "[*].",
    }
    maxLengthMap := getMaxLength(colParam, outputDef.TableColsKey)
    if maxLengthMap == nil {
        return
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
            return
        }
        lineValues.PushBack(rowValue)
    }
    doPrintStandardTable(lineCols, lineValues, true)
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
    var keyArray []string
    for _, value := range specifiedValueSlice {
        if valMap, ok := value.(map[string]interface{}); ok {
            for key := range valMap {
                keyArray = append(keyArray, key)
            }
        }
    }
    for _, v := range outputDef.Fields {
        if v == TableNum {
            continue
        }
        if !IsElemInSlice(v, keyArray) {
            return fmt.Errorf(GetMessageWithTwoParam(MSG_OUTPUT_ROWS_PARAM_INCORRECT_ERROR, outputDef.TableColsKey, v))
        }
    }
    return nil
}

// 打印普通类型数据
func getBasicKind(outputDef *OutputInfo, specifiedValue interface{}, terminalWide int) {
    CLIDebug("Printing basic data…")
    lineCols := list.New()
    paths := strings.Split(outputDef.FilterExpression, Separator)
    if len(outputDef.Fields) == 0 {
        UseError.Errorln(GetMessageWithOneParam(MSG_MISS_TABLE_PARAM_ERROR, outputDef.TableColsKey))
        return
    }
    if len(outputDef.Fields) == 1 && outputDef.Fields[0] != TableNum && outputDef.Fields[0] != paths[len(paths)-1] {
        UseError.Errorln(GetMessageWithTwoParam(MSG_OUTPUT_ROWS_PARAM_INCORRECT_ERROR, outputDef.TableColsKey, outputDef.Fields[0]))
        return
    }
    if len(outputDef.Fields) == 2 && outputDef.Fields[0] == TableNum && outputDef.Fields[1] != paths[len(paths)-1] {
        UseError.Errorln(GetMessageWithTwoParam(MSG_OUTPUT_ROWS_PARAM_INCORRECT_ERROR, outputDef.TableColsKey, outputDef.Fields[1]))
        return
    }
    if len(outputDef.Fields) == 2 && outputDef.Fields[0] != TableNum || len(outputDef.Fields) > 2 {
        UseError.Errorln(GetMessageWithOneParam(MSG_PARAM_INVALID_VALUE_ERROR, outputDef.TableColsKey))
        return
    }

    // 组装表头信息
    if err := tableHeaderAssemble(lineCols, outputDef.Fields, terminalWide, outputDef.TableColsKey); err != nil {
        UseError.Errorln(err)
        return
    }

    maxLengthMap := getBasicKindMaxLen(outputDef, specifiedValue)
    colLengthMap := getColWides(maxLengthMap, terminalWide)

    // 组装表格内容
    row := make([]string, len(outputDef.Fields))
    getBasicKindRowValue(lineCols, specifiedValue, colLengthMap, row)
    lineValues := list.New()
    lineValues.PushBack(row)

    doPrintStandardTable(lineCols, lineValues, true)
}

// 组装表头信息
func tableHeaderAssemble(lineCols *list.List, colArray []string, terminalWide int, colsParamKey string) error {
    if len(colArray) == 1 && colArray[0] == TableNum || len(colArray) == 0 {
        return fmt.Errorf(GetMessageWithOneParam(MSG_MISS_TABLE_PARAM_ERROR, colsParamKey))
    }
    if len(colArray)+1+len(colArray)*minColWide > terminalWide {
        return fmt.Errorf(GetMessage(MSG_TOO_MANY_COLUMNS_TO_DISPLAY_ERROR))
    }
    // 组装表头信息
    var width int
    for _, val := range colArray {
        if width = len(val); width < minColWide {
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

// 获取终端宽度
func GetTermBoxWide() (int, error) {
    termID := int(os.Stdout.Fd())
    termWidth, _, termSizeErr := term.GetSize(termID)
    if termSizeErr != nil {
        return 0, termSizeErr
    }
    return termWidth, nil
}

func getTerminalWide() (int, error) {
    terminalWide, err := GetTermBoxWide()
    if err != nil {
        if !IsWindows() {
            return -1, fmt.Errorf(GetMessageWithOneParam(MSG_GET_TERMINAL_WIDE_ERROR, err.Error()))
        }
        Warnln(GetMessage(MSG_OUTPUT_CHANGE_TERMINAL_ERROR))
        terminalWide = 120
    }
    return terminalWide, nil
}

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

// 获取最大列宽
func getMaxLength(colParam ColDefinition, colsParamKey string) map[string]int {
    var resultMap = make(map[string]int)
    var lineLen int
    col := colParam.cols.Front()
    for ; col != nil; {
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
        filedValue, err := getSpecifiedValueForTable(colParam.path+cur.Name, colParam.value, colsParamKey)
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
        resultMap ["lineLen"] += lineLen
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
    for ; col != nil; {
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
    totalLen +=  maxLengthMap[colsFiled]
    maxLengthMap ["lineLen"] = totalLen
    return maxLengthMap
}

func getColsRowValue(rowParam RowDefinition, colsParamKey string) []string {
    row := make([]string, rowParam.cols.Len())
    col := rowParam.cols.Front()
    offset := 0
    for ; col != nil; {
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
            fieldValues, err = getSpecifiedValueForTable(cur.Name, rowParam.value, colsParamKey)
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
        for key := range jsonMap {
            outputDef.Fields = append(outputDef.Fields, key)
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

// 表格化输出接口返回
func doPrintStandardTable(cols *list.List, values *list.List, isPrintTitle bool) {
    // 打印表头
    frameLines, frameLine := getStandardTableFrameLines(cols)
    if isPrintTitle {
        fmt.Println(frameLines[0].String())
        for i := 0; i < len(frameLine); i++ {
            value := frameLine[i]
            fmt.Println(value.String())
        }
    }
    fmt.Println(frameLines[0].String())
    // 打印内容
    value := values.Front()
    for value != nil {
        row, ok := value.Value.([]string)
        // row表示各列表头下的行内容
        if !ok {
            value = value.Next()
            continue
        }
        printTableBody(cols, row, frameLines)
        value = value.Next()
        if value != nil {
            fmt.Println(frameLines[0].String())
        }
    }
    fmt.Println(frameLines[0].String())
}

// 打印表格体内容：cols中包含当前的表头信息，row中包含当前的表格内容信息，frameLines是输出模板；其中frameLines[0]是行分割线，frameLines[1]是各行要打印的内容
func printTableBody(cols *list.List, row []string, frameLines [2]strings.Builder) {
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
        fmt.Println(frameLines[1].String())
        // 清空当前行的内容
        frameLines[1].Reset()
        // 给当前行先写入一个行开始符
        writeRune(&frameLines[1], '|')
    }
}

func writeString(b *strings.Builder, s string) {
    _, err := b.WriteString(s)
    if err != nil {
        CliError.Errorln(err)
    }
}

func writeRune(b *strings.Builder, r rune) {
    _, err := b.WriteRune(r)
    if err != nil {
        CliError.Errorln(err)
    }
}
