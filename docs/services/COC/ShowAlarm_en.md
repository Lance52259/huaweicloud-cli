# ShowAlarm

Get alarm info by id.

- Service: COC (COC)
- API Version: v1
- Request: `GET /v1/alarm-mgmt/alarm/{{alarm_id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --alarm_id
    required    string    path    alarm id
```

## Examples

```bash
hcloud COC ShowAlarm --cli-profile=profileName --alarm_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  data.id
    string    unique identification
  data.name
    string    name
  data.importance
    string    urgent、major、minor、warn
  data.come_from
    string    data source
  data.come_from_en
    string    English name of data source
  data.transfer_rule
    string    Transfer rule id
  data.transfer_rule_name
    string    Transfer rule name
  data.app
    string    application
  data.status
    string    alarm status
  data.owner
    string    owner id
  data.owner_name
    string    owner name
  data.owner_alias
    string    owner alias
  data.converge_count
    integer    converge count
  data.associate_event_id
    string    associate event id
  data.domain_id
    string    domain id
  data.creator
    string    creator
  data.creator_name
    string    creator name
  data.create_time
    integer    creator time
  data.update_time
    integer    update time
  data.remarks
    string    remark
  data.region
    string    region
  data.task_type
    string    SCRIPT, RUNBOOK
  data.associated_task_type
    string    CUSTOMIZATION, COMMUNAL
  data.associated_task_id
    string    task id
  data.associated_task_name
    string    task name
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
