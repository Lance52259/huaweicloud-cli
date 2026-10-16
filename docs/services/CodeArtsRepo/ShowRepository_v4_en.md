# ShowRepository

This API is used to query the details about a repository.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/repositories/{{repository_id}}`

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
```

## Examples

```bash
hcloud CodeArtsRepo ShowRepository/v4 --cli-profile=profileName --repository_id=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "ancestor_ids": [
    2111851014,
    2111853523,
    2111853524,
    2111853525,
    2111853526
  ],
  "ancestor_names": [
    "g111",
    "g22",
    "g3",
    "g4",
    "g5"
  ],
  "archived": false,
  "branch_count": 2,
  "created_at": "2025-01-14T20:13:56+08:00",
  "creator": {
    "id": 9124,
    "name": "test_user",
    "name_cn": "test_user",
    "nick_name": "beta_dv",
    "service_license_status": null,
    "state": "active",
    "tenant_name": "test_tenant",
    "username": "c369c68f1ff84679b5a8ed904d8bff1c"
  },
  "creator_id": 9124,
  "default_branch": "master",
  "description": null,
  "develop_mode": "normal",
  "empty_repo": false,
  "fork_network_repositories": [],
  "forks_count": 0,
  "http_url_to_repo": "https://repo.com/22d9c8e7fe464697bc2a358df175dd29/g111/g22/g3/g4/g5/test_import.git",
  "id": 2111993598,
  "import_error": null,
  "import_status": "none",
  "import_url": "https://gitee.com/api-review-test-group/return-test.git",
  "last_activity_at": "2025-01-14T20:13:56+08:00",
  "member_count": 8,
  "merge_method": "merge",
  "moderation_result": true,
  "name": "test_import",
  "name_with_namespace": "22d9c8e7fe464697bc2a358df175dd29 / g111 / g22 / g3 / g4 / g5 / test_import",
  "namespace": {
    "develop_mode": "normal",
    "enable_file_control": null,
    "full_name": null,
    "full_path": "22d9c8e7fe464697bc2a358df175dd29/g111/g22/g3/g4/g5",
    "id": 2111853526,
    "kind": "group",
    "name": "g5",
    "owner_id": null,
    "parent_id": 2111853525,
    "path": "g5",
    "visibility_level": 0
  },
  "only_allow_merge_if_all_discussions_are_resolved": false,
  "only_allow_merge_if_pipeline_succeeds": false,
  "open_merge_requests_count": 0,
  "owner": {},
  "path": "test_import",
  "path_with_namespace": "22d9c8e7fe464697bc2a358df175dd29/g111/g22/g3/g4/g5/test_import",
  "permissions": {
    "group_access": {
      "access_level": 50,
      "notification_level": 3
    },
    "repository_access": {
      "access_level": 50,
      "notification_level": 3
    }
  },
  "project_id": "22d9c8e7fe464697bc2a358df175dd29",
  "project_name": "SubscriptionTest",
  "repo_type": "normal",
  "repository_type": null,
  "security": "internal",
  "ssh_url_to_repo": "git@repo.com:22d9c8e7fe464697bc2a358df175dd29/g111/g22/g3/g4/g5/test_import.git",
  "star_count": 0,
  "starred": false,
  "statistics": {},
  "tag_count": 0,
  "updated_at": "2025-01-14T20:13:56+08:00",
  "uuid": "b166cca9cf9442a0b82159769d6aec4c",
  "visibility": "private"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
