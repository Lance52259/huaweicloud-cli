# ListActionsPipelineRuns

This API is used to query GitCode pipeline execution records.

- Service: CodeArtsPipeline (CodeArtsPipeline)
- API Version: v2
- Request: `POST /v6/{{domain_id}}/api/pac/pipelines/actions`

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
  --https_url
    required    string    body    **Definition:**
    Code source address.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --actor
    optional    string    body    **Definition:**
    Pipeline creator name.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --branch
    optional    string    body    **Definition:**
    Code source branch.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --event
    optional    string    body    **Definition:**
    Pipeline trigger type.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --file_path
    optional    string    body    **Definition:**
    File path.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --page
    optional    integer    body    **Definition:**
    Page number for pagination query.
    **Constraints**:
    N/A
    **Value range**:
    The value is greater than **0**.
    **Default value**:
    N/A
  --page_size
    optional    string    body    **Definition:**
    Number of records on each page.
    **Constraints**:
    N/A
    **Value range**:
    The value is fixed at **20**.
    **Default value**:
    N/A
  --pipeline_name
    optional    string    body    **Definition:**
    Pipeline name.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --pipeline_run_name
    optional    string    body    **Definition:**
    Name of the pipeline operator.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --status
    optional    string    body    **Definition:**
    Pipeline running status.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsPipeline ListActionsPipelineRuns --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsPipeline ListActionsPipelineRuns --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "actor": "value",
    "branch": "value",
    "event": "value",
    "file_path": "value",
    "https_url": "value",
    "page": 1,
    "page_size": "value",
    "pipeline_name": "value",
    "pipeline_run_name": "value",
    "status": "value"
  },
  "path": {
    "domain_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsPipeline ListActionsPipelineRuns --cli-profile=profileName --cli-jsonInput=request.json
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
