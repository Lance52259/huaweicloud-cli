# DeleteTag

This API is used to delete a tag.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `DELETE /v4/repositories/{{repository_id}}/repository/tag`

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
  --tag_name
    required    string    query    **Definition**
    Label name.
    **Range**
    1–2,000 characters.
```

## Examples

```bash
hcloud CodeArtsRepo DeleteTag/v4 --cli-profile=profileName --repository_id=1 --tag_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Error response example (HTTP 401)

```json
{
  "error_code": "CH.00000002",
  "error_msg": "Recognize authentication information failed."
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "CH.00401001",
  "error_msg": "No access permission."
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "CH.00402000",
  "error_msg": "The repository does not exist. Check and try again."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
