# ListReports

This API is used to obtain the report list.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `GET /v1/{{project_id}}/workspaces/{{workspace_id}}/sa/reports`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace_id
    required    string    path    **Definition**
    Workspace ID.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --report_period
    required    string    query    Report period.
  --status
    required    string    query    Status.
```

## Examples

```bash
hcloud SecMaster ListReports/v1 --cli-profile=profileName --project_id=value --workspace_id=value --report_period=value --status=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  [N].id
    string    Report ID.
  [N].report_name
    string    Report name.
  [N].report_period
    string    Report period. The options are **weekly**, **daily**, **annual**, and **monthly**.
  [N].report_range.start
    string    Start time.
  [N].report_range.end
    string    End time.
  [N].language
    string    Language.
  [N].notification_task
    string    Notification task ID.
  [N].layout_id
    string    Layout ID.
  [N].status
    string    Report status. **enable** or **disable**.
  [N].is_generated
    boolean    Whether the report has been generated.
  [N].report_rule_infos.[N].id
    string    Report sending rule ID.
  [N].report_rule_infos.[N].project_id
    string    User ID.
  [N].report_rule_infos.[N].workspace_id
    string    Workspace ID.
  [N].report_rule_infos.[N].cycle
    string    Data period.
  [N].report_rule_infos.[N].rule
    string    Cron expression.
  [N].report_rule_infos.[N].start_time
    string    Start time of the report data period.
  [N].report_rule_infos.[N].end_time
    string    End time of the report data period.
  [N].report_rule_infos.[N].email_title
    string    Email subject.
  [N].report_rule_infos.[N].email_to
    string    Recipient email address.
  [N].report_rule_infos.[N].email_content
    string    Email content.
  [N].report_rule_infos.[N].report_file_type
    string    Report type. Image, PDF, and HTML are supported.
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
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
]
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
