# TransferRepository

This API is used to transfer a repository to another repository group.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `POST /v4/repositories/{{repository_id}}/transfer`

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
