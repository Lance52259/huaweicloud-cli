# RetryPipelineRun

Retry Run Pipeline

- Service: CodeArtsPipeline (CodeArtsPipeline)
- API Version: v2
- Request: `PUT /v5/{{project_id}}/api/pipelines/{{pipeline_id}}/pipeline-runs/{{pipeline_run_id}}/retry`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --pipeline_id
    required    string    path    Pipeline ID
  --pipeline_run_id
    required    string    path    Pipeline running instance ID
  --job_run_ids.[N]
    optional    array<string>    body    **Parameter description**:
    List of pipeline job run IDs.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --repo_https_url
    optional    string    body    **Parameter description**:
    HTTPS URL of the repository.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
```

## Examples

1. Run `hcloud CodeArtsPipeline RetryPipelineRun --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsPipeline RetryPipelineRun --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "job_run_ids": [
      {}
    ],
    "repo_https_url": "value"
  },
  "path": {
    "pipeline_id": "value",
    "pipeline_run_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud CodeArtsPipeline RetryPipelineRun --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "success": true
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
