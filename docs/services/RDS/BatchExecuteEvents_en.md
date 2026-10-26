# BatchExecuteEvents

events for operating EG Event Center notifications

- Service: RDS (RDS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/schedule-events`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    **Description**：
    
    language type.
    
    **Limitations**：
    
    None.
    
    **Range**：
    
    - en-us
    - zh-cn
    **Default**：
    
    en-us。
  --event_instances.[N].event_id
    required    string    body    **Description**：
    
    Event ID.
    
    **Limitations**：
    
    None.
  --event_instances.[N].instance_id
    required    string    body    **Description**：
    
    Instance ID.
    
    **Limitations**：
    
    None.
  --operation_type
    required    string    body    **Description**：
    
    Event operation type: cancel | execute | reservation.
    
    **Limitations**：
    
    None.
  --event_schedule_window.end_time
    optional    string    body    **Description**：
    
    End time of the plan execution window.
    
    **Limitations**：
    
    None.
  --event_schedule_window.planned_day
    optional    string    body    **Description**：
    
    Planned execution date: yyyy-MM-dd.
    
    **Limitations**：
    
    None.
  --event_schedule_window.start_time
    optional    string    body    **Description**：
    
    Start time of the plan execution window.
    
    **Limitations**：
    
    None.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RDS BatchExecuteEvents --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS BatchExecuteEvents --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "event_instances": [
      {
        "event_id": "value",
        "instance_id": "value"
      }
    ],
    "event_schedule_window": {
      "end_time": "value",
      "planned_day": "value",
      "start_time": "value"
    },
    "operation_type": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud RDS BatchExecuteEvents --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  results
    array    **Description**：
    
    Event operation response result.
    
    **Limitations**：
    
    None.
  results.error_code
    string    **Description**：
    
    Error Code.
    
    **Limitations**：
    
    None.
  results.error_msg
    string    **Description**：
    
    Error Message.
    
    **Limitations**：
    
    None.
  results.id
    string    **Description**：
    
    Event ID.
    
    **Limitations**：
    
    None.
  results.instance_id
    string    **Description**：
    
    Instance ID.
    
    **Limitations**：
    
    None.
  results.job_id
    string    **Description**：
    
    Task ID.
    
    **Limitations**：
    
    None.
  results.success
    boolean    **Description**：
    
    Success: true|false.
    
    **Limitations**：
    
    None.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "results": [
    {
      "error_code": "string",
      "error_msg": "string",
      "id": "string",
      "instance_id": "string",
      "job_id": "string",
      "success": true
    }
  ]
}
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
