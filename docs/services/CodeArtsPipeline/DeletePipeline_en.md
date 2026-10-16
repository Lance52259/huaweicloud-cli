# DeletePipeline

Deleting a Pipeline

- Service: CodeArtsPipeline (CodeArtsPipeline)
- API Version: v2
- Request: `DELETE /v5/{{project_id}}/api/pipelines/{{pipeline_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --pipeline_id
    required    string    path    Pipeline ID
```

## Examples

```bash
hcloud CodeArtsPipeline DeletePipeline --cli-profile=profileName --project_id=value --pipeline_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  pipeline_id
    string    **Definition**:
    Pipeline ID. Obtain the ID by calling the API for [querying pipelines](ListPipelines.xml). **pipelines.pipelineId** indicates the pipeline ID.
    **Value range**:
    The value consists of 32 characters, including only digits and letters.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "pipeline_id": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
