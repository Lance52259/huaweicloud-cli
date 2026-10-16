# ExportConsistencyResults

This API is used to export consistency verification results in batches.

- Service: SMS (SMS)
- API Version: v3
- Request: `POST /v3/tasks/consistency-results/export`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Language
    optional    string    header    The preferred language. Select English.
  --task_info.[N].source_id
    optional    string    body    The source server ID.
  --task_info.[N].source_name
    optional    string    body    The source server name.
  --task_info.[N].task_id
    optional    string    body    The task ID.
```

## Examples

1. Run `hcloud SMS ExportConsistencyResults --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SMS ExportConsistencyResults --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "task_info": [
      {
        "source_id": "value",
        "source_name": "value",
        "task_id": "value"
      }
    ]
  }
}
```

```bash
hcloud SMS ExportConsistencyResults --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  
        OK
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
