# TransferAlarmToIncident

Transfer Alarm To Incident.

- Service: COC (COC)
- API Version: v1
- Request: `POST /v1/alarm-mgmt/alarms-linked-incident`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --alarm_ids
    required    string    body    alarm id
  --current_cloud_service_id
    required    string    body    current cloud service id
  --description
    required    string    body    description
  --is_service_interrupt
    required    boolean    body    service_interrupt
  --level_id
    required    string    body    level
  --mtm_type
    required    string    body    type
  --title
    required    string    body    title
  --assignee
    optional    string    body    assignee
  --assignee_role
    optional    string    body    assignee role
  --assignee_scene
    optional    string    body    assignee scene
  --attachment
    optional    string    body    attachment
  --enterprise_project_id
    optional    string    body    enterprise project id
  --is_change_event
    optional    boolean    body    change_event
  --mtm_region
    optional    string    body    region
  --source_id
    optional    string    body    source id
```

## Examples

1. Run `hcloud COC TransferAlarmToIncident --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud COC TransferAlarmToIncident --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "alarm_ids": "value",
    "assignee": "value",
    "assignee_role": "value",
    "assignee_scene": "value",
    "attachment": "value",
    "current_cloud_service_id": "value",
    "description": "value",
    "enterprise_project_id": "value",
    "is_change_event": true,
    "is_service_interrupt": true,
    "level_id": "value",
    "mtm_region": "value",
    "mtm_type": "value",
    "source_id": "value",
    "title": "value"
  }
}
```

```bash
hcloud COC TransferAlarmToIncident --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  data.[N]
    array<string>    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
