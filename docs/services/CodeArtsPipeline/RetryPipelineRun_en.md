# RetryPipelineRun

Retry Run Pipeline

- Service: CodeArtsPipeline (CodeArtsPipeline)
- API Version: v2
- Request: `PUT /v5/{{project_id}}/api/pipelines/{{pipeline_id}}/pipeline-runs/{{pipeline_run_id}}/retry`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsPipeline RetryPipelineRun --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsPipeline RetryPipelineRun --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsPipeline RetryPipelineRun --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "success": true
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
