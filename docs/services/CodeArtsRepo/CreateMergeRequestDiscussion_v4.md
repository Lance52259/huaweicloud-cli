# CreateMergeRequestDiscussion

创建合并请求检视意见

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`POST /v4/repositories/{{repository_id}}/merge-requests/{{merge_request_iid}}/discussions`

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
  --body
    required    string    body    **参数解释：**
    评论内容。
  --assignee_id
    optional    string    body    **参数解释：**
    检视意见指派人id。
  --line_types
    optional    string    body    **参数解释：**
    检视意见所在行类型(代码行评论需要)。
  --position.base_sha
    optional    string    body    **参数解释：**
    基础sha值。
  --position.head_sha
    optional    string    body    **参数解释：**
    最新sha值。
  --position.new_line
    optional    integer    body    **参数解释：**
    新文件行号。
  --position.new_path
    optional    string    body    **参数解释：**
    文件新路径。
  --position.old_line
    optional    integer    body    **参数解释：**
    旧文件行号。
  --position.old_path
    optional    string    body    **参数解释：**
    文件旧路径。
  --position.position_type
    optional    string    body    **参数解释：**
    文件类型。
  --position.start_sha
    optional    string    body    **参数解释：**
    起始sha值。
  --proposer_id
    optional    string    body    **参数解释：**
    检视人。
  --review_categories
    optional    string    body    **参数解释：**
    检视意见分类。
  --review_modules
    optional    string    body    **参数解释：**
    检视意见模块。
  --severity
    optional    string    body    **参数解释：**
    检视意见严重程度。
```

## 请求示例

1. 执行 `hcloud CodeArtsRepo CreateMergeRequestDiscussion/v4 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo CreateMergeRequestDiscussion/v4 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "assignee_id": "value",
    "body": "value",
    "line_types": "value",
    "position": {
      "base_sha": "value",
      "head_sha": "value",
      "new_line": 1,
      "new_path": "value",
      "old_line": 1,
      "old_path": "value",
      "position_type": "value",
      "start_sha": "value"
    },
    "proposer_id": "value",
    "review_categories": "value",
    "review_modules": "value",
    "severity": "value"
  },
  "path": {
    "merge_request_iid": 1,
    "repository_id": 1
  }
}
```

```bash
hcloud CodeArtsRepo CreateMergeRequestDiscussion/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "a_mode": 100644,
  "added_lines": 1,
  "archived": false,
  "assignee": {
    "avatar_url": null,
    "email": "7806db92698840d794a70e53e1295cb7@example.com",
    "error_message": null,
    "id": 1130646,
    "name": "example_name",
    "name_cn": "example_name",
    "nick_name": "example_name",
    "service_license_status": 1,
    "state": "active",
    "tenant_name": "example_name",
    "username": "7806db92698840d794a70e53e1295cb7",
    "web_url": "https://example.com/7806db92698840d794a70e53e1295cb7"
  },
  "b_mode": 100644,
  "deleted_file": false,
  "diff_file": "@@ -20 +11 @@\\n\\\\ No newline at end of file\\n+# mr_test\\n",
  "id": "3da6d31d0b3d426de6b183d604de50b6b972d87c",
  "individual_note": false,
  "merge_request_version_params": {},
  "new_file": false,
  "noteable_type": "MergeRequest",
  "notes": [
    {
      "archived": false,
      "assignee": {
        "avatar_url": null,
        "email": "7806db92698840d794a70e53e1295cb7@example.com",
        "id": 1130646,
        "name": "example_name",
        "name_cn": "example_name",
        "nick_name": "example_name",
        "state": "active",
        "tenant_name": "example_name",
        "username": "7806db92698840d794a70e53e1295cb7",
        "web_url": "https://example.com/7806db92698840d794a70e53e1295cb7"
      },
      "author": {
        "avatar_url": null,
        "email": "7806db92698840d794a70e53e1295cb7@example.com",
        "id": 1130646,
        "name": "example_name",
        "name_cn": "example_name",
        "nick_name": "example_name",
        "state": "active",
        "tenant_name": "example_name",
        "username": "7806db92698840d794a70e53e1295cb7",
        "web_url": "https://example.com/7806db92698840d794a70e53e1295cb7"
      },
      "body": "test",
      "created_at": "2025-01-06T14:54:43+08:00",
      "diff": "@@ -20 +11 @@\\n\\\\ No newline at end of file\\n+# mr_test\\n",
      "diff_file": "README.md",
      "discussion_id": "3da6d31d0b3d426de6b183d604de50b6b972d87c",
      "from_robot": false,
      "id": 1399939,
      "is_outdated": false,
      "is_reply": false,
      "moderation_result": true,
      "moderation_status": 0,
      "moderation_time": 1736146483268,
      "noteable_id": 1242586,
      "noteable_iid": 1,
      "noteable_type": "MergeRequest",
      "position": {
        "base_sha": "cdb34fb2431d57aaf6701b4026425acde1d8a84c",
        "head_sha": "2032553aab2bbe1855687885da9165412b3fa3a4",
        "new_line": 1,
        "new_path": "README.md",
        "old_path": "README.md",
        "position_type": "text",
        "start_sha": "cdb34fb2431d57aaf6701b4026425acde1d8a84c"
      },
      "proposer": {
        "avatar_url": null,
        "email": "7806db92698840d794a70e53e1295cb7@example.com",
        "id": 1130646,
        "name": "example_name",
        "name_cn": "example_name",
        "nick_name": "example_name",
        "state": "active",
        "tenant_name": "example_name",
        "username": "7806db92698840d794a70e53e1295cb7",
        "web_url": "https://example.com/7806db92698840d794a70e53e1295cb7"
      },
      "repository": "07c8683c4bb0445393c5eab0ea354003/mr_test",
      "resolvable": true,
      "resolved": false,
      "review_categories_cn": null,
      "review_categories_en": null,
      "severity": "suggestion",
      "severity_cn": "建议",
      "severity_en": "Suggestion",
      "system": false,
      "type": "DiffNote",
      "updated_at": "2025-01-06T14:54:43+08:00"
    }
  ],
  "proposer": {
    "avatar_url": null,
    "email": "7806db92698840d794a70e53e1295cb7@example.com",
    "error_message": null,
    "id": 1130646,
    "name": "example_name",
    "name_cn": "example_name",
    "nick_name": "example_name",
    "service_license_status": 1,
    "state": "active",
    "tenant_name": "example_name",
    "username": "7806db92698840d794a70e53e1295cb7",
    "web_url": "https://example.com/7806db92698840d794a70e53e1295cb7"
  },
  "removed_lines": 1,
  "repository_full_path": "07c8683c4bb0445393c5eab0ea354003/mr_test",
  "repository_id": 2663641,
  "resolved": false,
  "review_categories_cn": null,
  "review_categories_en": null,
  "severity": "suggestion",
  "severity_cn": "建议",
  "severity_en": "Suggestion"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "DEV.00000003",
  "error_msg": "认证信息过期"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "CH.004403",
  "error_msg": "您没有操作权限，请升级权限后重试。"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
