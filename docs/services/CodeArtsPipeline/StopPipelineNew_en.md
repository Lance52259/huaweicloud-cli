# StopPipelineNew

Stopping a Pipeline

- Service: CodeArtsPipeline (CodeArtsPipeline)
- API Version: v2
- Request: `POST /v3/pipelines/{{pipeline_id}}/stop`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --pipeline_id
    required    string    path    Pipeline ID
  --build_id
    required    string    query    Pipeline Execution ID
```

## Examples

```bash
hcloud CodeArtsPipeline StopPipelineNew --cli-profile=profileName --pipeline_id=value --build_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  pipeline_id
    string    Pipeline ID.
  pipeline_name
    string    Pipeline name.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "pipeline_id": "8ea695be977c4556bde87f28bdcc33b3",
  "pipeline_name": "API test pipeline_80611"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DEVCP.00000001",
  "error_msg": "The format of message is error"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
