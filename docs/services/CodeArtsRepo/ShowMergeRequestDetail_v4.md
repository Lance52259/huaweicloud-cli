# ShowMergeRequestDetail

获取MR详情

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/repositories/{{repository_id}}/merge-requests/{{merge_request_iid}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --merge_request_iid
    required    integer    path    **参数解释：**
     合并请求 iid。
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
hcloud CodeArtsRepo ShowMergeRequestDetail/v4 --cli-profile=profileName --merge_request_iid=1 --repository_id=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "approval_merge_request_approvers": [],
  "approval_merge_request_reviewers": [],
  "author": {
    "avatar_url": "",
    "id": 9124,
    "name": "example_name",
    "nick_name": "dev",
    "state": "active",
    "tenant_name": "example_name",
    "username": "c369c68f1ff84679b5a8ed904d8bff1c",
    "web_url": "https://example.com/c369c68f1ff84679b5a8ed904d8bff1c"
  },
  "auto_merge": false,
  "closed_at": null,
  "closed_by": null,
  "codecheck_defect_count": 0,
  "codecheck_state": 7,
  "created_at": "2024-11-30T17:47:53+08:00",
  "description": "merge \"ddd\" into \"master\"\n新建文件 d",
  "devcloud_source_branch": "ddd",
  "diverged_commits_count": 6,
  "force_remove_source_branch": false,
  "id": 47858,
  "iid": 1,
  "is_source_branch_exist": true,
  "is_source_branch_protected": false,
  "is_use_temp_branch": false,
  "json_merge_error": null,
  "labels": [],
  "merge_commit_sha": null,
  "merge_error": null,
  "merge_request_assignee_list": [],
  "merge_request_diff": {
    "added_lines": 1,
    "base_commit_sha": "c4f7b1bed9a869f64c90050311fad29ad4e40eb4",
    "commits_count": 1,
    "created_at": "2024-11-30T17:47:53+08:00",
    "external_diff": "diff-70760",
    "external_diff_store": 1,
    "head_commit_sha": "4f14849504009dd415b288f7ab21420933ecb516",
    "id": 70760,
    "merge_request_id": 47858,
    "real_size": "1",
    "removed_lines": 0,
    "start_commit_sha": "c4f7b1bed9a869f64c90050311fad29ad4e40eb4",
    "state": "collected",
    "stored_externally": true,
    "updated_at": "2024-11-30T17:47:53+08:00"
  },
  "merge_request_related_work_items": [],
  "merge_request_review_count": 0,
  "merge_request_reviewer_list": [],
  "merge_request_reviewers_count": 0,
  "merge_request_type": "MergeRequest",
  "merge_status": "can_be_merged",
  "merge_when_build_succeeds": false,
  "merged_at": null,
  "merged_by": null,
  "milestone": null,
  "moderation_result": true,
  "moderation_status": 0,
  "moderation_time": 0,
  "notes": 0,
  "rebase_in_progress": false,
  "repository_id": 2111983939,
  "review_mode": "approval",
  "sha": "4f14849504009dd415b288f7ab21420933ecb516",
  "source_branch": "ddd",
  "source_project_id": "3e1f6634946144c2b1ccb46fb8152b8f",
  "source_repository": {
    "archived": false,
    "created_at": "2024-11-30T17:46:46+08:00",
    "description": "ddd",
    "develop_mode": "normal",
    "http_url_to_repo": "https://example.com/3e1f6634946144c2b1ccb46fb8152b8f/dddd.git",
    "id": 2111983939,
    "is_kia": false,
    "moderation_result": true,
    "name": "dddd",
    "name_with_namespace": "3e1f6634946144c2b1ccb46fb8152b8f / dddd",
    "path": "dddd",
    "path_with_namespace": "3e1f6634946144c2b1ccb46fb8152b8f/dddd",
    "project_id": "3e1f6634946144c2b1ccb46fb8152b8f",
    "project_name": null,
    "readme_url": null,
    "ssh_url_to_repo": "git@example.com:3e1f6634946144c2b1ccb46fb8152b8f/dddd.git",
    "updated_at": "2024-11-30T17:46:46+08:00",
    "web_url": "https://example.com/3e1f6634946144c2b1ccb46fb8152b8f/dddd"
  },
  "source_repository_id": 2111983939,
  "squash": false,
  "squash_commit_message": null,
  "state": "opened",
  "subscribed": true,
  "target_branch": "master",
  "target_project_id": "3e1f6634946144c2b1ccb46fb8152b8f",
  "target_repository": {
    "archived": false,
    "created_at": "2024-11-30T17:46:46+08:00",
    "description": "ddd",
    "develop_mode": "normal",
    "http_url_to_repo": "https://example.com/3e1f6634946144c2b1ccb46fb8152b8f/dddd.git",
    "id": 2111983939,
    "is_kia": false,
    "moderation_result": true,
    "name": "dddd",
    "name_with_namespace": "3e1f6634946144c2b1ccb46fb8152b8f / dddd",
    "path": "dddd",
    "path_with_namespace": "3e1f6634946144c2b1ccb46fb8152b8f/dddd",
    "project_id": "3e1f6634946144c2b1ccb46fb8152b8f",
    "project_name": null,
    "readme_url": null,
    "ssh_url_to_repo": "git@example.com:3e1f6634946144c2b1ccb46fb8152b8f/dddd.git",
    "updated_at": "2024-11-30T17:46:46+08:00",
    "web_url": "https://example.com/3e1f6634946144c2b1ccb46fb8152b8f/dddd"
  },
  "target_repository_id": 2111983939,
  "title": "新建文件 d",
  "topic": null,
  "updated_at": "2025-03-06T17:43:39+08:00",
  "user_notes_count": 0,
  "web_url": "https://example.com/********/2111983939/1/mergedetail?source=ddd\u0026target=master",
  "work_in_progress": false
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "CH.00000002",
  "error_msg": "认证信息无法识别"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "CH.00402000",
  "error_msg": "该仓库不存在,请检查后重试。"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
