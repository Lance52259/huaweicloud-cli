// Copyright (c) Huawei Technologies Co., Ltd. 2020-2020. All rights reserved.
package util

import (
    "bytes"
    "container/list"
    "encoding/json"
    "fmt"
    "github.com/aymerick/raymond"
    "golang.org/x/crypto/ssh/terminal"
    "os"
    "reflect"
    "strconv"
    "strings"
)

type TableMode int

const (
    TABLE TableMode = iota
    CSV
    VALUE
)

var paramMap = map[reflect.Kind]string{
    reflect.String:  "%v",
    reflect.Int:     "%d",
    reflect.Int8:    "%d",
    reflect.Int16:   "%d",
    reflect.Int32:   "%d",
    reflect.Int64:   "%d",
    reflect.Bool:    "%t",
    reflect.Float32: "%g",
    reflect.Float64: "%g",
    reflect.Uint8:   "%c",
}

var minColWide = 3

func getTableFormat(format string) (mode TableMode, outputItems []string) {

    mode = TABLE
    switch {
    case strings.HasPrefix(format, "table("):
        outputStr := format[len("table(") : len(format)-1]
        outputItems = strings.Split(outputStr, Comma)
    case format == "csv":
        mode = CSV
    case strings.HasPrefix(format, "csv("):
        mode = CSV
        outputStr := format[len("csv(") : len(format)-1]
        outputItems = strings.Split(outputStr, Comma)
    case format == "value":
        mode = VALUE
    case strings.HasPrefix(format, "value("):
        mode = VALUE
        outputStr := format[len("value(") : len(format)-1]
        outputItems = strings.Split(outputStr, Comma)
    }

    return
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

func getTableExtFrameLines(cols *list.List) (frameLines [5]strings.Builder) {
    for e := cols.Front(); e != nil; {
        writeString(&frameLines[1], e.Value.(*Column).Label)
        e = e.Next()
        if e != nil {
            writeRune(&frameLines[1], ',')
        }
    }
    return
}

// 表格化输出接口返回
func doPrintStandardTable(cols *list.List, values *list.List) {
    // 打印表头
    frameLines, frameLine := getStandardTableFrameLines(cols)
    fmt.Println(frameLines[0].String())
    for i := 0; i < len(frameLine); i++ {
        value := frameLine[i]
        fmt.Println(value.String())
    }
    fmt.Println(frameLines[0].String())
    // 打印内容
    value := values.Front()
    for value != nil {
        row, ok := value.Value.([]string)
        // row表示各列表头下的行内容
        if !ok {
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

func doPrintTableExt(mode TableMode, cols *list.List, values *list.List) {

    // print table frame
    frameLines := getTableExtFrameLines(cols)
    if mode == CSV {
        fmt.Println(frameLines[1].String())
    }

    // print table cols values
    value := values.Front()
    for value != nil {
        row, ok := value.Value.([]string)
        if !ok {
            continue
        }
        ss := frameLines[4].String()
        frameLines[1].Reset()
        frameLines[2].Reset()
        writeRune(&frameLines[1], '│')
        i := 0
        for e := cols.Front(); e != nil; {
            writeString(&frameLines[1], alignCell(row[i], e.Value.(*Column).Align, e.Value.(*Column).Width))
            writeRune(&frameLines[1], '│')
            writeString(&frameLines[2], row[i])

            e = e.Next()
            if e != nil {
                writeRune(&frameLines[2], ';')
            }
            i++
        }

        fmt.Println(frameLines[2].String())

        value = value.Next()
        if value != nil {
            fmt.Println(ss)
        }
    }
}

func doPrintTable(mode TableMode, cols *list.List, values *list.List) {
    if mode == TABLE {
        doPrintStandardTable(cols, values)
    } else {
        doPrintTableExt(mode, cols, values)
    }
}

func getRowValue(colPath string, index int, value interface{}) (string, error) {
    var row string
    if colPath == "@index" {
        row = strconv.Itoa(index)
    } else if !strings.Contains(colPath, "{{") {
        val, ok := value.(map[string]interface{})
        if !ok {
            row = typeJudgment(value)
            return row, nil
        }
        if _, ok := val[colPath]; !ok {
            return row, UseError.FomatError(GetMessageWithOneParam(MSG_OUTPUT_COLS_PARAM_ERROR, colPath))
        }
        for i, v := range val {
            if strings.EqualFold(i, colPath) {
                row = typeJudgment(v)
                break
            }
        }
    } else {
        key := colPath[7 : len(colPath)-2]
        err := checkParamIsValid(key, value)
        if err != nil {
            return row, UseError.FomatError(err)
        }
        s, err := raymond.Render(colPath, value)
        s = strings.ReplaceAll(s, "&quot;", "\"")
        if err != nil {
            return row, CliError.FomatError(GetMessageWithOneParam(MSG_TABLE_OUTPUT_ERROR, "Failed replacing quotes in parameter values in the table:"+err.Error()))
        }
        row = s
    }
    return row, nil
}

func checkParamIsValid(colPath string, value interface{}) error {
    current := colPath
    if idx := strings.Index(colPath, Separator); idx > 0 {
        current = colPath[0:idx]
    }
    if val, ok := value.(map[string]interface{}); ok {
        if newValue, ok := val[current]; ok {
            if len(current) == len(colPath) {
                return nil
            } else {
                return checkParamIsValid(colPath[len(current)+1:], newValue)
            }
        }
    }
    return fmt.Errorf(GetMessageWithOneParam(MSG_OUTPUT_COLS_PARAM_ERROR, current))
}

func typeJudgment(str interface{}) (row string) {
    for i, v := range paramMap {
        if i.String() == reflect.TypeOf(str).String() {
            row = fmt.Sprintf(v, str)
            break
        }
    }
    return row
}

// 计算列宽
func getWideMap(value interface{}, index int, cols *list.List, wideMap map[string]int) error {
    col := cols.Front()
    i := 0
    var lineLen int
    for ; col != nil; {
        cur, ok := col.Value.(*Column)
        if !ok {
            continue
        }
        row, err := getRowValue(cur.ColPath, index, value)
        if err != nil {
            return err
        }
        l := len(row)
        if l > cur.Width {
            cur.Width = l
        }
        if _, ok := wideMap[cur.Name]; ok {
            if wideMap[cur.Name] < cur.Width {
                wideMap[cur.Name] = cur.Width
                lineLen += cur.Width
            }
        } else {
            wideMap[cur.Name] = cur.Width
            lineLen += cur.Width
        }
        col = col.Next()
        i++
    }
    if lineLen > 0 {
        wideMap ["lineLen"] += lineLen
    }
    return nil
}

// 组装待打印的行值
func getRowLineValue(value interface{}, index, columnNum int, cols *list.List, wideMap map[string]int) ([]string, error) {
    row := make([]string, columnNum)
    col := cols.Front()
    k := 0
    for ; col != nil; {
        cur, ok := col.Value.(*Column)
        if !ok {
            continue
        }
        rowValue, err := getRowValue(cur.ColPath, index, value)
        if err != nil {
            return row, err
        }
        row[k] = rowValue
        cur.Width = wideMap[cur.Name]
        if cur.Width > cur.Max && cur.Max > 0 {
            cur.Width = cur.Max
        }
        length := len(row[k])
        if cur.Width < length {
            valueSlice := splitValue(row[k], cur.Width)
            row[k] = strings.Join(valueSlice, NewlineSeparator)
        }
        col = col.Next()
        k++
    }
    return row, nil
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
    temp := str[:wide]
    if len([]rune(temp)) == len(temp) {
        return temp
    }
    newTempStrToSub := substr(temp, wide, str)
    offset := 0
    for i := len(newTempStrToSub) - 1; i >= 0; i-- {
        switch {
        case newTempStrToSub[i] >= 0 && newTempStrToSub[i] <= 127:
            return string(newTempStrToSub[:i+1])
        case newTempStrToSub[i] >= 128 && newTempStrToSub[i] <= 191:
            offset++
        case newTempStrToSub[i] >= 192 && newTempStrToSub[i] <= 253:
            length := 0
            switch {
            case newTempStrToSub[i]&252 == 252:
                length = 6
            case newTempStrToSub[i]&248 == 248:
                length = 5
            case newTempStrToSub[i]&240 == 240:
                length = 4
            case newTempStrToSub[i]&224 == 224:
                length = 3
            default:
                length = 2
            }
            if offset+1 == length {
                return string(newTempStrToSub[:i+length])
            }
            return string(newTempStrToSub[:i])
        }
    }
    return NullString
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

// 组装待打印的列值
func getColValues(cols *list.List, outputCtx string, tablePath string) (values *list.List) {
    columnNum := cols.Len()
    terminalWide, err := checkColValues(columnNum, outputCtx)
    if err != nil {
        CliError.Errorln(err)
        return nil
    }
    values = list.New()
    pathSlice := strings.Split(tablePath, Comma)
    for i, v := range pathSlice {
        var colValues interface{}
        decoder := json.NewDecoder(bytes.NewBufferString(outputCtx))
        decoder.UseNumber()
        if err := decoder.Decode(&colValues); err != nil {
            CliError.Errorln(GetMessageWithOneParam(MSG_TABLE_OUTPUT_ERROR, "Failed to deserialize the content of response.body:"+err.Error()))
            return nil
        }
        if v != NullString {
            colValues = GetObject(colValues, v, Separator)
        }
        if colValues == nil {
            return nil
        }
        colValueKind := reflect.TypeOf(colValues).Kind()
        if colValueKind != reflect.Slice && colValueKind != reflect.Array {
            wideMap := make(map[string]int)
            if err = getWideMap(colValues, 1+i, cols, wideMap); err != nil {
                Errorln(err)
                return nil
            }
            resultMap := getColWides(wideMap, terminalWide)
            row, err := getRowLineValue(colValues, 1+i, columnNum, cols, resultMap)
            if err != nil {
                Errorln(err)
                return nil
            }
            values.PushBack(row)
            continue
        }
        if i > 0 {
            CliError.Errorln(GetMessage(MSG_DOES_NOT_SUPPORT_MULTI_ARRAY_PARSING_ERROR))
            return nil
        }
        count := reflect.ValueOf(colValues).Len()
        wideMap, err := getWideMapValue(count, colValues, cols)
        if err != nil {
            CliError.Errorln(GetMessageWithOneParam(MSG_GET_TABLE_COLUMN_WIDTH_DEPEND_ON_RESPONSE_ERROR, err.Error()))
            return nil
        }
        resultMap := getColWides(wideMap, terminalWide)
        for index := 0; index < count; index++ {
            colValue := reflect.ValueOf(colValues).Index(index)
            row, err := getRowLineValue(colValue.Interface(), index+1, columnNum, cols, resultMap)
            if err != nil {
                Errorln(err)
                return nil
            }
            values.PushBack(row)
        }
    }
    return
}

func getWideMapValue(count int, colValues interface{}, cols *list.List) (map[string]int, error) {
    wideMap := make(map[string]int)
    for index := 0; index < count; index++ {
        colValue := reflect.ValueOf(colValues).Index(index)
        err := getWideMap(colValue.Interface(), index+1, cols, wideMap)
        if err != nil {
            return wideMap, err
        }
    }
    return wideMap, nil
}

func checkColValues(columnNum int, outputCtx string) (int, error) {
    if columnNum+1+columnNum*minColWide > 120 {
        return -1, fmt.Errorf(GetMessage(MSG_TOO_MANY_COLUMNS_TO_DISPLAY_ERROR))
    }
    terminalWide, err := GetTermBoxWide()
    if err != nil {
        if !IsWindows() {
            return -1, fmt.Errorf(GetMessageWithOneParam(MSG_TABLE_OUTPUT_ERROR, "Failed to get terminal width:"+err.Error()))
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
    getWides(wideMap, terminalWide, resultMap)
    return
}

func getWides(wideMap map[string]int, totalWide int, resultMap map[string]int) {
    if len(wideMap) <= 0 {
        return
    }
    var lens int
    avg := (totalWide - lens - len(wideMap) - 1) / len(wideMap)
    flag := true
    for j, k := range wideMap {
        if k <= avg {
            resultMap[j] = k
            lens += k
            delete(wideMap, j)
            flag = false
        }
    }
    if flag {
        for j := range wideMap {
            resultMap[j] = avg
        }
        return
    }
    totalWide = totalWide - lens - len(resultMap) - 1
    getWides(wideMap, totalWide, resultMap)
}

/*
    * --output-cols="Name,CreationDate,Location"  定义列
    * --output-rows="ListAllMyBucketsResult.Buckets.Bucket[0]"  定义行
    *  hcloud OBS GetAllMyBucket --region="cn-north-7"  --output-cols="Name,CreationDate,Location"  --output-rows="ListAllMyBucketsResult.Buckets.Bucket"
    *  Example:
   	┌───┬─────────────────────────────────────────────────────────┬────────────────────────┬──────────┐
   	│NO.│                          Name                           │      CreationDate      │ Location │
   	├───┼─────────────────────────────────────────────────────────┼────────────────────────┼──────────┤
   	│ 1 │                           abt                           │2020-06-03T08:29:03.202Z│cn-north-7│
   	├ ─ ┼ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ┼ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─┼─ ─ ─ ─ ─ ┤
   	│ 2 │                           abv                           │2020-06-08T06:48:59.912Z│cn-north-7│
   	├ ─ ┼ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ┼ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─┼─ ─ ─ ─ ─ ┤
   	│ 3 │aosblueprints-cn-north-7-f5283fc157604ee7b7073a7a346714f7│2019-05-13T06:18:35.720Z│cn-north-7│
   	└───┴─────────────────────────────────────────────────────────┴────────────────────────┴──────────┘
*/
func doTableOutput(outputCtx string, outputDef *TablePrintInfo, format string) {
    mode, outputItems := getTableFormat(format)
    cols := list.New()
    outputColumnDef := outputDef.Columns
    for index := 0; index < len(outputColumnDef); index++ {
        column := outputColumnDef[index]
        column.Max = column.Width
        if len(outputItems) != 0 {
            column.Max = 0
        }
        if len(column.ColPath) == 0 {
            if strings.Contains(column.Name, ParamOnePrefix) {
                column.ColPath = column.Name
            } else {
                column.ColPath = "{{this." + column.Name + "}}"
            }
        }
        if len(column.Label) == 0 {
            column.Label = strings.Title(column.Name)
        }
        column.Width = len(column.Label)
        if len(outputItems) == 0 || sliceIndex(outputItems, column.Name) > -1 {
            cols.PushBack(&column)
        }
    }
    colValues := getColValues(cols, outputCtx, outputDef.TablePath)
    if colValues == nil {
        return
    }
    doPrintTable(mode, cols, colValues)
}

func sliceIndex(fcs []string, s string) int {
    for idx, f := range fcs {
        if f == s {
            return idx
        }
    }
    return -1
}

func alignCell(s string, mode AlignMode, width int) (result string) {
    if width < 3 {
        width = 3
    }
    l := len(s)
    switch {
    case l < width:
        var padding int
        switch mode {
        case alignLeft:
            padding = 0
        case AlignCentre:
            padding = (width - l) / 2
        case alignRight:
            fallthrough
        default:
            padding = width - l
        }
        result = duplicate(' ', padding) + s + duplicate(' ', width-l-padding)
    case width == l:
        result = s
    case width < l:
        result = s[:width-3] + "..."
    }
    result += duplicate(' ', GetChineseWordCount(result))
    return
}

func duplicate(r rune, len int) string {
    var sb strings.Builder
    for i := 0; i < len; i++ {
        writeRune(&sb, r)
    }
    return sb.String()
}

// 表格化输出前准备工作：列字段和位置信息补全
func TableOutput(body string, outputDef *OutputDefinition, format string) {
    if outputDef == nil || outputDef.TableFormat == nil {
        Warnln(GetMessage(MSG_OUTPUT_UNKNOW_ERROR))
        PrintPrettyJson(body, nil)
        return
    }
    tablePath := outputDef.TableFormat.TablePath
    columns := outputDef.TableFormat.Columns
    isEmptyColumns := (len(columns) == 1 && strings.EqualFold(columns[0].Name, "NO.")) || len(columns) == 0
    // 表格化输出整个body体
    if isEmptyColumns && len(tablePath) == 0 {
        CLIDebug("Outputs the whole body in a table.")
        var data interface{}
        err := json.Unmarshal([]byte(body), &data)
        if err != nil {
            CliError.Errorln(GetMessageWithOneParam(MSG_TABLE_OUTPUT_ERROR, "Failed to parse response.body content:"+err.Error()))
            return
        }
        if completeColumns(data, outputDef) {
            return
        }
    }
    // 表格化输出body体内的部分内容
    if isEmptyColumns && len(tablePath) != 0 {
        CLIDebug("Outputs part of body in a table.")
        if len(strings.Split(tablePath, Comma)) > 1 || strings.HasSuffix(tablePath, "]") {
            UseError.Errorln(GetMessage(MSG_MISS_TABLE_PARAM_ERROR))
            return
        }
        var bodyMap = make(map[string]interface{})
        err := ConvertStrToMap(body, &bodyMap)
        if err != nil {
            CliError.Errorln(GetMessageWithOneParam(MSG_TABLE_OUTPUT_ERROR, "Failed to parse response.body content into map:"+err.Error()))
            return
        }
        result := GetObject(bodyMap, tablePath, Separator)
        if result == nil || completeColumns(result, outputDef) {
            return
        }
    }
    err := modifyTablePath(tablePath, outputDef)
    if err != nil {
        Errorln(err.Error())
        return
    }
    doTableOutput(body, outputDef.TableFormat, format)
}

func modifyTablePath(tablePath string, outputDef *OutputDefinition) error {
    if strings.Contains(tablePath, ",[") {
        paths := strings.Split(tablePath, Comma)
        index := strings.Index(paths[0], "[")
        if index == -1 {
            return UseError.FomatError(GetMessageWithOneParam(MSG_OUTPUT_ROWS_PARAM_OF_ARRAY_OR_SLICE_EXPRESSION_ERROR, paths[0]))
        }
        for i := 1; i < len(paths); i++ {
            paths[i] = paths[0][:index] + paths[i]
        }
        outputDef.TableFormat.TablePath = strings.Join(paths, Comma)
    }
    return nil
}

func completeColumns(data interface{}, outputDef *OutputDefinition) bool {
    switch reflect.TypeOf(data).Kind() {
    case reflect.Slice, reflect.Array:
        obj, ok := data.([]interface{})
        if !ok {
            CliError.Errorln(GetMessage(MSG_NOT_ARRAY_OR_SLICE_ERROR))
            return true
        }
        jsonMap, ok := obj[0].(map[string]interface{})
        if ok {
            for key := range jsonMap {
                colum := Column{
                    Name:  key,
                    Align: AlignCentre,
                }
                outputDef.TableFormat.Columns = append(outputDef.TableFormat.Columns, colum)
            }
        } else {
            index := strings.LastIndex(outputDef.TableFormat.TablePath, Separator)
            colum := Column{
                Name:  outputDef.TableFormat.TablePath[index+1:],
                Align: AlignCentre,
            }
            outputDef.TableFormat.Columns = append(outputDef.TableFormat.Columns, colum)
        }
        return false
    default:
        CliError.Errorln(GetMessage(MSG_NOT_ARRAY_OR_SLICE_ERROR))
        return true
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

// 获取终端宽度
func GetTermBoxWide() (int, error) {
    termID := int(os.Stdout.Fd())
    termWidth, _, termSizeErr := terminal.GetSize(termID)
    if termSizeErr != nil {
        return 0, termSizeErr
    }
    return termWidth, nil
}
