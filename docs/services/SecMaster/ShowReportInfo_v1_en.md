# ShowReportInfo

This API is used to obtain report details.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `GET /v1/{{project_id}}/workspaces/{{workspace_id}}/sa/reports/{{report_id}}`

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
```

## Examples

```bash
hcloud SecMaster ShowReportInfo/v1 --cli-profile=profileName --project_id=value --report_id=value --workspace_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Report ID.
  report_name
    string    Report name.
  report_period
    string    Report period. The options are **weekly**, **daily**, **annual**, and **monthly**.
  report_range.start
    string    Start time.
  report_range.end
    string    End time.
  language
    string    Language.
  notification_task
    string    Notification task ID.
  layout_id
    string    Layout ID.
  status
    string    Report status. **enable** or **disable**.
  is_generated
    boolean    Whether the report has been generated.
  report_rule_infos.[N].id
    string    Report sending rule ID.
  report_rule_infos.[N].project_id
    string    User ID.
  report_rule_infos.[N].workspace_id
    string    Workspace ID.
  report_rule_infos.[N].cycle
    string    Data period.
  report_rule_infos.[N].rule
    string    Cron expression.
  report_rule_infos.[N].start_time
    string    Start time of the report data period.
  report_rule_infos.[N].end_time
    string    End time of the report data period.
  report_rule_infos.[N].email_title
    string    Email subject.
  report_rule_infos.[N].email_to
    string    Recipient email address.
  report_rule_infos.[N].email_content
    string    Email content.
  report_rule_infos.[N].report_file_type
    string    Report type. Image, PDF, and HTML are supported.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
  "language": "zh-cn",
  "layout_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
  "notification_task": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
  "report_name": "test",
  "report_period": "daily",
  "report_rule_infos": [],
  "status": "enable"
}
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
