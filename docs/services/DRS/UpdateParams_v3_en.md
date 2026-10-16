# UpdateParams

This API is to modify database parameters.

- Service: DRS (DRS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/jobs/{{job_id}}/params`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type.
  --job_id
    required    string    path    Task ID.
  --group
    required    string    body    Category.
  --params.[N].key
    required    string    body    Database parameter name.
  --params.[N].target_value
    required    string    body    Parameter value of the destination database.
```

## Examples

1. Run `hcloud DRS UpdateParams/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DRS UpdateParams/v3 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "group": "value",
    "params": [
      {
        "key": "value",
        "target_value": "value"
      }
    ]
  },
  "path": {
    "job_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DRS UpdateParams/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 202) fields:

```text
  success
    boolean    Whether the parameters are modified.
  should_restart
    string    Whether to restart.
  error_code
    string    Error code.
  error_msg
    string    Error message.
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "should_restart": "false",
  "success": true
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
