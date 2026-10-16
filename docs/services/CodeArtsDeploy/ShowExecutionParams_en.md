# ShowExecutionParams

Querying execution parameters of a deployment record.

- Service: CodeArtsDeploy (CodeArtsDeploy)
- API Version: v2
- Request: `GET /v2/history/tasks/{{task_id}}/params`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
