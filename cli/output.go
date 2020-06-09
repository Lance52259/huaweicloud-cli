package cli

import (
    "container/list"
    "fmt"
    "github.com/aymerick/raymond"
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
// frameLines[1] : "│Index│                 Id                 │        Name        │           Addresses            │Status │"
//
// frameLines[2] : "├─────┼────────────────────────────────────┼────────────────────┼────────────────────────────────┼───────┤"
//
// frameLines[3] : "│1    │cc63706a-a5d9-4fd7-b064-1586c4b2bd42│hcloudTest4         │192.168.0.182                   │ACTIVE │"
//
// frameLines[4] : "└─────┴────────────────────────────────────┴────────────────────┴────────────────────────────────┴───────┘"
//
// frameLines[5] : "├ ─ ─ ┼ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─┼─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ┼ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─┼─ ─ ─ ─┤"
func getStandardTableFrameLines(cols *list.List) (frameLines [5]strings.Builder) {
    writeRune(&frameLines[0], '┌')
    writeRune(&frameLines[1], '│')
    writeRune(&frameLines[2], '├')
    writeRune(&frameLines[3], '└')
    writeRune(&frameLines[4], '├')

    var x = 0
    for e := cols.Front(); e != nil; {
        for i := 0; i < e.Value.(*meta.Column).Width; i++ {
            writeRune(&frameLines[0], '─')
            writeRune(&frameLines[2], '─')
            writeRune(&frameLines[3], '─')
            if x%2 == 0 {
                writeRune(&frameLines[4], ' ')
            } else {
                writeRune(&frameLines[4], '─')
            }
            x++
        }
        writeString(&frameLines[1], alignCell(e.Value.(*meta.Column).Label, meta.ALIGN_CENTRE, e.Value.(*meta.Column).Width))
        writeRune(&frameLines[1], '│')
        e = e.Next()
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
    frameLines := getStandardTableFrameLines(cols)
    fmt.Println(frameLines[0].String())
    fmt.Println(frameLines[1].String())
    fmt.Println(frameLines[2].String())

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
                writeRune(&frameLines[2], ',')
            }
            i++
        }

        fmt.Println(frameLines[1].String())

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
    } else {
        s, err := raymond.Render(colPath, value)
        if err != nil {
            row = err.Error()
        } else {
            row = s
        }
    }

    return
}

func getRowLineValue(value interface{}, index, columnNum int, cols *list.List) []string {

    row := make([]string, columnNum)
    var lineLen int
    col := cols.Front()
    i := 0
    for ; col != nil; {

        cur, ok := col.Value.(*meta.Column)
        if !ok {
            continue
        }

        row[i] = getRowValue(cur.ColPath, index, value)

        l := len(row[i])
        if l > cur.Width {
            cur.Width = l
        }

        if cur.Width > cur.Max && cur.Max > 0 {
            cur.Width = cur.Max
        }

        lineLen += cur.Width
        col = col.Next()
        i++
    }

    return row
}

func getColValues(cols *list.List, outputCtx map[string]interface{}, tablePath string) (values *list.List) {

    columnNum := cols.Len()
    values = list.New()

    colValues := util.GetObject(outputCtx, tablePath, config.Separator)
    colValueKind := reflect.TypeOf(colValues).Kind()
    if colValueKind != reflect.Slice && colValueKind != reflect.Array {
        row := getRowLineValue(colValues, 0, columnNum, cols)
        values.PushBack(row)
    } else {
        count := reflect.ValueOf(colValues).Len()
        for index := 0; index < count; index++ {
            colValue := reflect.ValueOf(colValues).Index(index)
            row := getRowLineValue(colValue.Interface(), index, columnNum, cols)
            values.PushBack(row)
        }
    }

    return
}


/*
    --format=table   				Display all columns
    --format=table(id,name,status)	Special columns
    hcloud ecs list --format="table(id,name,status)"
    Example:
    ┌────────────────────────────────────┬─────────────────┬───────┐
    │                 Id                 │      Name       │Status │
    ├────────────────────────────────────┼─────────────────┼───────┤
    │73ac0862-09f8-4912-af76-04052ef42f74│crc-cluster-15536│ACTIVE │
    │a44e57e8-a37c-4bcc-b388-a98ab0a51867│abchow-docker    │SHUTOFF│
    └────────────────────────────────────┴─────────────────┴───────┘
 */
func doTableOutput(outputCtx map[string]interface{}, outputDef *meta.TablePrintInfo, format string) {

    // get output detail info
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
            column.ColPath = "{{this." + column.Name + "}}"
        }

        if len(column.Label) == 0 {
            column.Label = strings.Title(column.Name)
        }

        column.Width = len(column.Label)

        if len(outputItems) == 0 || sliceIndex(outputItems, column.Name) > -1 {
            cols.PushBack(&column)
        }
    }

    if len(outputDef.TablePath) == 0 {
        return
    }

    colValues := getColValues(cols, outputCtx, outputDef.TablePath)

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
    case width < 1:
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
    if outputDef != nil {
        var bodyMap = make(map[string]interface{})
        err := util.ConvertStrToMap(body, &bodyMap)
        if err != nil {
            fmt.Println(util.GetMessage(util.MSG_OUTPUT_UNKNOW_ERROR, config.Language))
            util.PrintPrettyJson(body)
            return
        }

        if outputDef.TableFormat != nil {
            doTableOutput(bodyMap, outputDef.TableFormat, format)
            return
        }
    }

    util.PrintPrettyJson(body)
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
