# CreateRetryTranscodeTask



- Service: MPC (MPC)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/transcodings/task`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --create_time
    optional    string    body    -
  --end_time
    optional    string    body    -
  --task_id
    optional    string    body    -
  --task_type
    optional    string    body    -
  --tenant_id
    optional    string    body    -
  --use_new_backend
    optional    boolean    body    -
```

## Examples

1. Run `hcloud MPC CreateRetryTranscodeTask --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud MPC CreateRetryTranscodeTask --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "create_time": "value",
    "end_time": "value",
    "task_id": "value",
    "task_type": "value",
    "tenant_id": "value",
    "use_new_backend": true
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud MPC CreateRetryTranscodeTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Error response example (HTTP 403)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
