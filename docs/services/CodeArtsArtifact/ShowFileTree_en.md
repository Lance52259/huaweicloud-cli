# ShowFileTree

Query the repository folder directory

- Service: CodeArtsArtifact (CodeArtsArtifact)
- API Version: v2
- Request: `GET /cloudartifact/v5/{{tenant_id}}/{{project_id}}/{{repo_name}}/file-tree`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --repo_name
    required    string    path    Repository name
  --tenant_id
    required    string    path    Tenant id
  --path
    required    string    query    Path in the repository
  --instance_id
    optional    string    query    Instance id
  --is_recycle_bin
    optional    boolean    query    Whether a file is in the recycle bin
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsArtifact ShowFileTree --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsArtifact ShowFileTree --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value",
    "repo_name": "value",
    "tenant_id": "value"
  },
  "query": {
    "instance_id": "value",
    "is_recycle_bin": true,
    "path": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsArtifact ShowFileTree --cli-profile=profileName --cli-jsonInput=request.json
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
  result.uploadAccess
    string    **Definition**
    Upload permission.
    **Range**
    **true**: with permission.
    **false**: without permission.
  result.total
    string    **Definition**
    Total number.
    **Range**
    N/A.
  result.uri
    string    **Definition**
    Parent path.
    **Range**
    N/A.
  result.created
    string    **Definition**
    Creation time.
    **Range**
    N/A.
  result.children.[N].name
    string    **Definition**
    Name of a file or folder.
    **Range**
    N/A.
  result.children.[N].uri
    string    **Definition**
    Access address.
    **Range**
    N/A.
  result.children.[N].path
    string    **Definition**
    Path.
    **Range**
    N/A.
  result.children.[N].modified
    string    **Definition**
    Update time, in *yyyy-MM-dd HH:mm:ss* format.
    **Range**
    N/A.
  result.children.[N].folder
    boolean    **Definition**
    Folder or not.
    **Range**
    **true**: folder.
    **false**: file.
  result.children.[N].modified_by
    string    **Definition**
    Modifier.
    **Range**
    N/A.
  result.children.[N].has_child
    boolean    **Definition**
    Whether a lower layer exists.
    **Range**
    **true**: yes
    **false**: no
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": {
    "children": [
      {
        "folder": true,
        "has_child": true,
        "modified": "string",
        "modified_by": "string",
        "name": "string",
        "path": "string",
        "uri": "string"
      }
    ],
    "created": "string",
    "total": "string",
    "uploadAccess": "string",
    "uri": "string"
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
