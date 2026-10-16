# ShowRepository

获取仓库详情

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/repositories/{{repository_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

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
