# UpdateRepositoryPermissionInheritEnabled

This API is used to update the repository permission inheritance configuration.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `PUT /v4/repositories/{{repository_id}}/permission-inherit-setting`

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
  --inherit_parent_permission
    required    boolean    body    **Definition**
    Permission inheritance settings.
    **Constraints**
    N/A.
    **Range**
    - true, the upper-layer permission configuration is used. If the upper-layer is a repository group, the repository group permission configuration is used. If the upper-layer is a project, the project permission configuration is used.
    - false, the repository permission configuration is used.
```

## Examples

```bash
hcloud CodeArtsRepo UpdateRepositoryPermissionInheritEnabled/v4 --cli-profile=profileName --repository_id=1 --inherit_parent_permission=true
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  inherit_parent_permission
    boolean    **Definition**
    Permission inheritance settings.
    **Constraints**
    N/A.
    **Range**
    - true, the upper-layer permission configuration is used. If the upper-layer is a repository group, the repository group permission configuration is used. If the upper-layer is a project, the project permission configuration is used.
    - false, the repository permission configuration is used.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "inherit_parent_permission": true
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "DEV.00000003",
  "error_msg": "Authentication information expired."
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "CH.004403",
  "error_msg": "Insufficient permissions. Apply for the required permission and try again."
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "CH.004404",
  "error_msg": "Group Not Found"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
