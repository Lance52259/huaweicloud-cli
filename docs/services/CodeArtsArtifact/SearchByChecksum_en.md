# SearchByChecksum

Search for files using checksum

- Service: CodeArtsArtifact (CodeArtsArtifact)
- API Version: v2
- Request: `GET /cloudartifact/v5/search/checksum`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --checksum
    required    string    query    checksum
  --format
    optional    string    query    Repository type
  --in_project
    optional    string    query    Whether it is in project or not
  --page_no
    optional    integer    query    Page number
  --page_size
    optional    integer    query    Number of items on each page
  --project_id
    optional    string    query    Project id
```

## Examples

1. Run `hcloud CodeArtsArtifact SearchByChecksum --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsArtifact SearchByChecksum --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "query": {
    "checksum": "value",
    "format": "value",
    "in_project": "value",
    "page_no": 1,
    "page_size": 1,
    "project_id": "value"
  }
}
```

```bash
hcloud CodeArtsArtifact SearchByChecksum --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
  result.[N].name
    string    **Definition**
    File name.
    **Range**
    N/A.
  result.[N].relativePath
    string    **Definition**
    Relative file path.
    **Range**
    N/A.
  result.[N].repo
    string    **Definition**
    Repository ID.
    **Range**
    N/A.
  result.[N].repoName
    string    **Definition**
    Repository name.
    **Range**
    N/A.
  result.[N].displayName
    string    **Definition**
    Display name.
    **Range**
    N/A.
  result.[N].repoType
    string    **Definition**
    Package type.
    **Range**
    N/A.
  result.[N].createdBy
    string    **Definition**
    Creator ID.
    **Range**
    N/A.
  result.[N].createdUserName
    string    **Definition**
    Creator name.
    **Range**
    N/A.
  result.[N].created
    string    **Definition**
    Creation time.
    **Range**
    N/A.
  result.[N].modified
    string    **Definition**
    Modification time.
    **Range**
    N/A.
  result.[N].oldRepoId
    string    **Definition**
    Old repository ID.
    **Range**
    N/A.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": [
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
  ],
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
