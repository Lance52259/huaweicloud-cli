# CreateMergeRequestDiscussion

创建合并请求检视意见

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`POST /v4/repositories/{{repository_id}}/merge-requests/{{merge_request_iid}}/discussions`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsRepo CreateMergeRequestDiscussion/v4 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo CreateMergeRequestDiscussion/v4 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "assignee_id": "string",
    "body": "string",
    "line_types": "new",
    "position": {
      "base_sha": "string",
      "head_sha": "string",
      "new_line": 0,
      "new_path": "string",
      "old_line": 0,
      "old_path": "string",
      "position_type": "string",
      "start_sha": "string"
    },
    "proposer_id": "string",
    "review_categories": "string",
    "review_modules": "string",
    "severity": "suggestion"
  },
  "path": {
    "merge_request_iid": 1,
    "repository_id": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsRepo CreateMergeRequestDiscussion/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  id
    string    **参数解释：**
    检视意见id(主评论和回复共用)。
  individual_note
    boolean    **参数解释：**
    个人检视意见(不需要解决)。
  notes.[N].id
    integer    **参数解释：**
    评论id(主评论和回复不共用)。
  notes.[N].type
    string    **参数解释：**
    评论类型。
    **取值范围：**
    - DiscussionNote: 需要解决的关联代码行的评论。
    - DiffNote: 一般。
  notes.[N].body
    string    **参数解释：**
    评论内容。
  notes.[N].author.id
    integer    **参数解释：**
    用户id。
  notes.[N].author.name
    string    **参数解释：**
    用户名称。
  notes.[N].author.username
    string    **参数解释：**
    用户名。
  notes.[N].author.state
    string    **参数解释：**
    用户状态。
    **取值范围：**
    - active: 可用账户。
    - blocked: 被锁定用户。
    - error: 未查询到该用户。
  notes.[N].author.service_license_status
    integer    服务级权限状态 0：停用 1：启用
  notes.[N].author.avatar_url
    string    用户头像url
  notes.[N].author.avatar_path
    string    用户头像路径
  notes.[N].author.email
    string    用户邮箱
  notes.[N].author.name_cn
    string    用户中文名称
  notes.[N].author.web_url
    string    用户个人首页
  notes.[N].author.nick_name
    string    用户昵称
  notes.[N].author.tenant_name
    string    租户名称
  notes.[N].author.error_message
    string    **参数解释：**
    部分查询接口校验到传参里的用户权限不足或不存在时，返回该用户但该字段不为空用于提示。
  notes.[N].created_at
    string    **参数解释：**
    创建时间。
  notes.[N].updated_at
    string    **参数解释：**
    更新时间。
  notes.[N].system
    boolean    **参数解释：**
    是否为系统添加的。
  notes.[N].noteable_id
    integer    **参数解释：**
    合并请求id或issue id。
  notes.[N].noteable_type
    string    **参数解释：**
    意见类型。
    **取值范围：**
    - MergeRequest: 合并请求下提的检视意见。
    - Commit: 代码页或提交记录下提的检视意见。
  notes.[N].commit_id
    string    **参数解释：**
    提交记录id(源自合并请求下的评论commit_id为null，源自commit的评论才有值)。
    **约束限制：**
    不涉及。
    **取值范围：**
    长度为40的sha1字符串。
    **默认取值：**
    不涉及。
  notes.[N].resolvable
    boolean    **参数解释：**
    是否需要解决。
  notes.[N].is_reply
    boolean    **参数解释：**
    是否为回复。
  notes.[N].resolved_by.id
    integer    **参数解释：**
    用户id。
  notes.[N].resolved_by.name
    string    **参数解释：**
    用户名称。
  notes.[N].resolved_by.username
    string    **参数解释：**
    用户名。
  notes.[N].resolved_by.state
    string    **参数解释：**
    用户状态。
    **取值范围：**
    - active: 可用账户。
    - blocked: 被锁定用户。
    - error: 未查询到该用户。
  notes.[N].resolved_by.service_license_status
    integer    服务级权限状态 0：停用 1：启用
  notes.[N].resolved_by.avatar_url
    string    用户头像url
  notes.[N].resolved_by.avatar_path
    string    用户头像路径
  notes.[N].resolved_by.email
    string    用户邮箱
  notes.[N].resolved_by.name_cn
    string    用户中文名称
  notes.[N].resolved_by.web_url
    string    用户个人首页
  notes.[N].resolved_by.nick_name
    string    用户昵称
  notes.[N].resolved_by.tenant_name
    string    租户名称
  notes.[N].resolved_by.error_message
    string    **参数解释：**
    部分查询接口校验到传参里的用户权限不足或不存在时，返回该用户但该字段不为空用于提示。
  notes.[N].noteable_iid
    integer    **参数解释：**
    合并请求iid或issue iid。
  notes.[N].discussion_id
    string    **参数解释：**
    检视意见id(主评论和回复共用)。
  notes.[N].repository
    string    **参数解释：**
    仓库路径。
  notes.[N].diff_file
    string    **参数解释：**
    关联代码行所在文件的文件名。
  notes.[N].diff
    string    **参数解释：**
    关联代码行的代码片段。
  notes.[N].archived
    boolean    **参数解释：**
    是否已归档。
  notes.[N].review_categories
    string    **参数解释：**
    意见分类key。
  notes.[N].review_categories_cn
    string    **参数解释：**
    意见分类中文名。
  notes.[N].review_categories_en
    string    **参数解释：**
    合并请求版本信息。
  notes.[N].review_modules
    string    **参数解释：**
    合并请求版本信息。
  notes.[N].severity
    string    **参数解释：**
    严重程度key。
  notes.[N].severity_cn
    string    **参数解释：**
    严重程度中文。
    **约束限制：**
    - 建议
    - 一般
    - 严重
    - 致命
  notes.[N].severity_en
    string    **参数解释：**
    严重程度英文。
  notes.[N].file_path
    string    **参数解释：**
    文件路径(弃用)。
  notes.[N].line
    string    **参数解释：**
    行号(弃用)。
  notes.[N].assignee.id
    integer    **参数解释：**
    用户id。
  notes.[N].assignee.name
    string    **参数解释：**
    用户名称。
  notes.[N].assignee.username
    string    **参数解释：**
    用户名。
  notes.[N].assignee.state
    string    **参数解释：**
    用户状态。
    **取值范围：**
    - active: 可用账户。
    - blocked: 被锁定用户。
    - error: 未查询到该用户。
  notes.[N].assignee.service_license_status
    integer    服务级权限状态 0：停用 1：启用
  notes.[N].assignee.avatar_url
    string    用户头像url
  notes.[N].assignee.avatar_path
    string    用户头像路径
  notes.[N].assignee.email
    string    用户邮箱
  notes.[N].assignee.name_cn
    string    用户中文名称
  notes.[N].assignee.web_url
    string    用户个人首页
  notes.[N].assignee.nick_name
    string    用户昵称
  notes.[N].assignee.tenant_name
    string    租户名称
  notes.[N].assignee.error_message
    string    **参数解释：**
    部分查询接口校验到传参里的用户权限不足或不存在时，返回该用户但该字段不为空用于提示。
  notes.[N].proposer.id
    integer    **参数解释：**
    用户id。
  notes.[N].proposer.name
    string    **参数解释：**
    用户名称。
  notes.[N].proposer.username
    string    **参数解释：**
    用户名。
  notes.[N].proposer.state
    string    **参数解释：**
    用户状态。
    **取值范围：**
    - active: 可用账户。
    - blocked: 被锁定用户。
    - error: 未查询到该用户。
  notes.[N].proposer.service_license_status
    integer    服务级权限状态 0：停用 1：启用
  notes.[N].proposer.avatar_url
    string    用户头像url
  notes.[N].proposer.avatar_path
    string    用户头像路径
  notes.[N].proposer.email
    string    用户邮箱
  notes.[N].proposer.name_cn
    string    用户中文名称
  notes.[N].proposer.web_url
    string    用户个人首页
  notes.[N].proposer.nick_name
    string    用户昵称
  notes.[N].proposer.tenant_name
    string    租户名称
  notes.[N].proposer.error_message
    string    **参数解释：**
    部分查询接口校验到传参里的用户权限不足或不存在时，返回该用户但该字段不为空用于提示。
  notes.[N].position.base_sha
    string    **参数解释：**
    基础sha值。
  notes.[N].position.start_sha
    string    **参数解释：**
    起始sha值。
  notes.[N].position.head_sha
    string    **参数解释：**
    最新sha值。
  notes.[N].position.old_path
    string    **参数解释：**
    文件旧路径。
  notes.[N].position.new_path
    string    **参数解释：**
    文件新路径。
  notes.[N].position.position_type
    string    **参数解释：**
    文件类型。
  notes.[N].position.old_line
    integer    **参数解释：**
    旧文件行号。
  notes.[N].position.new_line
    integer    **参数解释：**
    新文件行号。
  notes.[N].resolved
    boolean    **参数解释：**
    是否已解决。
  notes.[N].is_outdated
    boolean    **参数解释：**
    是否已过期。
  notes.[N].from_robot
    boolean    **参数解释：**
    是否为AI工具提供的。
  notes.[N].moderation_result
    boolean    **参数解释：**
    内容审核结果。
  notes.[N].moderation_time
    integer    **参数解释：**
    内容审核时间。
  notes.[N].moderation_status
    integer    **参数解释：**
    内容审核状态。
  repository_id
    integer    **参数解释：**
    仓库id。
  noteable_type
    string    **参数解释：**
    意见类型。
    **取值范围：**
    - MergeRequest: 合并请求下提的检视意见。
    - Commit: 代码页或提交记录下提的检视意见。
  commit_id
    string    **参数解释：**
    提交记录id。
  repository_full_path
    string    **参数解释：**
    仓库路径。
  a_mode
    string    **参数解释：**
    文件旧权限(默认100644)。
  b_mode
    string    **参数解释：**
    文件新权限(默认100644)。
  deleted_file
    boolean    **参数解释：**
    是否为删除文件。
  new_file
    boolean    **参数解释：**
    是否为新增文件。
  resolved
    boolean    **参数解释：**
    是否已解决。
  archived
    boolean    **参数解释：**
    是否已归档。
  review_categories
    string    **参数解释：**
    意见分类key。
  review_categories_cn
    string    **参数解释：**
    意见分类中文。
  review_categories_en
    string    **参数解释：**
    意见分类英文。
  review_modules
    string    **参数解释：**
    意见模块。
  severity
    string    **参数解释：**
    严重程度key。
    **取值范围：**
    - suggestion: 建议。
    - minor: 一般。
    - major: 严重。
    - fatal: 致命。
  severity_cn
    string    **参数解释：**
    严重程度中文。
    **取值范围：**
    - 建议
    - 一般
    - 严重
    - 致命
  severity_en
    string    **参数解释：**
    严重程度英文。
    **取值范围：**
    - Suggestion: 建议。
    - Minor: 一般。
    - major: 严重。
    - fatal: 致命。
  assignee.id
    integer    **参数解释：**
    用户id。
  assignee.name
    string    **参数解释：**
    用户名称。
  assignee.username
    string    **参数解释：**
    用户名。
  assignee.state
    string    **参数解释：**
    用户状态。
    **取值范围：**
    - active: 可用账户。
    - blocked: 被锁定用户。
    - error: 未查询到该用户。
  assignee.service_license_status
    integer    服务级权限状态 0：停用 1：启用
  assignee.avatar_url
    string    用户头像url
  assignee.avatar_path
    string    用户头像路径
  assignee.email
    string    用户邮箱
  assignee.name_cn
    string    用户中文名称
  assignee.web_url
    string    用户个人首页
  assignee.nick_name
    string    用户昵称
  assignee.tenant_name
    string    租户名称
  assignee.error_message
    string    **参数解释：**
    部分查询接口校验到传参里的用户权限不足或不存在时，返回该用户但该字段不为空用于提示。
  proposer.id
    integer    **参数解释：**
    用户id。
  proposer.name
    string    **参数解释：**
    用户名称。
  proposer.username
    string    **参数解释：**
    用户名。
  proposer.state
    string    **参数解释：**
    用户状态。
    **取值范围：**
    - active: 可用账户。
    - blocked: 被锁定用户。
    - error: 未查询到该用户。
  proposer.service_license_status
    integer    服务级权限状态 0：停用 1：启用
  proposer.avatar_url
    string    用户头像url
  proposer.avatar_path
    string    用户头像路径
  proposer.email
    string    用户邮箱
  proposer.name_cn
    string    用户中文名称
  proposer.web_url
    string    用户个人首页
  proposer.nick_name
    string    用户昵称
  proposer.tenant_name
    string    租户名称
  proposer.error_message
    string    **参数解释：**
    部分查询接口校验到传参里的用户权限不足或不存在时，返回该用户但该字段不为空用于提示。
  merge_request_version_params.diff_id
    integer    **参数解释：**
    版本id(由合并请求id和sha值共同组成)。
  merge_request_version_params.start_sha
    string    **参数解释：**
    起始sha值。
  merge_request_version_params.commit_id
    string    **参数解释：**
    提交记录id。
  diff_file
    string    **参数解释：**
    变更页检视意见的代码片段。
  added_lines
    integer    **参数解释：**
    检视意见所在文件的新增行数量。
  removed_lines
    integer    **参数解释：**
    检视意见所在文件的删除行数量。
```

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
