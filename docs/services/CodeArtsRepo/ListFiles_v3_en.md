# ListFiles

Obtains the content of a specified file in a specified branch of a repository.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v3
- Request: `GET /v1/repositories/{{repository_uuid}}/branch/{{branch_name}}/file`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --branch_name
    required    string    path    Branch Name
  --repository_uuid
    required    string    path    Specifies the repository ID.
  --path
    required    string    query    File path.
```

## Examples

```bash
hcloud CodeArtsRepo ListFiles/v3 --cli-profile=profileName --branch_name=value --repository_uuid=value --path=value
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
    string    File Name
  result.file_path
    string    Path
  result.size
    string    File size
  result.encoding
    string    Encoding Type
  result.ref
    string    Branch name.
  result.blob_id
    string    File block ID.
  result.file_type
    string    File Type
  result.content
    string    File content.
  status
    string    Status code in a response
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": [
    {
      "blob_id": "75c19b5b1904a72c8a9959c98ae6884d0ace0279",
      "content": "RUVFRUVFRUU=",
      "encoding": "base64",
      "file_name": "README.md",
      "file_path": "README.md",
      "file_type": "text/plain; charset=utf-8",
      "ref": "master",
      "size": 666
    }
  ],
  "status": "success"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
