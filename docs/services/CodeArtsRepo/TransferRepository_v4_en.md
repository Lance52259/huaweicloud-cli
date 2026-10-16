# TransferRepository

This API is used to transfer a repository to another repository group.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `POST /v4/repositories/{{repository_id}}/transfer`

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
  --namespace
    optional    string    body    **Definition**
    Namespace path.
    **Constraints**
    Mandatory.
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

```bash
hcloud CodeArtsRepo TransferRepository/v4 --cli-profile=profileName --repository_id=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "archived": false,
  "created_at": "2025-12-23T11:03:25+08:00",
  "creator_id": 7574,
  "default_branch": "master",
  "description": "",
  "develop_mode": "normal",
  "empty_repo": null,
  "forks_count": 0,
  "http_url_to_repo": "https://test.com/85983ce3309e4d06a2c5b48ce938c9b2/gg1/rr.git",
  "id": 2112082075,
  "last_activity_at": "2025-12-23T11:03:25+08:00",
  "merge_method": "merge",
  "moderation_result": true,
  "name": "rr",
  "name_with_namespace": "85983ce3309e4d06a2c5b48ce938c9b2 / gg1 / rr",
  "namespace": {
    "develop_mode": "normal",
    "enable_file_control": null,
    "full_name": null,
    "full_path": "85983ce3309e4d06a2c5b48ce938c9b2/gg1",
    "id": 2111955247,
    "kind": "group",
    "name": "gg1",
    "owner_id": null,
    "parent_id": 2111945387,
    "path": "gg1",
    "visibility_level": 0
  },
  "only_allow_merge_if_all_discussions_are_resolved": false,
  "only_allow_merge_if_pipeline_succeeds": false,
  "open_merge_requests_count": null,
  "owner": {
    "id": 7574,
    "name": "user",
    "name_cn": "user",
    "nick_name": "user",
    "service_license_status": null,
    "state": "active",
    "tenant_name": "user",
    "username": "a618e34bd5704be3ae3395dfede06041"
  },
  "path": "rr",
  "path_with_namespace": "85983ce3309e4d06a2c5b48ce938c9b2/gg1/rr",
  "project_id": "85983ce3309e4d06a2c5b48ce938c9b2",
  "project_name": "encrypt_testsecurity_tag_code",
  "security": "internal",
  "ssh_url_to_repo": "git@test.com:85983ce3309e4d06a2c5b48ce938c9b2/gg1/rr.git",
  "star_count": 0,
  "starred": null,
  "updated_at": "2025-12-23T03:28:13+08:00",
  "visibility": "private"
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
  "error_msg": "Insufficient permissions. Apply for the required permissions and try again."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
