# UpdateReport

This API is used to update a security report.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/workspaces/{{workspace_id}}/sa/reports/{{report_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud SecMaster UpdateReport/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster UpdateReport/v1 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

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
    "report_id": "value",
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
    "status": "value",
    "subject": "value",
    "timezone": "value",
    "title": "value",
    "to": "value"
  },
  "path": {
    "project_id": "value",
    "report_id": "value",
    "workspace_id": "value"
  }
}
```

```bash
hcloud SecMaster UpdateReport/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
