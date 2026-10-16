# CreateQueuePlan

This API is used to create a scheduled CU change for a specified queue.

- Service: DLI (DLI)
- API Version: v1
- Request: `POST /v1/{{project_id}}/queues/{{queue_name}}/plans`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --queue_name
    required    string    path    Name of the queue for which you want to set a scheduled scaling plan. The name can contain only digits, letters, and underscores (_), but cannot contain only digits or start with an underscore (_).
  --plan_name
    required    string    body    Name of a CU change. The name can contain only digits, letters, and underscores (_), but cannot contain only digits or start with an underscore (_).
  --repeat_day.[N]
    required    array<string>    body    Repetition period of a scheduled CU change. You can select one or more days from Monday to Sunday, or do not select any day. If this parameter is not specified, the scheduled CU change will be executed at the time specified by start_hour: start_minute after the current time. Example: "repeat_day": ["MONDAY", "TUESDAY", "WEDNESDAY","SUNDAY"]
  --start_hour
    required    integer    body    Start hour of the scheduled CU change.
  --start_minute
    required    integer    body    Start minute of a scheduled CU change.
  --target_cu
    required    integer    body    Target value of the CU in the scheduled CU change.
  --activate
    optional    boolean    body    Whether the scheduled CU change is activated. The default value is true, indicating that the change is activated.
  --valid_date_begin
    optional    integer    body    Start time of the validity period (13-digit timestamp).
  --valid_date_end
    optional    integer    body    End time of the validity period (13-digit timestamp).
```

## Examples

1. Run `hcloud DLI CreateQueuePlan --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DLI CreateQueuePlan --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "activate": true,
    "plan_name": "value",
    "repeat_day": [
      {}
    ],
    "start_hour": 1,
    "start_minute": 1,
    "target_cu": 1,
    "valid_date_begin": 1,
    "valid_date_end": 1
  },
  "path": {
    "project_id": "value",
    "queue_name": "value"
  }
}
```

```bash
hcloud DLI CreateQueuePlan --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "is_success": true,
  "message": ""
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DLI.0999",
  "error_msg": "Queue plans create failed. The plan plan_A can not generate a scale plan, please check all time settings for the plan."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
