# TransferAlarmToIncident

Transfer Alarm To Incident.

- Service: COC (COC)
- API Version: v1
- Request: `POST /v1/alarm-mgmt/alarms-linked-incident`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud COC TransferAlarmToIncident --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud COC TransferAlarmToIncident --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "alarm_ids": "string",
    "assignee": "string",
    "assignee_role": "string",
    "assignee_scene": "string",
    "attachment": "string",
    "current_cloud_service_id": "string",
    "description": "string",
    "enterprise_project_id": "string",
    "is_change_event": true,
    "is_service_interrupt": true,
    "level_id": "string",
    "mtm_region": "string",
    "mtm_type": "string",
    "source_id": "string",
    "title": "string"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud COC TransferAlarmToIncident --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
