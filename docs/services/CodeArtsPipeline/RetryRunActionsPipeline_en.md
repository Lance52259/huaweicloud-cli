# RetryRunActionsPipeline

This API is used to retry running a GitCode pipeline.

- Service: CodeArtsPipeline (CodeArtsPipeline)
- API Version: v2
- Request: `POST /v6/{{domain_id}}/api/pac/pipelines/actions/rerun`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --domain_id
    required    string    path    **Definition:**
    Tenant ID.
    **Constraints**:
    N/A
    **Value range**:
    The value consists of 32 characters, including digits and letters.
    **Default value**:
    N/A
  --access_token
    optional    string    body    **Definition:**
    Authentication token.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --pipeline_id
    optional    string    body    **Definition**:
    Pipeline ID. Obtain the ID by calling the API for [querying pipelines](ListPipelines.xml). **pipelines.pipelineId** indicates the pipeline ID.
    **Constraints**:
    N/A
    **Value range**:
    The value consists of 32 characters, including only digits and letters.
    **Default value**:
    N/A
  --pipeline_run_id
    optional    string    body    **Definition**:
    Pipeline run ID. The return value of the API for [running a pipeline](RunPipeline.xml) is the pipeline run ID.
    **Constraints**:
    N/A
    **Value range**:
    The value consists of 32 characters, including only digits and letters.
    **Default value**:
    N/A
```

## Examples

1. Run `hcloud CodeArtsPipeline RetryRunActionsPipeline --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsPipeline RetryRunActionsPipeline --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "access_token": "value",
    "pipeline_id": "value",
    "pipeline_run_id": "value"
  },
  "path": {
    "domain_id": "value"
  }
}
```

```bash
hcloud CodeArtsPipeline RetryRunActionsPipeline --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  error_code
    string    -
  error_msg
    string    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
