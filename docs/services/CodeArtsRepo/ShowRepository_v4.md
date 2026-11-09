# ShowRepository

获取仓库详情

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/repositories/{{repository_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --repository_id
    required    integer    path    **参数解释：**
    仓库的ID，通过[[查询用户所有仓库](https://support.huaweicloud.com/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws)[[查询用户所有仓库](https://support.huaweicloud.com/intl/en-us/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_hk)[[查询用户所有仓库](https://support.huaweicloud.com/intl/zh-cn/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_hk_ch)[[查询用户所有仓库](https://support.huaweicloud.com/eu/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_eu)[查询项目列表](tag:hcs,hcs_sm)接口查询项目列表获取。
    **约束限制：**
    不涉及。
    **默认取值：**
    不涉及。
```

## 请求示例

```bash
hcloud CodeArtsRepo ShowRepository/v4 --cli-profile=profileName --repository_id=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    integer    **参数解释：**
    仓库ID。
  description
    string    **参数解释：**
    仓库描述信息。
  name
    string    **参数解释：**
    仓库名称。
  name_with_namespace
    string    **参数解释：**
    仓库完整名称。
  path
    string    **参数解释：**
    仓库路径。
  path_with_namespace
    string    **参数解释：**
    仓库完整路径。
  created_at
    string    **参数解释：**
    创建时间。
  updated_at
    string    **参数解释：**
    更新时间。
  archived
    boolean    **参数解释：**
    是否归档。
  ssh_url_to_repo
    string    **参数解释：**
    仓库ssh地址。
  http_url_to_repo
    string    **参数解释：**
    仓库http地址。
  project_id
    string    **参数解释：**
    仓库所属项目ID。
  project_name
    string    **参数解释：**
    仓库所属项目名称。
  develop_mode
    string    **参数解释：**
    仓库开发模式。
    **取值范围：**
    - normal
    - CR
  moderation_result
    boolean    **参数解释：**
    审核状态。
  default_branch
    string    **参数解释：**
    仓库默认分支
    **约束限制：**
    不涉及。
  avatar_url
    string    **参数解释：**
    仓库图标url
    **约束限制：**
    不涉及。
  star_count
    integer    **参数解释：**
    关注数
    **约束限制：**
    不涉及。
  forks_count
    integer    **参数解释：**
    fork数
    **约束限制：**
    不涉及。
  open_issues_count
    integer    **参数解释：**
    开启issue数
    **约束限制：**
    不涉及。
  open_merge_requests_count
    integer    **参数解释：**
    开启中的CR、MR数量
    **约束限制：**
    不涉及。
  last_activity_at
    string    **参数解释：**
    最后活跃时间
    **约束限制：**
    不涉及。
  namespace.id
    integer    **参数解释：**
    命名空间ID。
    **约束限制：**
    不涉及。
  namespace.name
    string    **参数解释：**
    命名空间名称。
    **约束限制：**
    不涉及。
  namespace.path
    string    **参数解释：**
    路径。
    **约束限制：**
    不涉及。
  namespace.develop_mode
    string    **参数解释：**
    开发模式。
    **约束限制：**
    不涉及。
  namespace.kind
    string    **参数解释：**
    类型。
    **约束限制：**
    不涉及。
  namespace.full_path
    string    **参数解释：**
    完整路径。
    **约束限制：**
    不涉及。
  namespace.full_name
    string    **参数解释：**
    完整名称。
    **约束限制：**
    不涉及。
  namespace.parent_id
    integer    **参数解释：**
    父级ID。
    **约束限制：**
    不涉及。
  namespace.visibility_level
    integer    **参数解释：**
    可见级别。
    **约束限制：**
    不涉及。
  namespace.enable_file_control
    boolean    **参数解释：**
    开启文件权限控制。
    **约束限制：**
    不涉及。
  namespace.owner_id
    integer    **参数解释：**
    所有人ID。
    **约束限制：**
    不涉及。
  empty_repo
    boolean    **参数解释：**
    空仓库
    **约束限制：**
    不涉及。
  starred
    boolean    **参数解释：**
    是否已关注
    **约束限制：**
    不涉及。
  visibility
    string    **参数解释：**
    仓库可见等级
    **约束限制：**
    不涉及。
  security_tag
    string    **参数解释：**
    仓库保密等级
    **约束限制：**
    不涉及。
  security
    string    **参数解释：**
    仓库保密等级
    **约束限制：**
    不涉及。
  network_type
    string    **参数解释：**
    网络类型
    **约束限制：**
    不涉及。
  owner.id
    integer    **参数解释：**
     用户id
    **约束限制：**
    不涉及。
  owner.name
    string    **参数解释：**
     用户名称
    **约束限制：**
    不涉及。
  owner.username
    string    **参数解释：**
     用户名
    **约束限制：**
    不涉及。
  owner.state
    string    **参数解释：**
    用户状态。
    **取值范围：**
    - active，激活。
    - blocked，禁用。
  owner.service_license_status
    integer    **参数解释：**
     服务级权限状态 0：停用 1：启用
    **约束限制：**
    不涉及。
  owner.name_cn
    string    **参数解释：**
     用户中文名称
    **约束限制：**
    不涉及。
  owner.nick_name
    string    **参数解释：**
     用户昵称
    **约束限制：**
    不涉及。
  owner.tenant_name
    string    **参数解释：**
     租户名称
    **约束限制：**
    不涉及。
  creator.id
    integer    **参数解释：**
     用户id
    **约束限制：**
    不涉及。
  creator.name
    string    **参数解释：**
     用户名称
    **约束限制：**
    不涉及。
  creator.username
    string    **参数解释：**
     用户名
    **约束限制：**
    不涉及。
  creator.state
    string    **参数解释：**
    用户状态。
    **取值范围：**
    - active，激活。
    - blocked，禁用。
  creator.service_license_status
    integer    **参数解释：**
     服务级权限状态 0：停用 1：启用
    **约束限制：**
    不涉及。
  creator.name_cn
    string    **参数解释：**
     用户中文名称
    **约束限制：**
    不涉及。
  creator.nick_name
    string    **参数解释：**
     用户昵称
    **约束限制：**
    不涉及。
  creator.tenant_name
    string    **参数解释：**
     租户名称
    **约束限制：**
    不涉及。
  creator_id
    integer    **参数解释：**
    创建者ID
    **约束限制：**
    不涉及。
  forked_from_repository.id
    integer    **参数解释：**
    仓库ID。
  forked_from_repository.description
    string    **参数解释：**
    仓库描述信息。
  forked_from_repository.name
    string    **参数解释：**
    仓库名称。
  forked_from_repository.name_with_namespace
    string    **参数解释：**
    仓库完整名称。
  forked_from_repository.path
    string    **参数解释：**
    仓库路径。
  forked_from_repository.path_with_namespace
    string    **参数解释：**
    仓库完整路径。
  forked_from_repository.created_at
    string    **参数解释：**
    创建时间。
  forked_from_repository.updated_at
    string    **参数解释：**
    更新时间。
  forked_from_repository.archived
    boolean    **参数解释：**
    是否归档。
  forked_from_repository.ssh_url_to_repo
    string    **参数解释：**
    仓库ssh地址。
  forked_from_repository.http_url_to_repo
    string    **参数解释：**
    仓库http地址。
  forked_from_repository.project_id
    string    **参数解释：**
    仓库所属项目ID。
  forked_from_repository.project_name
    string    **参数解释：**
    仓库所属项目名称。
  forked_from_repository.develop_mode
    string    **参数解释：**
    仓库开发模式。
    **取值范围：**
    - normal
    - CR
  forked_from_repository.moderation_result
    boolean    **参数解释：**
    审核状态。
  encryption_status
    string    **参数解释：**
    仓库加密状态
    **取值范围：**
    - encrypting，加密中。
    - encrypted，已加密。
    - decrypting，解密中。
    - decrypted，已解密。
    **默认取值：**
    不涉及。
  repo_encryption_enabled
    boolean    **参数解释：**
    是否开启仓库加密
    **取值范围：**
    - true，已开启加密。
    - false，未开启加密。
  uuid
    string    **参数解释：**
    仓库唯一标识符。
    **约束限制：**
    不涉及。
  ancestor_ids.[N]
    array<integer>    **参数解释：**
    祖先仓库ID列表。
    **约束限制：**
    不涉及。
  ancestor_names.[N]
    array<string>    **参数解释：**
    祖先仓库名称列表。
    **约束限制：**
    不涉及。
  import_status
    string    **参数解释：**
    导入状态。
    **约束限制：**
    不涉及。
  import_url
    string    **参数解释：**
    导入源地址。
    **约束限制：**
    不涉及。
  import_error
    string    **参数解释：**
    导入错误信息。
    **约束限制：**
    不涉及。
  repo_type
    string    **参数解释：**
    仓库类型。
    **约束限制：**
    不涉及。
  only_allow_merge_if_pipeline_succeeds
    boolean    **参数解释：**
    是否仅在流水线成功时允许合并。
    **约束限制：**
    不涉及。
  request_access_enabled
    boolean    **参数解释：**
    是否启用访问请求。
    **约束限制：**
    不涉及。
  only_allow_merge_if_all_discussions_are_resolved
    boolean    **参数解释：**
    是否仅在所有检视意见解决时允许合并。
    **约束限制：**
    不涉及。
  merge_method
    string    **参数解释：**
    合并方法。
    **约束限制：**
    不涉及。
  fork_network_repositories.[N].id
    integer    **参数解释：**
    项目ID。
    **约束限制：**
    不涉及。
  fork_network_repositories.[N].path_with_namespace
    string    **参数解释：**
    项目路径。
    **约束限制：**
    不涉及。
  permissions.repository_access.access_level
    integer    **参数解释：**
    访问级别。
    **约束限制：**
    不涉及。
  permissions.repository_access.notification_level
    integer    **参数解释：**
    通知级别。
    **约束限制：**
    不涉及。
  permissions.group_access.access_level
    integer    **参数解释：**
    访问级别。
    **约束限制：**
    不涉及。
  permissions.group_access.notification_level
    integer    **参数解释：**
    通知级别。
    **约束限制：**
    不涉及。
  repository_type
    string    **参数解释：**
    仓库类型。
    **约束限制：**
    不涉及。
  statistics.commit_count
    integer    **参数解释：**
    提交数量。
    **约束限制：**
    不涉及。
  statistics.storage_size
    number    **参数解释：**
    存储大小。
    **约束限制：**
    不涉及。
  statistics.repository_size
    number    **参数解释：**
    仓库大小。
    **约束限制：**
    不涉及。
  statistics.lfs_objects_size
    number    **参数解释：**
    LFS对象大小。
    **约束限制：**
    不涉及。
  statistics.tenant_repo_size_limit
    integer    **参数解释：**
    租户仓库大小限制。
    **约束限制：**
    不涉及。
  branch_count
    integer    **参数解释：**
    分支数量。
    **约束限制：**
    不涉及。
  tag_count
    integer    **参数解释：**
    Tag数量。
    **约束限制：**
    不涉及。
  label_count
    integer    **参数解释：**
    标签数量。
    **约束限制：**
    不涉及。
  member_count
    integer    **参数解释：**
    成员数量。
    **约束限制：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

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

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
