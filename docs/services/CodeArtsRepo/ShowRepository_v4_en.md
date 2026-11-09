# ShowRepository

This API is used to query the details about a repository.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/repositories/{{repository_id}}`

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
hcloud CodeArtsRepo ShowRepository/v4 --cli-profile=profileName --repository_id=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  id
    integer    **Definition:**
    Repository ID.
  description
    string    **Definition:**
    Repository description.
  name
    string    **Definition:**
    Repository name.
  name_with_namespace
    string    **Definition:**
    Repository full name.
  path
    string    **Definition:**
    Repository path.
  path_with_namespace
    string    **Definition:**
    Complete repository path.
  created_at
    string    **Definition:**
    Creation time.
  updated_at
    string    **Definition:**
    Update time.
  archived
    boolean    **Definition:**
    Archived or not.
  ssh_url_to_repo
    string    **Definition:**
    Repository SSH address.
  http_url_to_repo
    string    **Definition:**
    HTTP address of the repository.
  project_id
    string    **Definition:**
    Repository project ID.
  project_name
    string    **Definition:**
    Repository project name.
  develop_mode
    string    **Definition:**
    Repository development mode.
    **Value range:**
    - **normal**
    - **CR**
  moderation_result
    boolean    **Definition:**
    Review status.
  default_branch
    string    **Definition:**
    Default branch of the repository.
    **Constraints:**
    N/A.
  avatar_url
    string    **Definition:**
    Repository icon URL.
    **Constraints:**
    N/A.
  star_count
    integer    **Definition:**
    Follows.
    **Constraints:**
    N/A.
  forks_count
    integer    **Definition:**
    Number of forks.
    **Constraints:**
    N/A.
  open_issues_count
    integer    **Definition:**
    Number of enabling issues.
    **Constraints:**
    N/A.
  open_merge_requests_count
    integer    **Definition:**
    Number of enabled CRs and MRs.
    **Constraints:**
    N/A.
  last_activity_at
    string    **Definition:**
    Time when the last action was performed.
    **Constraints:**
    N/A.
  namespace.id
    integer    **Definition:**
    Namespace ID.
    **Constraints:**
    N/A.
  namespace.name
    string    **Definition:**
    Namespace name.
    **Constraints:**
    N/A.
  namespace.path
    string    **Definition:**
    Path.
    **Constraints:**
    N/A.
  namespace.develop_mode
    string    **Definition:**
    Development mode.
    **Constraints:**
    N/A.
  namespace.kind
    string    **Definition:**
    Type.
    **Constraints:**
    N/A.
  namespace.full_path
    string    **Definition:**
    Complete path.
    **Constraints:**
    N/A.
  namespace.full_name
    string    **Definition:**
    Full name.
    **Constraints:**
    N/A.
  namespace.parent_id
    integer    **Definition:**
    Parent ID.
    **Constraints:**
    N/A.
  namespace.visibility_level
    integer    **Definition:**
    Visibility level.
    **Constraints:**
    N/A.
  namespace.enable_file_control
    boolean    **Definition:**
    This API is used to enable file permission control.
    **Constraints:**
    N/A.
  namespace.owner_id
    integer    **Definition:**
    Owner ID
    **Constraints:**
    N/A.
  empty_repo
    boolean    **Definition:**
    Empty repository.
    **Constraints:**
    N/A.
  starred
    boolean    **Definition:**
    Favorite or not.
    **Constraints:**
    N/A.
  visibility
    string    **Definition:**
    Repository visibility level.
    **Constraints:**
    N/A.
  security_tag
    string    **Definition:**
    Repository confidentiality level.
    **Constraints:**
    N/A.
  security
    string    **Definition:**
    Repository confidentiality level.
    **Constraints:**
    N/A.
  network_type
    string    **Definition:**
    Network type.
    **Constraints:**
    N/A.
  owner.id
    integer    **Definition:**
    User ID.
    **Constraints:**
    N/A.
  owner.name
    string    **Definition:**
    Username.
    **Constraints:**
    N/A.
  owner.username
    string    **Definition:**
    Username.
    **Constraints:**
    N/A.
  owner.state
    string    **Definition**:
    User status
    **Value range**:
    - active: activated
    - blocked: disabled
  owner.service_license_status
    integer    **Definition:**
    Service-level permission status. **0**: Disabled; **1**: Enabled.
    **Constraints:**
    N/A.
  owner.name_cn
    string    **Definition:**
    Username in Chinese.
    **Constraints:**
    N/A.
  owner.nick_name
    string    **Definition:**
    User alias.
    **Constraints:**
    N/A.
  owner.tenant_name
    string    **Definition:**
    Tenant name.
    **Constraints:**
    N/A.
  creator.id
    integer    **Definition:**
    User ID.
    **Constraints:**
    N/A.
  creator.name
    string    **Definition:**
    Username.
    **Constraints:**
    N/A.
  creator.username
    string    **Definition:**
    Username.
    **Constraints:**
    N/A.
  creator.state
    string    **Definition**:
    User status
    **Value range**:
    - active: activated
    - blocked: disabled
  creator.service_license_status
    integer    **Definition:**
    Service-level permission status. **0**: Disabled; **1**: Enabled.
    **Constraints:**
    N/A.
  creator.name_cn
    string    **Definition:**
    Username in Chinese.
    **Constraints:**
    N/A.
  creator.nick_name
    string    **Definition:**
    User alias.
    **Constraints:**
    N/A.
  creator.tenant_name
    string    **Definition:**
    Tenant name.
    **Constraints:**
    N/A.
  creator_id
    integer    **Definition:**
    Creator ID.
    **Constraints:**
    N/A.
  forked_from_repository.id
    integer    **Definition:**
    Repository ID.
  forked_from_repository.description
    string    **Definition:**
    Repository description.
  forked_from_repository.name
    string    **Definition:**
    Repository name.
  forked_from_repository.name_with_namespace
    string    **Definition:**
    Repository full name.
  forked_from_repository.path
    string    **Definition:**
    Repository path.
  forked_from_repository.path_with_namespace
    string    **Definition:**
    Complete repository path.
  forked_from_repository.created_at
    string    **Definition:**
    Creation time.
  forked_from_repository.updated_at
    string    **Definition:**
    Update time.
  forked_from_repository.archived
    boolean    **Definition:**
    Archived or not.
  forked_from_repository.ssh_url_to_repo
    string    **Definition:**
    Repository SSH address.
  forked_from_repository.http_url_to_repo
    string    **Definition:**
    HTTP address of the repository.
  forked_from_repository.project_id
    string    **Definition:**
    Repository project ID.
  forked_from_repository.project_name
    string    **Definition:**
    Repository project name.
  forked_from_repository.develop_mode
    string    **Definition:**
    Repository development mode.
    **Value range:**
    - **normal**
    - **CR**
  forked_from_repository.moderation_result
    boolean    **Definition:**
    Review status.
  encryption_status
    string    **Definition**
    Repository encryption status.
    **Range**
    - **encrypting**: The repository is being encrypted.
    - **encrypted**: The repository is encrypted.
    - **decrypting**: The repository is being decrypted.
    - **decrypted**: The repository is decrypted.
    **Default Value**
    N/A
  repo_encryption_enabled
    boolean    **Definition**
    Whether to enable repository encryption.
    **Range**
    - **true**: Enable the encryption.
    - **false**: Disable the encryption.
  uuid
    string    **Definition:**
    Unique repository identifier.
    **Constraints:**
    N/A.
  ancestor_ids.[N]
    array<integer>    **Definition:**
    Ancestor repository ID list.
    **Constraints:**
    N/A.
  ancestor_names.[N]
    array<string>    **Definition:**
    Ancestor repository name list.
    **Constraints:**
    N/A.
  import_status
    string    **Definition:**
    Import status.
    **Constraints:**
    N/A.
  import_url
    string    **Definition:**
    Import source address.
    **Constraints:**
    N/A.
  import_error
    string    **Definition:**
    Information that indicates the import is error.
    **Constraints:**
    N/A.
  repo_type
    string    **Definition:**
    Repository type.
    **Constraints:**
    N/A.
  only_allow_merge_if_pipeline_succeeds
    boolean    **Definition:**
    Whether to merge only after the pipeline is successful.
    **Constraints:**
    N/A.
  request_access_enabled
    boolean    **Definition:**
    Whether to enable access requests.
    **Constraints:**
    N/A.
  only_allow_merge_if_all_discussions_are_resolved
    boolean    **Definition:**
    Whether to merge only after all review comments are confirmed.
    **Constraints:**
    N/A.
  merge_method
    string    **Definition:**
    Merging method.
    **Constraints:**
    N/A.
  fork_network_repositories.[N].id
    integer    **Definition:**
    Project ID.
    **Constraints:**
    N/A.
  fork_network_repositories.[N].path_with_namespace
    string    **Definition:**
    Project path.
    **Constraints:**
    N/A.
  permissions.repository_access.access_level
    integer    **Definition:**
    Access level.
    **Constraints:**
    N/A.
  permissions.repository_access.notification_level
    integer    **Definition:**
    Notification level.
    **Constraints:**
    N/A.
  permissions.group_access.access_level
    integer    **Definition:**
    Access level.
    **Constraints:**
    N/A.
  permissions.group_access.notification_level
    integer    **Definition:**
    Notification level.
    **Constraints:**
    N/A.
  repository_type
    string    **Definition:**
    Repository type.
    **Constraints:**
    N/A.
  statistics.commit_count
    integer    **Definition:**
    Commits.
    **Constraints:**
    N/A.
  statistics.storage_size
    number    **Definition:**
    Storage size.
    **Constraints:**
    N/A.
  statistics.repository_size
    number    **Definition:**
    Repository size.
    **Constraints:**
    N/A.
  statistics.lfs_objects_size
    number    **Definition:**
    Size of the LFS object.
    **Constraints:**
    N/A.
  statistics.tenant_repo_size_limit
    integer    **Definition:**
    Limit of the tenant repository size.
    **Constraints:**
    N/A.
  branch_count
    integer    **Definition:**
    Number of branches.
    **Constraints:**
    N/A.
  tag_count
    integer    **Definition:**
    Number of tags.
    **Constraints:**
    N/A.
  label_count
    integer    **Definition:**
    Number of tags.
    **Constraints:**
    N/A.
  member_count
    integer    **Definition:**
    Number of members.
    **Constraints:**
    N/A.
```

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
