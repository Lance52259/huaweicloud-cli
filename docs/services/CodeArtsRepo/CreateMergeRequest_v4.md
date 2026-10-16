# CreateMergeRequest

创建合并请求

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`POST /v4/repositories/{{repository_id}}/merge-requests`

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
  --source_branch
    required    string    body    源分支
  --target_branch
    required    string    body    目标分支
  --title
    required    string    body    合并请求标题
  --approval_approvers_ids
    optional    string    body    审核人ids，使用逗号分隔
  --approval_reviewer_ids
    optional    string    body    审核模式检视人ids，使用逗号分隔
  --assignee_ids
    optional    string    body    合并人ids，使用逗号分隔
  --description
    optional    string    body    合并请求描述
  --force_remove_source_branch
    optional    boolean    body    合入后自动删除源分支
  --is_use_temp_branch
    optional    boolean    body    使用临时分支创建合并请求
  --labels
    optional    object    body    标签名称，使用逗号分隔
  --milestone_id
    optional    integer    body    里程碑id
  --only_assignee_can_merge
    optional    boolean    body    只有合并人允许合入
  --reviewer_ids
    optional    string    body    打分模式评审人ids，使用逗号分隔
  --squash
    optional    boolean    body    压缩合并
  --squash_commit_message
    optional    string    body    压缩合并信息
  --target_repository_id
    optional    integer    body    目标仓库id
  --work_item_ids.[N]
    optional    array<string>    body    e2e单号
```

## 请求示例

1. 执行 `hcloud CodeArtsRepo CreateMergeRequest/v4 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo CreateMergeRequest/v4 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "approval_approvers_ids": "value",
    "approval_reviewer_ids": "value",
    "assignee_ids": "value",
    "description": "value",
    "force_remove_source_branch": true,
    "is_use_temp_branch": true,
    "labels": "value",
    "milestone_id": 1,
    "only_assignee_can_merge": true,
    "reviewer_ids": "value",
    "source_branch": "value",
    "squash": true,
    "squash_commit_message": "value",
    "target_branch": "value",
    "target_repository_id": 1,
    "title": "value",
    "work_item_ids": [
      {}
    ]
  },
  "path": {
    "repository_id": 1
  }
}
```

```bash
hcloud CodeArtsRepo CreateMergeRequest/v4 --cli-profile=profileName --cli-jsonInput=request.json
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
  "author": {
    "avatar_url": null,
    "id": 1130646,
    "name": "example_name",
    "nick_name": "example_name",
    "state": "active",
    "tenant_name": "example_name",
    "username": "7806db92698840d794a70e53e1295cb7",
    "web_url": "https://example.com/7806db92698840d794a70e53e1295cb7"
  },
  "codecheck_defect_count": 0,
  "codecheck_state": 7,
  "created_at": "2024-08-14T14:17:39+08:00",
  "description": "merge \\asfd\\ into \\master\\\\n更新 README.md",
  "devcloud_source_branch": "asfd",
  "diverged_commits_count": 0,
  "force_remove_source_branch": false,
  "id": 1242586,
  "iid": 1,
  "is_source_branch_exist": true,
  "is_source_branch_protected": false,
  "is_use_temp_branch": false,
  "labels": [],
  "merge_request_assignee_list": [],
  "merge_request_diff": {
    "added_lines": 1,
    "base_commit_sha": "cdb34fb2431d57aaf6701b4026425acde1d8a84c",
    "commits_count": 1,
    "created_at": "2024-08-14T14:17:39+08:00",
    "external_diff": "diff-1286204",
    "external_diff_store": 1,
    "head_commit_sha": "2032553aab2bbe1855687885da9165412b3fa3a4",
    "id": 1286204,
    "merge_request_id": 1242586,
    "real_size": 1,
    "removed_lines": 1,
    "start_commit_sha": "cdb34fb2431d57aaf6701b4026425acde1d8a84c",
    "state": "collected",
    "stored_externally": true,
    "updated_at": "2024-08-14T14:17:39+08:00"
  },
  "merge_request_related_work_items": [],
  "merge_request_review_count": 0,
  "merge_request_reviewer_list": [],
  "merge_request_reviewers_count": 0,
  "merge_request_type": "MergeRequest",
  "merge_status": "can_be_merged",
  "merge_when_build_succeeds": false,
  "moderation_result": true,
  "moderation_status": 0,
  "moderation_time": 0,
  "notes": 0,
  "review_mode": "approval",
  "sha": "2032553aab2bbe1855687885da9165412b3fa3a4",
  "source_branch": "asfd",
  "source_project_id": "07c8683c4bb0445393c5eab0ea354003",
  "source_repository": {
    "archived": false,
    "created_at": "2024-08-05T11:32:27+08:00",
    "description": null,
    "develop_mode": "normal",
    "http_url_to_repo": "https://example.com/07c8683c4bb0445393c5eab0ea354003/mr_test.git",
    "id": 2663641,
    "is_kia": false,
    "moderation_result": true,
    "name": "mr_test",
    "name_with_namespace": "07c8683c4bb0445393c5eab0ea354003 / mr_test",
    "path": "mr_test",
    "path_with_namespace": "07c8683c4bb0445393c5eab0ea354003/mr_test",
    "project_id": "07c8683c4bb0445393c5eab0ea354003",
    "project_name": "sll_test",
    "ssh_url_to_repo": "git@example.com:07c8683c4bb0445393c5eab0ea354003/mr_test.git",
    "updated_at": "2024-08-05T11:32:27+08:00",
    "web_url": "https://example.com/07c8683c4bb0445393c5eab0ea354003/mr_test"
  },
  "source_repository_id": 2663641,
  "squash": false,
  "state": "opened",
  "subscribed": true,
  "target_branch": "master",
  "target_project_id": "07c8683c4bb0445393c5eab0ea354003",
  "target_repository": {
    "archived": false,
    "created_at": "2024-08-05T11:32:27+08:00",
    "description": null,
    "develop_mode": "normal",
    "http_url_to_repo": "https://example.com/07c8683c4bb0445393c5eab0ea354003/mr_test.git",
    "id": 2663641,
    "is_kia": false,
    "moderation_result": true,
    "name": "mr_test",
    "name_with_namespace": "07c8683c4bb0445393c5eab0ea354003 / mr_test",
    "path": "mr_test",
    "path_with_namespace": "07c8683c4bb0445393c5eab0ea354003/mr_test",
    "project_id": "07c8683c4bb0445393c5eab0ea354003",
    "project_name": "sll_test",
    "ssh_url_to_repo": "git@example.com:07c8683c4bb0445393c5eab0ea354003/mr_test.git",
    "updated_at": "2024-08-05T11:32:27+08:00",
    "web_url": "https://example.com/07c8683c4bb0445393c5eab0ea354003/mr_test"
  },
  "target_repository_id": 2663641,
  "title": "更新 README.md",
  "updated_at": "2025-01-06T15:38:31+08:00",
  "user_notes_count": 0,
  "web_url": "https://example.com/********/2663641/1/mergedetail?source\\u003dasfd\\u0026target\\u003dmaster",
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
