# ListTaskParameter

Task Configuration Check Parameters

- Service: CodeArtsCheck (CodeArtsCheck)
- API Version: v2
- Request: `POST /v2/{{project_id}}/tasks/{{task_id}}/config-parameters`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsCheck ListTaskParameter --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsCheck ListTaskParameter --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "check_id": 11,
    "language": "csharp",
    "ruleset_id": "b113b9bee57545738bee86ec69f337a6",
    "status": "on",
    "task_check_settings": [
      {
        "cfg_key": "csharpCompileTool",
        "cfg_value": "msbuild",
        "status": true
      }
    ]
  },
  "path": {
    "project_id": "value",
    "task_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsCheck ListTaskParameter --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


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
