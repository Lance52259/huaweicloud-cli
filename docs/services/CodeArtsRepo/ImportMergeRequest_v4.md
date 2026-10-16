# ImportMergeRequest

导入合并请求

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`POST /v4/repositories/{{repository_id}}/import-merge-requests`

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
  --diff_refs.[N].base_sha
    required    string    body    合并请求中原分支与目标分支的共同基准点
  --diff_refs.[N].head_sha
    required    string    body    合并请求中原分支指向的提交点
  --diff_refs.[N].start_sha
    required    string    body    合并请求中，从共同基准点开始到原分支方向的第一个提交点
  --iid
    required    integer    body    合并请求iid
  --source_branch
    required    string    body    源分支
  --source_uniq_key
    required    string    body    导入唯一标识
  --state
    required    string    body    状态
  --target_branch
    required    string    body    目标分支
  --target_repository_id
    required    string    body    目标仓库
  --approvers.[N].accept
    optional    boolean    body    是否接纳
  --approvers.[N].approver_id
    optional    integer    body    审核人id
  --approvers.[N].code_owner
    optional    boolean    body    代码所有者
  --author_id
    optional    integer    body    作者id
  --branch_is_deleted
    optional    boolean    body    源分支是否被删除
  --closed_at
    optional    string    body    关闭时间
  --created_at
    optional    string    body    创建时间
  --description
    optional    string    body    描述
  --fork
    optional    boolean    body    源合并请求是否是fork合并请求
  --import_source_from
    optional    string    body    导入来源
  --labels
    optional    object    body    标签
  --merged_at
    optional    string    body    合并时间
  --remove_source_branch
    optional    boolean    body    合并mr后删除源分支
  --squash
    optional    boolean    body    squash合并
  --title
    optional    string    body    标题
  --updated_at
    optional    string    body    更新时间
```

## 请求示例

1. 执行 `hcloud CodeArtsRepo ImportMergeRequest/v4 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo ImportMergeRequest/v4 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "approvers": [
      {
        "accept": true,
        "approver_id": 1,
        "code_owner": true
      }
    ],
    "author_id": 1,
    "branch_is_deleted": true,
    "closed_at": "value",
    "created_at": "value",
    "description": "value",
    "diff_refs": [
      {
        "base_sha": "value",
        "head_sha": "value",
        "start_sha": "value"
      }
    ],
    "fork": true,
    "iid": 1,
    "import_source_from": "value",
    "labels": "value",
    "merged_at": "value",
    "remove_source_branch": true,
    "source_branch": "value",
    "source_uniq_key": "value",
    "squash": true,
    "state": "value",
    "target_branch": "value",
    "target_repository_id": "value",
    "title": "value",
    "updated_at": "value"
  },
  "path": {
    "repository_id": 1
  }
}
```

```bash
hcloud CodeArtsRepo ImportMergeRequest/v4 --cli-profile=profileName --cli-jsonInput=request.json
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
  "updated_at": "2025-03-06T17:43:39+08:00",
  "user_notes_count": 0,
  "web_url": "https://example.com/********/2111983939/1/mergedetail?source=ddd\u0026target=master",
  "work_in_progress": false
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "DEV.00000003",
  "error_msg": "认证信息过期"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
