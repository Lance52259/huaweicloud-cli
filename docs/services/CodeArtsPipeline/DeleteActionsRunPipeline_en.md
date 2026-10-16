# DeleteActionsRunPipeline

This API is used to delete the running details of a GitCode pipeline.

- Service: CodeArtsPipeline (CodeArtsPipeline)
- API Version: v2
- Request: `DELETE /v6/{{domain_id}}/api/pac/pipelines/actions/{{pipeline_id}}/{{pipeline_run_id}}`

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
  --pipeline_id
    required    string    path    **Definition:**
    Pipeline ID. Obtain the ID by calling the API for [querying pipelines](https://support.huaweicloud.com/en-us/api-pipeline/ListPipelines.html). **pipelines.pipelineId** indicates the pipeline ID.
    **Constraints**:
    N/A
    **Value range**:
    The value consists of 32 characters, including only digits and letters.
    **Default value**:
    N/A
  --pipeline_run_id
    required    string    path    **Definition:**
    Pipeline run ID. The return value of the API for [running a pipeline](https://support.huaweicloud.com/en-us/api-pipeline/RunPipeline.html) is the pipeline run ID.
    **Constraints**:
    N/A
    **Value range**:
    The value consists of 32 characters, including only digits and letters.
    **Default value**:
    N/A
```

## Examples

```bash
hcloud CodeArtsPipeline DeleteActionsRunPipeline --cli-profile=profileName --domain_id=value --pipeline_id=value --pipeline_run_id=value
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
