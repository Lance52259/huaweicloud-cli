# ChangeFullDeadLockSwitch

Enable or disable comprehensive deadlock monitoring

- Service: DAS (DAS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/set-fulldeadlock-switch`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language preference
  --instance_id
    required    string    path    Instance ID
  --engine_type
    required    string    body    Engine type
  --switch_on
    required    boolean    body    Switch status
```

## Examples

1. Run `hcloud DAS ChangeFullDeadLockSwitch --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS ChangeFullDeadLockSwitch --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "engine_type": "value",
    "switch_on": true
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DAS ChangeFullDeadLockSwitch --cli-profile=profileName --cli-jsonInput=request.json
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
  "status": 1,
  "success": true
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
