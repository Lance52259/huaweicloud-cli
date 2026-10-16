# UpdateConsistencyResult

This API is called by the Agent to upload the consistency verification results of a task.

- Service: SMS (SMS)
- API Version: v3
- Request: `POST /v3/tasks/{{task_id}}/consistency-result`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --task_id
    required    string    path    Task ID.
  --consistency_result.[N].dir_check
    optional    string    body    The directory verified.
  --consistency_result.[N].num_different_files
    optional    integer    body    The number of inconsistent files.
  --consistency_result.[N].num_target_miss_files
    optional    integer    body    The number of files missing at the target.
  --consistency_result.[N].num_target_more_files
    optional    integer    body    The number of files redundant at the target.
  --consistency_result.[N].num_total_files
    optional    integer    body    The total number of files verified.
```

## Examples

1. Run `hcloud SMS UpdateConsistencyResult --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SMS UpdateConsistencyResult --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "consistency_result": [
      {
        "dir_check": "value",
        "num_different_files": 1,
        "num_target_miss_files": 1,
        "num_target_more_files": 1,
        "num_total_files": 1
      }
    ]
  },
  "path": {
    "task_id": "value"
  }
}
```

```bash
hcloud SMS UpdateConsistencyResult --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  
    string    The consistency verification results were updated.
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
