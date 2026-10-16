# BatchShowPipelinesStatus

Obtaining Pipeline Status and Phase Information in Batches

- Service: CodeArtsPipeline (CodeArtsPipeline)
- API Version: v2
- Request: `GET /v3/pipelines/status`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --pipeline_ids
    required    string    query    ID of the pipeline whose status is to be obtained, separated by commas (,).
```

## Examples

```bash
hcloud CodeArtsPipeline BatchShowPipelinesStatus --cli-profile=profileName --pipeline_ids=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "build_id": "25",
    "detail_url": "https://xxxxx",
    "end_time": "2022-09-09 00:00:24",
    "executor": "devcloud_devcloud_h00485561_01",
    "modify_url": "https://xxxxxx",
    "pipeline_id": "92a65e2337174fabbdbccda97ab7ffad",
    "pipeline_name": "PipelineSvc test",
    "result": "error",
    "stages": [
      {
        "display_name": "Source",
        "dsl_method": "initial",
        "name": "initial",
        "order": 1,
        "parameters": null,
        "result": "success",
        "status": "completed"
      },
      {
        "display_name": "Build",
        "dsl_method": "build",
        "name": "state_3",
        "order": 2,
        "parameters": null,
        "result": "success",
        "status": "completed"
      }
    ],
    "start_time": "2022-09-09 00:00:00",
    "status": "completed"
  }
]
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
