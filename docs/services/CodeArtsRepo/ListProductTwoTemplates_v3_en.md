# ListProductTwoTemplates

Obtains the list of repositories that can be set to the public state in a project.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v3
- Request: `GET /v2/projects/{{project_uuid}}/repositories/template-status`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_uuid
    required    string    path    Project ID
  --page_no
    optional    integer    query    Indicates the page number.
  --page_size
    optional    integer    query    Number of data records on each page
```

## Examples

```bash
hcloud CodeArtsRepo ListProductTwoTemplates/v3 --cli-profile=profileName --project_uuid=value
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
  result.repos.[N].uuid
    string    UUID of the repository.
  result.repos.[N].repo_id
    string    Warehouse ID
  result.repos.[N].repo_name
    string    Repository name.
  result.repos.[N].ssh_url
    string    SSH address of the repository
  result.repos.[N].code_url
    string    Repository HTTPS Address
  result.repos.[N].detail_url
    string    Repository Preview Address
  result.total_count
    integer    Total number of repositories.
  status
    string    Status code in a response
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": {
    "repos": [
      {
        "code_url": "https://codehub.alpha.devcloud.inhuawei.com/CHEN_TEST00001/DDDDDDDD.git",
        "detail_url": "https://alpha.devcloud.inhuawei.com/codehub/487773/home",
        "repo_id": 487773,
        "repo_name": "DDDDDDDD",
        "ssh_url": "git@codehub.alpha.devcloud.inhuawei.com:CHEN_TEST00001/DDDDDDDD.git",
        "uuid": "36f532939c4b4e2191c10f5353ccf34c"
      }
    ],
    "total_count": 100
  },
  "status": "success"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
