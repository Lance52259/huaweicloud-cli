# ShowConsistencyResult

This API is used to obtain the brief consistency verification results of a task.

- Service: SMS (SMS)
- API Version: v3
- Request: `GET /v3/tasks/{{task_id}}/consistency-result`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --task_id
    required    string    path    Task ID.
```

## Examples

```bash
hcloud SMS ShowConsistencyResult --cli-profile=profileName --task_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  result_list.[N]
    array<string>    The consistency verification results.
  task_id
    string    The task ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result_list": [
    {
      "check_result": "success",
      "consistency_result": [
        {
          "dir_check": "/root/sync",
          "num_different_files": 0,
          "num_target_miss_files": 0,
          "num_target_more_files": 0,
          "num_total_files": 1
        }
      ],
      "finished_time": 1736854315000
    }
  ],
  "task_id": "7861c7ab-06c0-4b23-a350-00e5ed361fbb"
}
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
