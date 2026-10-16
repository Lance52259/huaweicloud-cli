# DeleteFile

This API is used to delete a file.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `DELETE /v4/repositories/{{repository_id}}/repository/file`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --repository_id
    required    integer    path    **Definition**
    You can call the API used to [[query all repositories of the user](https://support.huaweicloud.com/en-us/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws)[[query all repositories of the user](https://support.huaweicloud.com/intl/en-us/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_hk)[[query all repositories of the user](https://support.huaweicloud.com/intl/en-us/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_hk_ch)[[query all repositories of the user](https://support.huaweicloud.com/eu/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_eu)[query project list](tag:hcs,hcs_sm) to query the project list to obtain the repository ID.
    **Constraints**
    N/A
    **Default Value**
    N/A
  --branch
    required    string    query    **Definition**
    Branch name.
    **Range**
    1–2,000 characters.
  --commit_message
    required    string    query    **Definition**
    Delete description.
    **Range**
    1–2,000 characters.
  --file_path
    required    string    query    **Definition**
    File path.
    **Range**
    1–10,000 characters.
  --author_email
    optional    string    query    **Definition**
    Author's email address.
    **Range**
    1–2,000 characters.
  --author_name
    optional    string    query    **Definition**
    Author name.
```

## Examples

1. Run `hcloud CodeArtsRepo DeleteFile/v4 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo DeleteFile/v4 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "repository_id": 1
  },
  "query": {
    "author_email": "value",
    "author_name": "value",
    "branch": "value",
    "commit_message": "value",
    "file_path": "value"
  }
}
```

```bash
hcloud CodeArtsRepo DeleteFile/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 204)

```json
{
  "status": "success"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "DEV.00000003",
  "error_msg": "Authentication information expired."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
