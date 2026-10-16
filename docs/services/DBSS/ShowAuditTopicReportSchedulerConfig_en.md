# ShowAuditTopicReportSchedulerConfig

Obtaining the Scheduled Task Configuration Information of a Report (Topic Mode)

- Service: DBSS (DBSS)
- API Version: v1
- Request: `GET /v2/{{project_id}}/audit/{{instance_id}}/reports/tasks/{{id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --id
    required    string    path    **Definition**:
    Template ID. You can obtain the value by obtaining the report template interface ID.
    ** Restrictions**:
    N/A
    **Range**:
    The value is subject to the value of the interface for obtaining the report template. The value contains 16 to 64 characters.
    ** Default value**:
    N/A
  --instance_id
    required    string    path    **Definition**:
    Instance ID. The value can be obtained from the ID field of the API for querying the instance list.
    ** Restrictions**:
    N/A
    **Range**:
    The value is subject to the value of the API for querying the instance list. The value contains 32 to 64 characters.
    ** Default value**:
    N/A
```

## Examples

```bash
hcloud DBSS ShowAuditTopicReportSchedulerConfig --cli-profile=profileName --project_id=value --id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  scheduler.db_ids
    string    Database ID.
  scheduler.format
    string    File type.
  scheduler.frequency
    string    Period. The options are as follows:
    - AUDIT_REPORT_DAY: day
    - AUDIT_REPORT_WEEK: week
    - AUDIT_REPORT_MONTH: month
    - AUDIT_REPORT_YEAR: year
    - AUDIT_REPORT_REAL_TIME: real-time
  scheduler.id
    string    Report template ID.
  scheduler.mode
    string    Scheduling mode.
  scheduler.notice
    string    Whether to send notifications.
    - **OFF**: no
    - **ON**: yes
  scheduler.start_time
    string    Start time
  scheduler.status
    string    Template status. The options are as follows:
    - ON: enabled
    - OFF: disabled
  scheduler.topic_urn
    string    Topic URN
  smn_effective
    boolean    Specifies whether subscription is supported. The options are as follows:
    - **true**: Yes
    - **false**: No
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "scheduler": null,
  "smn_effective": true
}
```
### Error response example (HTTP 400)

```json
{
  "details": [
    {
      "error_code": "DBSS.00112233",
      "error_msg": "DBSS.00112233"
    }
  ],
  "encoded_authorization_message": "DBSS.00112233",
  "error_code": "DBSS.10020100",
  "error_msg": "DBSS.00112233"
}
```
### Error response example (HTTP 401)

```json
{
  "details": [
    {
      "error_code": "DBSS.00112233",
      "error_msg": "DBSS.00112233"
    }
  ],
  "encoded_authorization_message": "DBSS.00112233",
  "error_code": "DBSS.10020100",
  "error_msg": "DBSS.00112233"
}
```
### Error response example (HTTP 403)

```json
{
  "details": [
    {
      "error_code": "DBSS.00112233",
      "error_msg": "DBSS.00112233"
    }
  ],
  "encoded_authorization_message": "DBSS.00112233",
  "error_code": "DBSS.10020100",
  "error_msg": "DBSS.00112233"
}
```
### Error response example (HTTP 500)

```json
{
  "details": [
    {
      "error_code": "DBSS.00112233",
      "error_msg": "DBSS.00112233"
    }
  ],
  "encoded_authorization_message": "DBSS.00112233",
  "error_code": "DBSS.10020100",
  "error_msg": "DBSS.00112233"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
