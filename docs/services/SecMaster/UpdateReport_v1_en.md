# UpdateReport

This API is used to update a security report.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/workspaces/{{workspace_id}}/sa/reports/{{report_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --report_id
    required    string    path    Report ID.
  --workspace_id
    required    string    path    **Definition**
    Workspace ID.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --binding_wizard
    required    string    body    Report content.
  --report_name
    required    string    body    Report name.
  --cc
    optional    string    body    Cc recipient.
  --content
    optional    string    body    Email content.
  --frequency
    optional    string    body    Report sending frequency. The options are **daily**, **monthly**, and **weekly**.
  --language
    optional    string    body    Language.
  --layout_id
    optional    string    body    Layout ID.
  --notification_task
    optional    string    body    Notification task ID.
  --report_file_type
    optional    string    body    Report type. Image, PDF, and HTML are supported.
  --report_id
    optional    string    body    Report ID.
  --report_period
    optional    string    body    Report period. The options are **weekly**, **daily**, **annual**, and **monthly**.
  --report_range.end
    optional    string    body    End time.
  --report_range.start
    optional    string    body    Start time.
  --report_rule_infos.[N].end_time.day
    optional    integer    body    Date of the report statistical period. **-1**: the previous day; **0**: the current day.
  --report_rule_infos.[N].end_time.month
    optional    integer    body    Date of the report statistical period. **-1**: the previous month; **0**: the current month.
  --report_rule_infos.[N].end_time.time
    optional    string    body    End time of the report statistical period. The time is in the format of hour:minute:second.
  --report_rule_infos.[N].end_time.week
    optional    integer    body    Date of the report statistical period. **-1**: the previous week; **0**: the current week.
  --report_rule_infos.[N].rule
    optional    string    body    Cron expression of the report sending task.
  --report_rule_infos.[N].rule_end
    optional    string    body    End time for starting the report sending task.
  --report_rule_infos.[N].start_time.day
    optional    integer    body    Date of the report statistical period. **-1**: the previous day; **0**: the current day.
  --report_rule_infos.[N].start_time.month
    optional    integer    body    Date of the report statistical period. **-1**: the previous month; **0**: the current month.
  --report_rule_infos.[N].start_time.time
    optional    string    body    Start time of the report statistical period. The time is in the format of hour:minute:second.
  --report_rule_infos.[N].start_time.week
    optional    integer    body    Date of the report statistical period. **-1**: the previous week; **0**: the current week.
  --status
    optional    string    body    Report status. **enable**; **disable**.
  --subject
    optional    string    body    Remarks.
  --timezone
    optional    string    body    Information.
  --title
    optional    string    body    Email subject.
  --to
    optional    string    body    Recipient.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SecMaster UpdateReport/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster UpdateReport/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "binding_wizard": "{\"binding_buttons\":[],\"boa_version\":\"v4\",\"create_time\":\"2025-08-11T16:27:11Z+0800\",\"creator_id\":\"\",\"creator_name\":\"\",\"description\":\"\",\"en_description\":\"\",\"en_name\":\"\",\"env_params\":{\"is_broadcast\":false,\"params_list\":[]},\"id\":\"24c09d64-8760-46bc-a888-fb496ae5641c\",\"is_binding\":false,\"is_default\":null,\"modifier_id\":\"b40b54b1f27a4224aa0c95ede5b5a46a\",\"modifier_name\":\"l00644738\",\"name\":\"baogao\",\"project_id\":\"15645222e8744afa985c93dab6341da6\",\"update_time\":\"2025-08-11T16:27:33Z+0800\",\"version\":\"25.8.0\",\"wizard_bg_setting\":{\"bgWidth\":2560,\"bgHeight\":1440,\"bgColor\":\"#ffffff\",\"bgImg\":\"\",\"bgPositionX\":\"center\",\"bgPositionY\":\"center\",\"bgPosition\":\"center center\",\"bgRepeat\":\"no-repeat\",\"bgSize\":\"cover\",\"overflow\":\"visible\",\"screenStretch\":\"origin\",\"useFlex\":false,\"padding\":{\"useAll\":true,\"all\":0,\"top\":0,\"left\":0,\"bottom\":0,\"right\":0}},\"wizard_json\":\"[{\\\"id\\\":\\\"\\\",\\\"elementId\\\":\\\"boa-element-table-uuid1754900847297\\\",\\\"elementType\\\":\\\"table\\\",\\\"elementName\\\":\\\"excel\\\",\\\"elementFixed\\\":false,\\\"elementStyle\\\":{\\\"size\\\":{\\\"width\\\":758,\\\"height\\\":240},\\\"position\\\":{\\\"x\\\":70,\\\"y\\\":73},\\\"overflow\\\":\\\"auto\\\",\\\"carousel\\\":{\\\"isSupportedCarousel\\\":false,\\\"timeBreak\\\":3},\\\"showPageMark\\\":false,\\\"headerColor\\\":\\\"default\\\",\\\"splitColor\\\":\\\"default\\\",\\\"oddColor\\\":\\\"default\\\",\\\"evenColor\\\":\\\"default\\\",\\\"fontColor\\\":\\\"default\\\",\\\"bodyColor\\\":\\\"default\\\",\\\"listViewInfo\\\":{\\\"id\\\":\\\"boa-grid-kit-init-id\\\",\\\"rowsDataUniqueKey\\\":\\\"id\\\",\\\"isSupportedPagination\\\":true,\\\"isSupportedTree\\\":false,\\\"pageSize\\\":{\\\"options\\\":[5,10,20,50,100],\\\"size\\\":5},\\\"pagination\\\":{\\\"total\\\":3,\\\"currentPage\\\":1,\\\"isBackendPagination\\\":true,\\\"isHideTotalNumber\\\":false,\\\"isHideLastPage\\\":false},\\\"isSupportedSearch\\\":false,\\\"isSupportedRefresh\\\":false,\\\"isSupportedPreference\\\":false,\\\"exportType\\\":null,\\\"rowSelection\\\":null},\\\"mode\\\":\\\"normal\\\"},\\\"elementData\\\":{\\\"dataGetter\\\":{\\\"eventEmit\\\":false,\\\"path\\\":\\\"\\\",\\\"type\\\":\\\"mock\\\",\\\"config\\\":{\\\"mock\\\":[{\\\"result\\\":{\\\"datarows\\\":[[\\\"col1data1\\\",\\\"col2data1\\\",\\\"col3data1\\\"],[\\\"col1data2\\\",\\\"col2data2\\\",\\\"col3data2\\\"],[\\\"col1data3\\\",\\\"col2data3\\\",\\\"col3data3\\\"]],\\\"labels\\\":[\\\"data_1\\\",\\\"data_2\\\",\\\"data_3\\\"]},\\\"status\\\":\\\"SUCCESS\\\"}]},\\\"autoUpdate\\\":false,\\\"updateInterval\\\":60000},\\\"dataTransformer\\\":{\\\"func\\\":\\\"/**\\\\n* @param sourceData\\\\n*/\\\\nfunction converter(sourceData) {\\\\n    return sourceData;\\\\n}\\\",\\\"isOverride\\\":false},\\\"dataMapper\\\":{\\\"colDefs\\\":[{\\\"headerName\\\":\\\"col1\\\",\\\"field\\\":\\\"data_1\\\",\\\"isEditable\\\":false,\\\"isCopyable\\\":false,\\\"sortable\\\":false},{\\\"headerName\\\":\\\"col2\\\",\\\"field\\\":\\\"data_2\\\",\\\"isEditable\\\":false,\\\"isCopyable\\\":false,\\\"sortable\\\":false},{\\\"headerName\\\":\\\"col3\\\",\\\"field\\\":\\\"data_3\\\",\\\"isEditable\\\":false,\\\"isCopyable\\\":false,\\\"sortable\\\":false}]}},\\\"elementInteract\\\":{\\\"beLinkaged\\\":{\\\"conditions\\\":[],\\\"finalConditon\\\":\\\"\\\",\\\"linkWay\\\":\\\"show\\\"},\\\"linkageOther\\\":{},\\\"jumpConfig\\\":{\\\"show\\\":false,\\\"jumpTarget\\\":\\\"\\\",\\\"jumpWay\\\":\\\"route\\\",\\\"params\\\":[],\\\"buttonName\\\":\\\"test\\\"}},\\\"displayShow\\\":true}]\",\"workspace_id\":\"8b0dd7e1-9601-44fa-a3ab-ab57df08c47a\"}",
    "cc": "xx@xxx.com",
    "content": "content",
    "frequency": "daily",
    "language": "zh-CN",
    "layout_id": "aa7b6b904d794e228e6b65b19af4bcbd",
    "notification_task": "b6940c3beee4413381be3f257ab6fb2d",
    "report_file_type": "pdf",
    "report_id": "aa7b6b904d794e228e6b65b19af4bcbd",
    "report_name": "report",
    "report_period": "weekly",
    "report_range": {
      "end": "1662900406296",
      "start": "1662900406296"
    },
    "report_rule_infos": [
      {
        "end_time": {
          "day": -1,
          "month": -1,
          "time": "23:59:59",
          "week": -1
        },
        "rule": "59 59 23 1/1 * ?",
        "rule_end": "23:59:59",
        "start_time": {
          "day": -1,
          "month": -1,
          "time": "23:59:59",
          "week": -1
        }
      }
    ],
    "status": "enable",
    "subject": "sunject",
    "timezone": "Asia/Shanghai",
    "title": "tittle",
    "to": "xx@xxx.com"
  },
  "path": {
    "project_id": "value",
    "report_id": "value",
    "workspace_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SecMaster UpdateReport/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  
    string    Response Example
```

## Output Examples

### Successful response example (HTTP 200)

```json
"success"
```
### Error response example (HTTP 400)

```json
{
  "code": "SecMaster.20040001",
  "message": "Parameter error."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
