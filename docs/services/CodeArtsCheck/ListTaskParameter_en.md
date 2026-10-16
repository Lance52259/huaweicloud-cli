# ListTaskParameter

Task Configuration Check Parameters

- Service: CodeArtsCheck (CodeArtsCheck)
- API Version: v2
- Request: `POST /v2/{{project_id}}/tasks/{{task_id}}/config-parameters`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --task_id
    required    string    path    Task ID
  --check_id
    required    integer    body    Check Tool ID
  --language
    required    string    body    Rule Set Language
  --ruleset_id
    required    string    body    Rule Set ID
  --status
    required    string    body    off: disabled; on: enabled
  --task_check_settings.[N].cfg_key
    required    string    body    Check the key value corresponding to the parameter.
  --task_check_settings.[N].status
    required    string    body    Parameter Status
  --task_check_settings.[N].cfg_value
    optional    string    body    Checking Parameter Values
```

## Examples

1. Run `hcloud CodeArtsCheck ListTaskParameter --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsCheck ListTaskParameter --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "check_id": 1,
    "language": "value",
    "ruleset_id": "value",
    "status": "value",
    "task_check_settings": [
      {
        "cfg_key": "value",
        "cfg_value": "value",
        "status": "value"
      }
    ]
  },
  "path": {
    "project_id": "value",
    "task_id": "value"
  }
}
```

```bash
hcloud CodeArtsCheck ListTaskParameter --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Error response example (HTTP 400)

```json
{
  "error_code": "CC.00000000",
  "error_msg": "The network is busy. Please try again later."
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "CC.00000003",
  "error_msg": "The authentication information has expired."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
