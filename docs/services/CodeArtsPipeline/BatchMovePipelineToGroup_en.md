# BatchMovePipelineToGroup

Batch Move Pipeline To Group

- Service: CodeArtsPipeline (CodeArtsPipeline)
- API Version: v2
- Request: `POST /v5/{{project_id}}/api/pipeline-group/pipeline/move`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --group_id
    required    string    body    **Definition:**
    Group ID.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --pipelines.[N].pipeline_id
    required    string    body    **Definition**:
    Pipeline ID. Obtain the ID by calling the API for [querying pipelines](ListPipelines.xml). **pipelines.pipelineId** indicates the pipeline ID.
    **Constraints**:
    N/A
    **Value range**:
    The value consists of 32 characters, including only digits and letters.
    **Default value**:
    N/A
  --pipelines.[N].pipeline_name
    required    string    body    **Definition:**
    Pipeline name.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
```

## Examples

```bash
hcloud CodeArtsPipeline BatchMovePipelineToGroup --cli-profile=profileName --project_id=value --group_id=value --pipelines.[N].pipeline_id=value --pipelines.[N].pipeline_name=value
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
    "code": "success",
    "pipeline_id": "1ae88404911a4513bcdf8158ab6a0416",
    "pipeline_name": "sdfgsdfgdfsg345345"
  },
  {
    "code": "success",
    "pipeline_id": "b99de7c698264251ac1fc3c053dc2b34",
    "pipeline_name": "32131233131025122241"
  }
]
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
