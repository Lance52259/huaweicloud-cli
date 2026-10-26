# RunActionsPipeline

This API is used to run a GitCode pipeline.

- Service: CodeArtsPipeline (CodeArtsPipeline)
- API Version: v2
- Request: `POST /v6/{{domain_id}}/api/pac/pipelines/actions/run`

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
    Token for accessing the code source.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --branch
    optional    string    body    **Definition:**
    Name of the code source branch.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --commit_id
    optional    string    body    **Definition:**
    Commit ID in code source.
    **Constraints**:
    N/A
    **Value range**:
    The value contains 40 characters.
    **Default value**:
    N/A
  --encoding
    optional    string    body    **Definition:**
    File encoding mode.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --file_content
    optional    string    body    **Definition:**
    File details.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --file_path
    optional    string    body    **Definition:**
    File storage path.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --https_url
    optional    string    body    **Definition:**
    Trigger URL.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --tag
    optional    string    body    **Definition:**
    Code source tag.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsPipeline RunActionsPipeline --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsPipeline RunActionsPipeline --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "access_token": "value",
    "branch": "value",
    "commit_id": "value",
    "encoding": "value",
    "file_content": "value",
    "file_path": "value",
    "https_url": "value",
    "tag": "value"
  },
  "path": {
    "domain_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsPipeline RunActionsPipeline --cli-profile=profileName --cli-jsonInput=request.json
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
