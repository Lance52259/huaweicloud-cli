# SearchArtifacts

Coordinated search

- Service: CodeArtsArtifact (CodeArtsArtifact)
- API Version: v2
- Request: `POST /cloudartifact/v5/tree/repos/artifacts`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --artifact_name
    required    string    body    Search for artifact names
  --artifact_type
    optional    string    body    Artifact type
  --in_project
    optional    boolean    body    Whether it is in project or not
  --page_no
    optional    integer    body    Page number
  --page_size
    optional    integer    body    Number of items on each page
  --project_id
    optional    string    body    Project id
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsArtifact SearchArtifacts --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsArtifact SearchArtifacts --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "artifact_name": "demo.jar",
    "artifact_type": "maven2",
    "in_project": true,
    "page_no": 1,
    "page_size": 10,
    "project_id": "035a1e9da3074adfb57acd1da494d736"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsArtifact SearchArtifacts --cli-profile=profileName --cli-jsonInput=request.json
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
  result.artifacts.[N].name
    string    **Definition**
    File name.
    **Range**
    N/A.
  result.artifacts.[N].relativePath
    string    **Definition**
    Relative file path.
    **Range**
    N/A.
  result.artifacts.[N].repo
    string    **Definition**
    Repository ID.
    **Range**
    N/A.
  result.artifacts.[N].repoName
    string    **Definition**
    Repository name.
    **Range**
    N/A.
  result.artifacts.[N].displayName
    string    **Definition**
    Display name.
    **Range**
    N/A.
  result.artifacts.[N].repoType
    string    **Definition**
    Package type.
    **Range**
    N/A.
  result.artifacts.[N].createdBy
    string    **Definition**
    Creator ID.
    **Range**
    N/A.
  result.artifacts.[N].createdUserName
    string    **Definition**
    Creator name.
    **Range**
    N/A.
  result.artifacts.[N].created
    string    **Definition**
    Creation time.
    **Range**
    N/A.
  result.artifacts.[N].modified
    string    **Definition**
    Modification time.
    **Range**
    N/A.
  result.artifacts.[N].oldRepoId
    string    **Definition**
    Old repository ID.
    **Range**
    N/A.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": {
    "artifacts": [
      {
        "created": "string",
        "createdBy": "string",
        "createdUserName": "string",
        "displayName": "string",
        "modified": "string",
        "name": "string",
        "oldRepoId": "string",
        "relativePath": "string",
        "repo": "string",
        "repoName": "string",
        "repoType": "string"
      }
    ]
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
