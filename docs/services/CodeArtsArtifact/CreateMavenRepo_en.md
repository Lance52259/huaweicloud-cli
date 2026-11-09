# CreateMavenRepo

Create a Maven repository

- Service: CodeArtsArtifact (CodeArtsArtifact)
- API Version: v2
- Request: `POST /cloudartifact/v5/maven/repositories`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --format
    required    string    body    **Definition**
    Package type.
    **Constraints**
    N/A.
    **Range**
    **maven2**
    **Default value**
    None
  --repository_name
    required    string    body    **Definition**
    Repository name.
    **Constraints**
    String length: 1–50 characters.
    **Range**
    N/A.
    **Default value**
    None
  --type
    required    string    body    **Definition**
    Repository type.
    **Constraints**
    N/A.
    **Range**
    **hosted**: local repository
    **Default value**
    None
  --description
    optional    string    body    **Definition**
    Repository description.
    **Constraints**
    Maximum length: 200 characters.
    **Range**
    N/A.
    **Default value**
    None
  --includes_pattern
    optional    string    body    **Definition**
    Include Patterns.
    **Constraints**
    Maximum length: 512 characters.
    **Range**
    N/A.
    **Default value**
    None
  --project_id
    optional    string    body    **Definition**
    Project ID, which can be obtained by calling an API or from the console. For details about how to obtain the project ID, see *Obtaining a Project ID (CloudArtifact_api_0015.xml)*.
    **Constraints**
    The value contains 32 characters. Only letters and digits are supported.
    **Range**
    N/A.
    **Default value**
    None
  --release
    optional    string    body    **Definition**
    Release repository name.
    **Constraints**
    String length: 1–50 characters.
    **Range**
    N/A.
    **Default value**
    None
  --share_right
    optional    string    body    **Definition**
    Shared permissions.
    **Constraints**
    N/A.
    **Range**
    **PROJECT**
    **Default value**
    None
  --snapshot
    optional    string    body    **Definition**
    Snapshot repository name.
    **Constraints**
    String length: 1–50 characters.
    **Range**
    N/A.
    **Default value**
    None
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsArtifact CreateMavenRepo --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsArtifact CreateMavenRepo --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "description": "Repository description.",
    "format": "maven2",
    "includes_pattern": "**/*",
    "project_id": "035a1e9da3074adfb57acd1da494d736",
    "release": "example",
    "repository_name": "example",
    "share_right": "PROJECT",
    "snapshot": "example",
    "type": "hosted"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsArtifact CreateMavenRepo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    **Definition**
    Request status.
    **Range**
    **success**: The request is successful.
    **error**: The request fails.
  trace_id
    string    **Definition**
    Request ID, which uniquely identifies the current request.
    **Range**
    A string of digits and hyphens (-).
  result.release
    string    **Definition**
    ID of the release repository.
    **Range**
    N/A.
  result.snapshot
    string    **Definition**
    ID of the snapshot repository.
    **Range**
    N/A.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": {
    "release": "string",
    "snapshot": "string"
  },
  "status": "success",
  "trace_id": "string"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "string",
  "error_msg": "string",
  "status": "string",
  "trace_id": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
