# AssociateRepositoryUserGroup

This API is used to associate a repository with a member group.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `POST /v4/{{project_id}}/repositories/{{repository_id}}/user-group/{{user_group_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --repository_id
    required    integer    path    **Definition**
    You can call the API used to [[query all repositories of the user](https://support.huaweicloud.com/en-us/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws)[[query all repositories of the user](https://support.huaweicloud.com/intl/en-us/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_hk)[[query all repositories of the user](https://support.huaweicloud.com/intl/en-us/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_hk_ch)[[query all repositories of the user](https://support.huaweicloud.com/eu/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_eu)[query project list](tag:hcs,hcs_sm) to query the project list to obtain the repository ID.
    **Constraints**
    N/A
    **Default Value**
    N/A
  --user_group_id
    required    string    path    **Definition**
    Member group ID.
    **Range**
    String length: 32 characters.
```

## Examples

```bash
hcloud CodeArtsRepo AssociateRepositoryUserGroup/v4 --cli-profile=profileName --project_id=value --repository_id=1 --user_group_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    **Definition**:
    Association result.
    **Value range**:
    - success: The association is successful.
    - error: The association failed.
```

## Output Examples

### Successful response example (HTTP 200)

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
### Error response example (HTTP 409)

```json
{
  "error_code": "CH_23_51308",
  "error_msg": "The member group has been added."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
