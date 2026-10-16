# ShowReleaseProjectFiles

Get a list of file version information under the project

- Service: CodeArtsArtifact (CodeArtsArtifact)
- API Version: v2
- Request: `GET /devreposerver/v2/release/{{project_id}}/files`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --file_name
    required    string    query    File name, fuzzy search
  --limit
    optional    integer    query    Number of items displayed per page
  --offset
    optional    integer    query    Offset, indicating starting the query from this offset, offset is greater than or equal to 0
```

## Examples

```bash
hcloud CodeArtsArtifact ShowReleaseProjectFiles --cli-profile=profileName --project_id=value --file_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  result.data.[N].version
    string    Version of the file
  result.data.[N].path
    string    File path
  result.data.[N].download_url
    string    Download link of the file
  result.total_records
    integer    Total number of qualified results
  result.total_pages
    integer    Total pages of results that meet the conditions
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": {
    "data": [
      {
        "download_url": "string",
        "path": "string",
        "version": "string"
      }
    ],
    "total_pages": 0,
    "total_records": 0
  }
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "CR.4102",
  "error_msg": "The current user does not have permission for this project"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "CR.5000",
  "error_msg": "Unknown service error"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
