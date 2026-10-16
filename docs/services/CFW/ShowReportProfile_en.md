# ShowReportProfile

This API is used to obtain a security report template.

- Service: CFW (CFW)
- API Version: v1
- Request: `GET /v1/{{project_id}}/report-profile/{{report_profile_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --report_profile_id
    required    string    path    **Definition**
    Security report template ID, which can be obtained by calling the API for [querying the security report template list]. The value is obtained from **data.records.profile_id** in the return value.
    **Constraints**
    N/A
    **Range**
    32-bit UUID.
    **Default Value**
    N/A
  --fw_instance_id
    required    string    query    **Definition**
    Firewall ID. It is a unique ID generated after a firewall instance is created. You can obtain the firewall ID by referring to [Obtaining a Firewall ID](cfw_02_0028.xml).
    **Constraints**
    N/A
    **Range**
    32-bit UUID.
    **Default Value**
    N/A
```

## Examples

```bash
hcloud CFW ShowReportProfile --cli-profile=profileName --project_id=value --report_profile_id=value --fw_instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  data.category
    string    **Definition**
    Report type.
    **Range**
    **daily**: daily report
    **weekly**: weekly report
    **custom**: custom report
  data.description
    string    **Definition**
    Description.
    **Range**
    N/A
  data.name
    string    **Definition**
    Template name.
    **Range**
    N/A
  data.send_period
    integer    **Definition**
    Sending time.
    **Range**
    N/A
  data.send_week_day
    integer    **Definition**
    Days in a week when data is sent.
    **Range**
    N/A
  data.statistic_period.end_time
    integer    **Definition**
    End time.
    **Constraints**
    N/A
    **Range**
    Milliseconds-level timestamp.
    **Default Value**
    N/A
  data.statistic_period.start_time
    integer    **Definition**
    End time.
    **Constraints**
    N/A
    **Range**
    Milliseconds-level timestamp.
    **Default Value**
    N/A
  data.status
    integer    **Definition**
    Enabling status.
    **Range**
    **0**: disabled; **1**: enabled
  data.topic_name
    string    **Definition**
    Notification topic name.
    **Range**
     N/A
  data.topic_urn
    string    **Definition**
    Notification topic URN.
    **Range**
     N/A
  data.subscription_type
    integer    **Definition**
    Notification method.
    **Range**
    **0**: SMN notification; **1**: no notification
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "category": "daily",
    "name": "test",
    "send_period": 16,
    "status": 1,
    "topic_name": "test",
    "topic_urn": "urn:smn:cn-north-4:eb7accd78ea845078275b2ad5280a109:test"
  }
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "CFW.00200003",
  "error_msg": "Parameter error."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
