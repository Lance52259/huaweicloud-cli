# RetryRunActionsPipeline

This API is used to retry running a GitCode pipeline.

- Service: CodeArtsPipeline (CodeArtsPipeline)
- API Version: v2
- Request: `POST /v6/{{domain_id}}/api/pac/pipelines/actions/rerun`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsPipeline RetryRunActionsPipeline --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsPipeline RetryRunActionsPipeline --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsPipeline RetryRunActionsPipeline --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
