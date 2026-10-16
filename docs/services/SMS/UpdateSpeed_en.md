# UpdateSpeed

This API is used to set migration rate limiting rules for a migration task.

- Service: SMS (SMS)
- API Version: v3
- Request: `POST /v3/tasks/{{task_id}}/speed-limit`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --task_id
    required    string    path    The migration task ID.
  --speed_limit.[N].end
    required    string    body    The end time of a period. The format is XX:XX.
  --speed_limit.[N].start
    required    string    body    The start time of a period. The format is XX:XX.
  --speed_limit.[N].over_speed_threshold
    optional    number    body    The overspeed threshold for stopping migration. This is a protection measure. If the migration speed exceeds the threshold, the task is stopped. It is used to control the consumption of resources (especially network bandwidth) during the migration to ensure that the overall system performance is not affected by a single migration task. The unit is percentage.
  --speed_limit.[N].speed
    optional    integer    body    The migration rate limit for the specified period of time. The value is an integer ranging from 0 to 1,000. The unit is Mbit/s.
```

## Examples

1. Run `hcloud SMS UpdateSpeed --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SMS UpdateSpeed --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "speed_limit": [
      {
        "end": "value",
        "over_speed_threshold": 1,
        "speed": 1,
        "start": "value"
      }
    ]
  },
  "path": {
    "task_id": "value"
  }
}
```

```bash
hcloud SMS UpdateSpeed --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  
    string    Setting migration rate limiting rules for a migration task succeeded.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{}
```
### Error response example (HTTP 403)

```json
{
  "details": [
    {
      "error_code": "SMS.9004",
      "error_msg": "You do not have permission to perform action XXX on resource XXX."
    }
  ],
  "encoded_authorization_message": "XXXXXX",
  "error_code": "SMS.9004",
  "error_msg": "The current account does not have the permission to execute policy. You do not have permission to perform action XXX on resource XXX.",
  "error_param": [
    "You do not have permission to perform action XXX on resource XXX."
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
