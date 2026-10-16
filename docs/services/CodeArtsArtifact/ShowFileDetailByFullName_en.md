# ShowFileDetailByFullName

Query details about a file.

- Service: CodeArtsArtifact (CodeArtsArtifact)
- API Version: v2
- Request: `GET /devreposerver/v5/files/info`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --file_name
    required    string    query    **Definition**:
    File name.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
```

## Examples

```bash
hcloud CodeArtsArtifact ShowFileDetailByFullName --cli-profile=profileName --file_name=value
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
  result.id
    string    **Definition**
    **id**.
    **Range**
    N/A.
  result.file_id
    string    **Definition**
    File ID.
    **Range**
    N/A.
  result.repo_name
    string    **Definition**
    Repository ID.
    **Range**
    N/A.
  result.project_name
    string    **Definition**
    Project name.
    **Range**
    N/A.
  result.parent_id
    string    **Definition**
    Parent directory ID.
    **Range**
    N/A.
  result.name
    string    **Definition**
    File name.
    **Range**
    N/A.
  result.file_name
    string    **Definition**
    File name.
    **Range**
    N/A.
  result.type
    string    **Definition**
    File type. **folder** indicates a directory, and **file** indicates a file.
    **Range**
    N/A.
  result.category
    string    **Definition**
    Release package status. **test** indicates a test package, and **prod** indicates a release package.
    **Range**
    N/A.
  result.extension
    string    **Definition**
    File name extension.
    **Range**
    N/A.
  result.path
    string    **Definition**
    File path.
    **Range**
    N/A.
  result.full_path
    string    **Definition**
    File path (including the project).
    **Range**
    N/A.
  result.size
    integer    **Definition**
    File size (in bytes).
    **Range**
    N/A.
  result.md5
    string    **Definition**
    MD5.
    **Range**
    N/A.
  result.sha256
    string    **Definition**
    SHA-256.
    **Range**
    N/A.
  result.download_url
    string    **Definition**
    Download URL.
    **Range**
    N/A.
  result.download_url_with_id
    string    **Definition**
    Download URL with an ID.
    **Range**
    N/A.
  result.web_url
    string    **Definition**
    **web_url**.
    **Range**
    N/A.
  result.version_enable
    boolean    **Definition**
    **version_enable**.
    **Range**
    N/A.
  result.migrated_state
    integer    **Definition**
    **migrated_state**.
    **Range**
    N/A.
  result.upload_id
    string    **Definition**
    **upload_id**.
    **Range**
    N/A.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": {
    "category": "string",
    "download_url": "string",
    "download_url_with_id": "string",
    "extension": "string",
    "file_id": "string",
    "file_name": "string",
    "full_path": "string",
    "id": "string",
    "md5": "string",
    "migrated_state": 0,
    "name": "string",
    "parent_id": "string",
    "path": "string",
    "project_name": "string",
    "repo_name": "string",
    "sha256": "string",
    "size": 0,
    "type": "string",
    "upload_id": "string",
    "version_enable": true,
    "web_url": "string"
  },
  "status": "success",
  "trace_id": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
