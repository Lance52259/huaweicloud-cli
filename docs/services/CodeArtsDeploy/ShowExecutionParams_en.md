# ShowExecutionParams

Querying execution parameters of a deployment record.

- Service: CodeArtsDeploy (CodeArtsDeploy)
- API Version: v2
- Request: `GET /v2/history/tasks/{{task_id}}/params`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --task_id
    required    string    path    Task ID
  --record_id
    optional    string    query    Execution record ID
```

## Examples

```bash
hcloud CodeArtsDeploy ShowExecutionParams --cli-profile=profileName --task_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  [N].name
    string    Parameter name
  [N].type
    string    Parameter type
  [N].value
    string    Parameter value
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "name": "service_port",
    "type": "text",
    "value": 8080
  }
]
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
