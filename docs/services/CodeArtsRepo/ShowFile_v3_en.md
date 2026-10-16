# ShowFile

Obtains information about files in the repository, such as the name, size, and content. Note that the file content is encoded using Base64.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v3
- Request: `GET /v2/projects/{{repo_id}}/repository/files/{{file_path}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --file_path
    required    string    path    Full path of the new URL-encoded file.
  --repo_id
    required    integer    path    Warehouse Short ID
  --ref
    required    string    query    Commit ID, which is the branch name or tag name of the repository.
```

## Examples

```bash
hcloud CodeArtsRepo ShowFile/v3 --cli-profile=profileName --file_path=value --repo_id=1 --ref=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  error.code
    string    Error Codes
  error.message
    string    Error message
  result.file_name
    string    Indicates the file name.
  result.file_path
    string    File path.
  result.size
    integer    File size
  result.encoding
    string    Document Code
  result.content_sha256
    string    SHA256-encoded file content
  result.ref
    string    Branch Name
  result.blob_id
    string    blob sha
  result.commit_id
    string    Submit the corresponding SHA ID.
  result.last_commit_id
    string    SHA ID corresponding to the last submission
  result.content
    string    Base64-encoded file content
  status
    string    Status code in a response
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": {
    "blob_id": "3325fa3142fd66fedc8c3a5218b417f561e0ea2f",
    "commit_id": "a772945ec2765e322cc83e0f467f394effa22cf3",
    "content": "NDU0NTQ1NDQ1",
    "content_sha256": "e16f4f6c41a79d120484774a625bea8a3c3dcb655aa7c7e793ac48639dc63944",
    "encoding": "base64",
    "file_name": "README.md",
    "file_path": "README.md",
    "last_commit_id": "a772945ec2765e322cc83e0f467f394effa22cf3",
    "ref": "master",
    "size": 9
  },
  "status": "success"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
