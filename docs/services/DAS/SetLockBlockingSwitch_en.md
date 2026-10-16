# SetLockBlockingSwitch

Set the lock blocking switch and retention hours. Only SQL Server DB instances are supported.

- Service: DAS (DAS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/lock-blocking/switch`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language
  --engine_type
    required    string    body    Engine type
  --instance_id
    required    string    body    Instance ID
  --switch_on
    required    boolean    body    Turn on or off
  --retention_hours
    optional    integer    body    Retention period in hours
```

## Examples

1. Run `hcloud DAS SetLockBlockingSwitch --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS SetLockBlockingSwitch --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "engine_type": "value",
    "instance_id": "value",
    "retention_hours": 1,
    "switch_on": true
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DAS SetLockBlockingSwitch --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  success
    boolean    Whether the operation was successful
  status
    integer    Status code, 1-success, 2-failure (no polling needed), 3-failure (polling required)
  error_msg
    string    Error message (only shown when status is 2)
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "error_msg": "string",
  "status": 1,
  "success": true
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
