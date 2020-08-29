package cli

import (
    "fmt"
    "hwcloudcli/config"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "strings"
)

/*
   --output support:
   json : Pretty encode JSON
   table:  table format, support column param, --output-cols="Name,CreationDate,Location"  --output-rows="ListAllMyBucketsResult.Buckets.Bucket"
   csv : similar with table, with comma(,)
   value: similar with table, but just one column and no title.  --output="value(projectId)")
   value is very useful for bash script
*/
func processOutput(body string, format string, apiDef *meta.ApiDefinition) {

    if len(body) == 0 {
        return
    }

    switch {
    case format == config.JsonFormat:
        jsonOutput(body, apiDef.Output)
    case strings.HasPrefix(format, config.TableFormat), strings.HasPrefix(format, "csv"), strings.HasPrefix(format, "value"):
        util.TableOutput(body, apiDef.Output, format)
    case format == config.RawFormat:
        fallthrough
    default:
        util.PrintPrettyJson(body)
    }
}

func jsonOutput(body string, outputDef *util.OutputDefinition) {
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
