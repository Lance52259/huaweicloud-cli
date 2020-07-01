package cli

import (
    "container/list"
    "encoding/json"
    "fmt"
    "github.com/aymerick/raymond"
    "github.com/nsf/termbox-go"
    "hwcloudcli/config"
    "hwcloudcli/meta"
    "hwcloudcli/util"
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

var paramMap = map[reflect.Kind]string {
    reflect.String : "%v",
    reflect.Int : "%d",
    reflect.Int8 :"%d",
    reflect.Int16 : "%d",
    reflect.Int32 : "%d",
    reflect.Int64 : "%d",
    reflect.Bool : "%t",
    reflect.Float32 : "%g",
    reflect.Float64 : "%g",
    reflect.Uint8 : "%c",
}

var minColWide int = 3

func getTableFormat(format string) (mode TableMode, outputItems []string) {

    mode = TABLE
    switch {
    case strings.HasPrefix(format, "table("):
        outputStr := format[len("table(") : len(format)-1]
        outputItems = strings.Split(outputStr, ",")
    case format == "csv":
        mode = CSV
    case strings.HasPrefix(format, "csv("):
        mode = CSV
        outputStr := format[len("csv(") : len(format)-1]
        outputItems = strings.Split(outputStr, ",")
    case format == "value":
        mode = VALUE
    case strings.HasPrefix(format, "value("):
        mode = VALUE
        outputStr := format[len("value(") : len(format)-1]
        outputItems = strings.Split(outputStr, ",")
    }

    return
}


// table frame lines
//
// frameLines[0] : "┌─────┬────────────────────────────────────┬────────────────────┬────────────────────────────────┬───────┐"
//
// frameLines[1] : "│ Num │                 Id                 │        Name        │           Addresses            │Status │"
//
// frameLines[2] : "├─────┼────────────────────────────────────┼────────────────────┼────────────────────────────────┼───────┤"
//
// frameLines[3] : "│1    │cc63706a-a5d9-4fd7-b064-1586c4b2bd42│hcloudTest4         │192.168.0.182                   │ACTIVE │"
//
// frameLines[4] : "└─────┴────────────────────────────────────┴────────────────────┴────────────────────────────────┴───────┘"
//
// frameLines[5] : "├ ─ ─ ┼ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─┼─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ┼ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─┼─ ─ ─ ─┤"

func getStandardTableFrameLines(cols *list.List) (frameLines [5]strings.Builder, frameLineMap map[int]strings.Builder) {
    var maxCount int
    for e := cols.Front(); e != nil; {
        result := alignCellOfTable(e.Value.(*meta.Column).Label, meta.ALIGN_CENTRE, e.Value.(*meta.Column).Width)
        count := len(strings.Split(result, "\n"))
        if count > maxCount {
            maxCount = count
        }
        e = e.Next()
    }

    writeRune(&frameLines[0], '┌')
    writeRune(&frameLines[2], '├')
    writeRune(&frameLines[3], '└')
    writeRune(&frameLines[4], '├')

    frameLineMap = make(map[int]strings.Builder)

    for k := 0; k < maxCount; k++ {
        var x = 0
        writeRune(&frameLines[1], '│')
        for e := cols.Front(); e != nil; {
            if k == maxCount - 1 {
                for i := 0; i < e.Value.(*meta.Column).Width; i++ {
                    writeRune(&frameLines[0], '─')
                    writeRune(&frameLines[2], '─')
                    writeRune(&frameLines[3], '─')
                    if x % 2 == 0 {
                        writeRune(&frameLines[4], ' ')
                    } else {
                        writeRune(&frameLines[4], '─')
                    }
                    x++
                }
            }
            value := alignCellOfTable(e.Value.(*meta.Column).Label, meta.ALIGN_CENTRE, e.Value.(*meta.Column).Width)
            strs := strings.Split(value, "\n")
            if len(strs) > k {
                writeString(&frameLines[1], alignCellOfTable(strs[k], meta.ALIGN_CENTRE, e.Value.(*meta.Column).Width))
                writeRune(&frameLines[1], '│')
            } else {
                value := strings.Repeat(" ", e.Value.(*meta.Column).Width)
                writeString(&frameLines[1], value)
                writeRune(&frameLines[1], '│')
            }
            e = e.Next()
            if k < maxCount - 1 {
                continue
            }
            if e == nil {
                writeRune(&frameLines[0], '┐')
                writeRune(&frameLines[2], '┤')
                writeRune(&frameLines[3], '┘')
                writeRune(&frameLines[4], '┤')
                x++
            } else {
                writeRune(&frameLines[0], '┬')
                writeRune(&frameLines[2], '┼')
                writeRune(&frameLines[3], '┴')
                writeRune(&frameLines[4], '┼')
                x++
            }
        }
		frameLineMap[k] = frameLines[1]
		frameLines[1].Reset()
    }
    return
}

func alignCellOfTable(s string, mode meta.AlignMode, width int) (result string) {
    if width < minColWide {
        width = minColWide
    }
    valueLen := len(s)
    switch {
    case width > valueLen:
        padding := getPadding(mode, width, valueLen)
        result = duplicate(' ', padding) + s + duplicate(' ', width-valueLen-padding)
    case width == valueLen:
        result = s
    case width < valueLen:
        strs := splitValue(s, width)
        result = strings.Join(strs, "\n")
    }
    result += duplicate(' ', util.GetChineseWordCount(result))
    return
}

func getPadding(mode meta.AlignMode, width int, valueLen int) (padding int) {
    switch mode {
    case meta.ALIGN_LEFT:
        padding = 0
    case meta.ALIGN_CENTRE:
        padding = (width - valueLen) / 2
    case meta.ALIGN_RIGHT:
        fallthrough
    default:
        padding = width - valueLen
    }
    return
}

func getTableExtFrameLines(cols *list.List) (frameLines [5]strings.Builder) {

    for e := cols.Front(); e != nil; {
        writeString(&frameLines[1], e.Value.(*meta.Column).Label)
        e = e.Next()
        if e != nil {
            writeRune(&frameLines[1], ',')
        }
    }

    return
}

func doPrintStandardTable(cols *list.List, values *list.List) {

    // print table frame
    frameLines, frameLine := getStandardTableFrameLines(cols)
    fmt.Println(frameLines[0].String())
    for _, v := range frameLine {
        fmt.Println(v .String())
    }
    fmt.Println(frameLines[2].String())

    // print table cols values
    value := values.Front()
    for value != nil {
        row, ok := value.Value.([]string)
        if !ok {
            continue
        }
        var ins int = 1
        for _, v := range row {
            count := strings.Count(v,"\n") + 1
            if ins < count {
                ins = count
            }
        }
        ss := frameLines[4].String()
        frameLines[1].Reset()
        frameLines[2].Reset()
        writeRune(&frameLines[1], '│')
        for k := 0; k < ins; k++ {
            i := 0
            for e := cols.Front(); e != nil; {
                strs := strings.Split(row[i], "\n")
                if len(strs) > k {
                    writeString(&frameLines[1], alignCell(strs[k], e.Value.(*meta.Column).Align, e.Value.(*meta.Column).Width))
                    writeRune(&frameLines[1], '│')
                    writeString(&frameLines[2], strs[k])
                } else {
                    value := strings.Repeat(" ", e.Value.(*meta.Column).Width)
                    writeString(&frameLines[1], value)
                    writeRune(&frameLines[1], '│')
                    writeString(&frameLines[2], value)
                }
                e = e.Next()
                if e != nil {
                    writeRune(&frameLines[2], ',')
                }

                i++
            }

            fmt.Println(frameLines[1].String())
            frameLines[1].Reset()
            frameLines[2].Reset()
            writeRune(&frameLines[1], '│')
        }
        value = value.Next()
        if value != nil {
            fmt.Println(ss)
        }
    }

    fmt.Println(frameLines[3].String())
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
            writeString(&frameLines[1], alignCell(row[i], e.Value.(*meta.Column).Align, e.Value.(*meta.Column).Width))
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

func getRowValue(colPath string, index int, value interface{}) (row string) {

    if colPath == "@index" {
        row = strconv.Itoa(index)
    } else if !strings.Contains(colPath, "{{") {
        if val,ok := value.(map[string]interface{}); ok {
            for i, v := range val {
                if strings.EqualFold(i, colPath) {
                    row = typeJudgment(v)
                    return
                }
            }
        }
        row = typeJudgment(value)
    } else {
        s, err := raymond.Render(colPath, value)
        s = strings.ReplaceAll(s,"&quot;", "\"")
        if err != nil {
            row = err.Error()
        } else {
            row = s
        }
    }
    return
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

func getWideMap(value interface{}, index int, cols *list.List, wideMap map[string]int) {
    col := cols.Front()
    i := 0
    var lineLen int
    for ; col != nil; {
        cur, ok := col.Value.(*meta.Column)
        if !ok {
            continue
        }
        row := getRowValue(cur.ColPath, index, value)
        l := len(row)
        if l > cur.Width {
            cur.Width = l
        }
        if _, ok := wideMap[cur.Name]; ok {
            if  wideMap[cur.Name] < cur.Width{
                wideMap[cur.Name] = cur.Width
                lineLen += cur.Width
            }
        }else {
            wideMap[cur.Name] = cur.Width
            lineLen += cur.Width
        }

        col = col.Next()
        i++
    }
    if lineLen > 0 {
        wideMap ["lineLen"] += lineLen
    }
    return
}

func getRowLineValue(value interface{}, index, columnNum int, cols *list.List, wideMap map[string]int) []string {
    row := make([]string, columnNum)
    col := cols.Front()
    k := 0
    for ; col != nil; {
        cur, ok := col.Value.(*meta.Column)
        if !ok {
            continue
        }
        row[k] = getRowValue(cur.ColPath, index, value)

        cur.Width = wideMap[cur.Name]
        if cur.Width > cur.Max && cur.Max > 0 {
            cur.Width = cur.Max
        }
        length := len(row[k])
        if cur.Width < length {
            strs := splitValue(row[k], cur.Width)
            row[k] = strings.Join(strs, "\n")
        }
        col = col.Next()
        k++
    }

    return row
}

func splitValue(value string, averageWide int) (strs []string){
    for{
        if len(value) <= averageWide {
            strs = append(strs, value)
            break
        }
        if len(value) > averageWide {
            strs = append(strs, value[ : averageWide])
            value = value[averageWide : ]
        }
    }
    return
}

func getColValues(cols *list.List, outputCtx string, tablePath string) (values *list.List) {

    columnNum := cols.Len()
    if columnNum + 1 + columnNum * minColWide > 120 {
        fmt.Println(util.GetMessage(util.MSG_TOO_MANY_COLUMNS_TO_DISPLAY_ERROR, config.Language))
        return
    }

    if err := termbox.Init(); err != nil {
        panic(err)
    }
    termboxWide, _ := termbox.Size()
    termbox.Close()

    values = list.New()
    pathSlice := strings.Split(tablePath, ",")
    for i, v := range pathSlice {
        var colValues interface{}

        err := json.Unmarshal([]byte(outputCtx), &colValues)
        if err != nil {
            fmt.Println(util.GetMessage(util.MSG_OUTPUT_UNKNOW_ERROR, config.Language))
            return
        }
        if v != "" {
            colValues = util.GetObject(colValues, v, config.Separator)
        }
        if colValues == nil {
            values = nil
            break
        }

        colValueKind := reflect.TypeOf(colValues).Kind()
        if colValueKind != reflect.Slice && colValueKind != reflect.Array {
            wideMap := make(map[string]int)
            getWideMap(colValues, 1 + i, cols, wideMap)
            resultMap := getColWides(wideMap, termboxWide)
            row := getRowLineValue(colValues, 1 + i, columnNum, cols, resultMap)
            values.PushBack(row)
        } else {
            if i > 0 {
                fmt.Println(util.GetMessage(util.MSG_DOES_NOT_SUPPORT_MULTI_ARRAY_PARSING_ERROR, config.Language))
                break
            }
            count := reflect.ValueOf(colValues).Len()
            wideMap := make(map[string]int)
            for index := 0; index < count; index++ {
                colValue := reflect.ValueOf(colValues).Index(index)
                getWideMap(colValue.Interface(), index + 1, cols, wideMap)
            }
            resultMap := getColWides(wideMap, termboxWide)
            for index := 0; index < count; index++ {
                colValue := reflect.ValueOf(colValues).Index(index)
                row := getRowLineValue(colValue.Interface(), index+1, columnNum, cols, resultMap)
                values.PushBack(row)
            }
        }
    }
    return
}

func getColWides(wideMap map[string]int, termboxWide int)(resultMap map[string]int){
	lineLen := wideMap["lineLen"]
    delete(wideMap, "lineLen")
    if lineLen + len(wideMap) + 1 <= termboxWide {
        resultMap = wideMap
        return
    }
    resultMap = make(map[string]int)
    getWides(wideMap, termboxWide, resultMap)
    return
}

func getWides(wideMap map[string]int, totalWide int, resultMap map[string]int) {
    if len(wideMap) <= 0 {
        return
    }
    var lens int
    avg := (totalWide - lens - len(wideMap) - 1)/ len(wideMap)
    var flag bool = true
    for j, k := range wideMap {
        if k <= avg {
            resultMap[j] = k
            lens += k
            delete(wideMap, j)
            flag = false
        }
    }
    if flag {
        for j, _ := range wideMap {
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
func doTableOutput(outputCtx string, outputDef *meta.TablePrintInfo, format string) {
    // get output de tail info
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
            if strings.Contains(column.Name, "-") {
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

func alignCell(s string, mode meta.AlignMode, width int) (result string) {
    if width < 3 {
        width = 3
    }

    l := len(s)
    switch {
    case l < width:
        var padding int
        switch mode {
        case meta.ALIGN_LEFT:
            padding = 0
        case meta.ALIGN_CENTRE:
            padding = (width - l) / 2
        case meta.ALIGN_RIGHT:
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

    result += duplicate(' ', util.GetChineseWordCount(result))

    return
}

func duplicate(r rune, len int) string {
    var sb strings.Builder
    for i := 0; i < len; i++ {
        writeRune(&sb, r)
    }
    return sb.String()
}

func jsonOutput(body string, outputDef *meta.OutputDefinition) {
    if outputDef != nil {
        var bodyMap = make(map[string]interface{})
        err := util.ConvertStrToMap(body, &bodyMap)
        if err != nil {
            fmt.Println(util.GetMessage(util.MSG_OUTPUT_UNKNOW_ERROR, config.Language))
            util.PrintPrettyJson(body)
            return
        }

        jsonStr := outputDef.PrettyJson
        if len(jsonStr) > 0 {
            objStr := util.Render(jsonStr, bodyMap)
            fmt.Println(objStr)
            return
        }
    }

    util.PrintPrettyJson(body)
}

func tableOutput(body string, outputDef *meta.OutputDefinition, format string) {
	if outputDef == nil {
	    util.PrintPrettyJson(body)
    }
	tablePath := outputDef.TableFormat.TablePath
    // Print all the body
    if len(outputDef.TableFormat.Columns) == 1 && len(tablePath) == 0 {
        var data interface{}
        err := json.Unmarshal([]byte(body), &data)
        if err != nil {
            fmt.Println(util.GetMessage(util.MSG_OUTPUT_UNKNOW_ERROR, config.Language))
            util.PrintPrettyJson(body)
            return
        }
        if completeColumns(data, outputDef) {
            return
        }
    }
    // Print the specified part of the body
    if len(outputDef.TableFormat.Columns) == 1 && len(tablePath) != 0 {
        if len(strings.Split(tablePath, ",")) > 1 || strings.HasSuffix(tablePath, "]") {
            fmt.Println(util.GetMessage(util.MSG_MISS_TABLE_PARAM_ERROR, config.Language))
            return
        }
        var bodyMap = make(map[string]interface{})
        error := util.ConvertStrToMap(body, &bodyMap)
        if error != nil {
            fmt.Println(util.GetMessage(util.MSG_OUTPUT_UNKNOW_ERROR, config.Language))
            util.PrintPrettyJson(body)
            return
        }
        result := util.GetObject(bodyMap, tablePath, config.Separator)
        if  result == nil || completeColumns(result, outputDef) {
            return
        }
    }

    doTableOutput(body, outputDef.TableFormat, format)
}

func completeColumns(data interface{}, outputDef *meta.OutputDefinition)  bool {
    switch reflect.TypeOf(data).Kind() {
    case reflect.Slice, reflect.Array:
        obj, ok := data.([]interface{})
        if !ok {
            fmt.Println(util.GetMessage(util.MSG_NOT_ARRAY_OR_SLICE_ERROR, config.Language))
            return true
        }
        if jsonMap, ok := obj[0].(map[string]interface{}); ok {
            for key := range jsonMap {
                colum := meta.Column{
                    Name:  key,
                    Align: meta.ALIGN_CENTRE,
                }
                outputDef.TableFormat.Columns = append(outputDef.TableFormat.Columns, colum)
            }
            return false
        }
        return true
    default:
        fmt.Println(util.GetMessage(util.MSG_NOT_ARRAY_OR_SLICE_ERROR, config.Language))
        return true
    }
}

/*
    --output support:
    json : Pretty encode JSON
    table:  table format, support column param, --format="table(fieldName1,fieldName2:sort=1:label='My Field')"
    csv : similar with table, with comma(,)
    value: similar with table, but just one column and no title.  --output="value(projectId)")
    value is very useful for bash script
 */
func processOutput(body string, format string, apiDef *meta.ApiDefinition) {

    if len(body) == 0 {
        return
    }

    switch {
    case format == "json":
        jsonOutput(body, apiDef.Output)
    case strings.HasPrefix(format, "table"), strings.HasPrefix(format, "csv"), strings.HasPrefix(format, "value"):
        tableOutput(body, apiDef.Output, format)
    case format == "raw":
        fallthrough
    default:
        util.PrintPrettyJson(body)
    }
}

func writeString(b *strings.Builder, s string) {
    _, err := b.WriteString(s)
    if err != nil {
        fmt.Println(err)
    }
}

func writeRune(b *strings.Builder, r rune) {
    _, err := b.WriteRune(r)
    if err != nil {
        fmt.Println(err)
    }
}
