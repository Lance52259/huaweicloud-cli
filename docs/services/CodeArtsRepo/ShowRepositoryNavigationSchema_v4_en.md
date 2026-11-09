# ShowRepositoryNavigationSchema

This API is used to obtain the mode information of the code navigation function, including the latest index creation time and the number of large files.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/repositories/{{repository_id}}/repository/nav/schema`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --repository_id
    required    integer    path    **Definition**
    You can call the API used to [[query all repositories of the user](https://support.huaweicloud.com/en-us/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws)[[query all repositories of the user](https://support.huaweicloud.com/intl/en-us/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_hk)[[query all repositories of the user](https://support.huaweicloud.com/intl/en-us/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_hk_ch)[[query all repositories of the user](https://support.huaweicloud.com/eu/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_eu)[query project list](tag:hcs,hcs_sm) to query the project list to obtain the repository ID.
    **Constraints**
    N/A
    **Default Value**
    N/A
```

## Examples

```bash
hcloud CodeArtsRepo ShowRepositoryNavigationSchema/v4 --cli-profile=profileName --repository_id=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  result
    string    **Definition**
    Result identifier.
    **Constraints**
    N/A
  message
    string    **Definition**
    Result message.
    **Constraints**
    N/A
  schema.version
    string    **Definition**
    Code navigation version.
    **Constraints**
    N/A
  schema.maximum_file_size
    integer    **Definition**
    Maximum file size.
    **Constraints**
    N/A
  schema.maximum_line_length
    integer    **Definition**
    Maximum number of lines.
    **Constraints**
    N/A
  schema.maximum_truncate_line
    integer    **Definition**
    Each line supports a maximum number of characters. Any excess will be truncated.
    **Constraints**
    N/A
  schema.create_at
    string    **Definition**
    Index creation time.
    **Constraints**
    N/A
  schema.update_at
    string    **Definition**
    Index update time.
    **Constraints**
    N/A
  schema.rebuild_at
    string    **Definition**
    Index rebuilding time.
    **Constraints**
    N/A
  schema.last_build_at
    string    **Definition**
    Latest index building time.
    **Constraints**
    N/A
  schema.build_times
    integer    **Definition**
    Number of index buildings.
    **Constraints**
    N/A
  schema.query_times
    integer    **Definition**
    Number of requests.
    **Constraints**
    N/A
  schema.outline_times
    integer    **Definition**
    Number of index outline requests.
    **Constraints**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "message": "",
  "result": "0",
  "schema": {
    "build_times": 0,
    "create_at": "2026-01-08T16:29:52+08:00",
    "last_build_at": "2026-01-08T16:29:52+08:00",
    "maximum_file_size": 358400,
    "maximum_line_length": 4096,
    "maximum_truncate_line": 1000,
    "outline_times": 0,
    "query_times": 0,
    "rebuild_at": "",
    "update_at": "",
    "version": "VERSION 1.5"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
