# ListMergeRequestSystemNotes

获取合并请求动态列表

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/repositories/{{repository_id}}/merge-requests/{{merge_request_iid}}/system-notes`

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
  --limit
    optional    integer    query    **参数解释：**
    返回数量。
  --offset
    optional    integer    query    **参数解释：**
    偏移量，从0开始。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsRepo ListMergeRequestSystemNotes/v4 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo ListMergeRequestSystemNotes/v4 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "merge_request_iid": 1,
    "repository_id": 1
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsRepo ListMergeRequestSystemNotes/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].id
    integer    **参数解释：**
    评论id(主评论和回复不共用)。
  [N].type
    string    **参数解释：**
    评论类型。
    **取值范围：**
    - DiscussionNote: 需要解决的关联代码行的评论。
    - DiffNote: 一般。
  [N].body
    string    **参数解释：**
    评论内容。
  [N].author.id
    integer    **参数解释：**
    用户id。
  [N].author.name
    string    **参数解释：**
    用户名称。
  [N].author.username
    string    **参数解释：**
    用户名。
  [N].author.state
    string    **参数解释：**
    用户状态。
    **取值范围：**
    - active: 可用账户。
    - blocked: 被锁定用户。
    - error: 未查询到该用户。
  [N].author.service_license_status
    integer    服务级权限状态 0：停用 1：启用
  [N].author.avatar_url
    string    用户头像url
  [N].author.avatar_path
    string    用户头像路径
  [N].author.email
    string    用户邮箱
  [N].author.name_cn
    string    用户中文名称
  [N].author.web_url
    string    用户个人首页
  [N].author.nick_name
    string    用户昵称
  [N].author.tenant_name
    string    租户名称
  [N].author.error_message
    string    **参数解释：**
    部分查询接口校验到传参里的用户权限不足或不存在时，返回该用户但该字段不为空用于提示。
  [N].created_at
    string    **参数解释：**
    创建时间。
  [N].updated_at
    string    **参数解释：**
    更新时间。
  [N].system
    boolean    **参数解释：**
    是否为系统添加的。
  [N].noteable_id
    integer    **参数解释：**
    合并请求id或issue id。
  [N].noteable_type
    string    **参数解释：**
    意见类型。
    **取值范围：**
    - MergeRequest: 合并请求下提的检视意见。
    - Commit: 代码页或提交记录下提的检视意见。
  [N].commit_id
    string    **参数解释：**
    提交记录id(源自合并请求下的评论commit_id为null，源自commit的评论才有值)。
    **约束限制：**
    不涉及。
    **取值范围：**
    长度为40的sha1字符串。
    **默认取值：**
    不涉及。
  [N].resolvable
    boolean    **参数解释：**
    是否需要解决。
  [N].is_reply
    boolean    **参数解释：**
    是否为回复。
  [N].resolved_by.id
    integer    **参数解释：**
    用户id。
  [N].resolved_by.name
    string    **参数解释：**
    用户名称。
  [N].resolved_by.username
    string    **参数解释：**
    用户名。
  [N].resolved_by.state
    string    **参数解释：**
    用户状态。
    **取值范围：**
    - active: 可用账户。
    - blocked: 被锁定用户。
    - error: 未查询到该用户。
  [N].resolved_by.service_license_status
    integer    服务级权限状态 0：停用 1：启用
  [N].resolved_by.avatar_url
    string    用户头像url
  [N].resolved_by.avatar_path
    string    用户头像路径
  [N].resolved_by.email
    string    用户邮箱
  [N].resolved_by.name_cn
    string    用户中文名称
  [N].resolved_by.web_url
    string    用户个人首页
  [N].resolved_by.nick_name
    string    用户昵称
  [N].resolved_by.tenant_name
    string    租户名称
  [N].resolved_by.error_message
    string    **参数解释：**
    部分查询接口校验到传参里的用户权限不足或不存在时，返回该用户但该字段不为空用于提示。
  [N].noteable_iid
    integer    **参数解释：**
    合并请求iid或issue iid。
  [N].discussion_id
    string    **参数解释：**
    检视意见id(主评论和回复共用)。
  [N].repository
    string    **参数解释：**
    仓库路径。
  [N].diff_file
    string    **参数解释：**
    关联代码行所在文件的文件名。
  [N].diff
    string    **参数解释：**
    关联代码行的代码片段。
  [N].archived
    boolean    **参数解释：**
    是否已归档。
  [N].review_categories
    string    **参数解释：**
    意见分类key。
  [N].review_categories_cn
    string    **参数解释：**
    意见分类中文名。
  [N].review_categories_en
    string    **参数解释：**
    合并请求版本信息。
  [N].review_modules
    string    **参数解释：**
    合并请求版本信息。
  [N].severity
    string    **参数解释：**
    严重程度key。
  [N].severity_cn
    string    **参数解释：**
    严重程度中文。
    **约束限制：**
    - 建议
    - 一般
    - 严重
    - 致命
  [N].severity_en
    string    **参数解释：**
    严重程度英文。
  [N].file_path
    string    **参数解释：**
    文件路径(弃用)。
  [N].line
    string    **参数解释：**
    行号(弃用)。
  [N].assignee.id
    integer    **参数解释：**
    用户id。
  [N].assignee.name
    string    **参数解释：**
    用户名称。
  [N].assignee.username
    string    **参数解释：**
    用户名。
  [N].assignee.state
    string    **参数解释：**
    用户状态。
    **取值范围：**
    - active: 可用账户。
    - blocked: 被锁定用户。
    - error: 未查询到该用户。
  [N].assignee.service_license_status
    integer    服务级权限状态 0：停用 1：启用
  [N].assignee.avatar_url
    string    用户头像url
  [N].assignee.avatar_path
    string    用户头像路径
  [N].assignee.email
    string    用户邮箱
  [N].assignee.name_cn
    string    用户中文名称
  [N].assignee.web_url
    string    用户个人首页
  [N].assignee.nick_name
    string    用户昵称
  [N].assignee.tenant_name
    string    租户名称
  [N].assignee.error_message
    string    **参数解释：**
    部分查询接口校验到传参里的用户权限不足或不存在时，返回该用户但该字段不为空用于提示。
  [N].proposer.id
    integer    **参数解释：**
    用户id。
  [N].proposer.name
    string    **参数解释：**
    用户名称。
  [N].proposer.username
    string    **参数解释：**
    用户名。
  [N].proposer.state
    string    **参数解释：**
    用户状态。
    **取值范围：**
    - active: 可用账户。
    - blocked: 被锁定用户。
    - error: 未查询到该用户。
  [N].proposer.service_license_status
    integer    服务级权限状态 0：停用 1：启用
  [N].proposer.avatar_url
    string    用户头像url
  [N].proposer.avatar_path
    string    用户头像路径
  [N].proposer.email
    string    用户邮箱
  [N].proposer.name_cn
    string    用户中文名称
  [N].proposer.web_url
    string    用户个人首页
  [N].proposer.nick_name
    string    用户昵称
  [N].proposer.tenant_name
    string    租户名称
  [N].proposer.error_message
    string    **参数解释：**
    部分查询接口校验到传参里的用户权限不足或不存在时，返回该用户但该字段不为空用于提示。
  [N].position.base_sha
    string    **参数解释：**
    基础sha值。
  [N].position.start_sha
    string    **参数解释：**
    起始sha值。
  [N].position.head_sha
    string    **参数解释：**
    最新sha值。
  [N].position.old_path
    string    **参数解释：**
    文件旧路径。
  [N].position.new_path
    string    **参数解释：**
    文件新路径。
  [N].position.position_type
    string    **参数解释：**
    文件类型。
  [N].position.old_line
    integer    **参数解释：**
    旧文件行号。
  [N].position.new_line
    integer    **参数解释：**
    新文件行号。
  [N].resolved
    boolean    **参数解释：**
    是否已解决。
  [N].is_outdated
    boolean    **参数解释：**
    是否已过期。
  [N].from_robot
    boolean    **参数解释：**
    是否为AI工具提供的。
  [N].moderation_result
    boolean    **参数解释：**
    内容审核结果。
  [N].moderation_time
    integer    **参数解释：**
    内容审核时间。
  [N].moderation_status
    integer    **参数解释：**
    内容审核状态。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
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
    "commit_id": null,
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
]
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
