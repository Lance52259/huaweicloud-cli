# CreateReport

This API is used to create a security report.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `POST /v1/{{project_id}}/workspaces/{{workspace_id}}/sa/reports`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --Region
    required    string    header    Region ID.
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
  --language
    required    string    body    Language.
  --layout_id
    required    string    body    Layout ID.
  --report_name
    required    string    body    Report name.
  --report_period
    required    string    body    Report period. The options are **weekly**, **daily**, **annual**, and **monthly**.
  --report_range.end
    required    string    body    End time.
  --report_range.start
    required    string    body    Start time.
  --cc
    optional    string    body    CC recipient email address.
  --content
    optional    string    body    Email content.
  --frequency
    optional    string    body    Report sending frequency. The options are **daily**, **monthly**, and **weekly**.
  --notification_task
    optional    string    body    Notification task ID.
  --report_file_type
    optional    string    body    Report type. Image, PDF, and HTML are supported.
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
  --timezone
    optional    string    body    Information.
  --title
    optional    string    body    Email subject.
  --to
    optional    string    body    Recipient email address.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SecMaster CreateReport/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster CreateReport/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "binding_wizard": "value",
    "cc": "value",
    "content": "value",
    "frequency": "value",
    "language": "value",
    "layout_id": "value",
    "notification_task": "value",
    "report_file_type": "value",
    "report_name": "value",
    "report_period": "value",
    "report_range": {
      "end": "value",
      "start": "value"
    },
    "report_rule_infos": [
      {
        "end_time": {
          "day": 1,
          "month": 1,
          "time": "value",
          "week": 1
        },
        "rule": "value",
        "rule_end": "value",
        "start_time": {
          "day": 1,
          "month": 1,
          "time": "value",
          "week": 1
        }
      }
    ],
    "timezone": "value",
    "title": "value",
    "to": "value"
  },
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SecMaster CreateReport/v1 --cli-profile=profileName --cli-jsonInput=request.json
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
