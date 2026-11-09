# ListCommitDiscussions

获取代码页单个提交下检视意见列表

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/repositories/{{repository_id}}/commits/{{sha}}/discussions`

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
  --sha
    required    string    path    **参数解释：**
    提交ID。
  --limit
    optional    integer    query    **参数解释：**
    返回数量。
  --offset
    optional    integer    query    **参数解释：**
    偏移量，从0开始。
  --sort
    optional    string    query    **参数解释：**
    检视意见返回排序
    - asc 按创建时间正序返回
    - desc 按创建时间倒序返回
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsRepo ListCommitDiscussions/v4 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo ListCommitDiscussions/v4 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "repository_id": 1,
    "sha": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "sort": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsRepo ListCommitDiscussions/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].id
    string    **参数解释：**
    检视意见id(主评论和回复共用)。
  [N].individual_note
    boolean    **参数解释：**
    个人检视意见(不需要解决)。
  [N].notes.[N].id
    integer    **参数解释：**
    评论id(主评论和回复不共用)。
  [N].notes.[N].noteable_type
    string    **参数解释：**
    意见类型。
  [N].notes.[N].commit_id
    string    **参数解释：**
    提交记录id。
  [N].notes.[N].discussion_id
    string    **参数解释：**
    检视意见id(主评论和回复共用)。
  [N].notes.[N].type
    string    **参数解释：**
    类型(普通评论、需要解决的普通评论、需要解决的关联代码行的评论)。
  [N].notes.[N].body
    string    **参数解释：**
    评论内容。
  [N].notes.[N].diff_file
    string    **参数解释：**
    关联代码行所在文件的文件名。
  [N].notes.[N].diff
    string    **参数解释：**
    关联代码行的代码片段。
  [N].notes.[N].author.id
    integer    **参数解释：**
    用户id。
  [N].notes.[N].author.name
    string    **参数解释：**
    用户名称。
  [N].notes.[N].author.username
    string    **参数解释：**
    用户名。
  [N].notes.[N].author.state
    string    **参数解释：**
    用户状态。
    **取值范围：**
    - active: 可用账户。
    - blocked: 被锁定用户。
    - error: 未查询到该用户。
  [N].notes.[N].author.service_license_status
    integer    服务级权限状态 0：停用 1：启用
  [N].notes.[N].author.avatar_url
    string    用户头像url
  [N].notes.[N].author.avatar_path
    string    用户头像路径
  [N].notes.[N].author.email
    string    用户邮箱
  [N].notes.[N].author.name_cn
    string    用户中文名称
  [N].notes.[N].author.web_url
    string    用户个人首页
  [N].notes.[N].author.nick_name
    string    用户昵称
  [N].notes.[N].author.tenant_name
    string    租户名称
  [N].notes.[N].author.error_message
    string    **参数解释：**
    部分查询接口校验到传参里的用户权限不足或不存在时，返回该用户但该字段不为空用于提示。
  [N].notes.[N].created_at
    string    **参数解释：**
    创建时间。
  [N].notes.[N].updated_at
    string    **参数解释：**
    更新时间。
  [N].notes.[N].system
    boolean    **参数解释：**
    是否为系统添加的。
  [N].notes.[N].noteable_id
    integer    **参数解释：**
    合并请求id或issue id。
  [N].notes.[N].position.base_sha
    string    **参数解释：**
    基础sha值。
  [N].notes.[N].position.start_sha
    string    **参数解释：**
    起始sha值。
  [N].notes.[N].position.head_sha
    string    **参数解释：**
    最新sha值。
  [N].notes.[N].position.old_path
    string    **参数解释：**
    文件旧路径。
  [N].notes.[N].position.new_path
    string    **参数解释：**
    文件新路径。
  [N].notes.[N].position.position_type
    string    **参数解释：**
    文件类型。
  [N].notes.[N].position.old_line
    integer    **参数解释：**
    旧文件行号。
  [N].notes.[N].position.new_line
    integer    **参数解释：**
    新文件行号。
  [N].notes.[N].resolvable
    boolean    **参数解释：**
    是否需要解决。
  [N].notes.[N].resolved
    boolean    **参数解释：**
    是否已解决。
  [N].notes.[N].resolved_by.id
    integer    **参数解释：**
    用户id。
  [N].notes.[N].resolved_by.name
    string    **参数解释：**
    用户名称。
  [N].notes.[N].resolved_by.username
    string    **参数解释：**
    用户名。
  [N].notes.[N].resolved_by.state
    string    **参数解释：**
    用户状态。
    **取值范围：**
    - active: 可用账户。
    - blocked: 被锁定用户。
    - error: 未查询到该用户。
  [N].notes.[N].resolved_by.service_license_status
    integer    服务级权限状态 0：停用 1：启用
  [N].notes.[N].resolved_by.avatar_url
    string    用户头像url
  [N].notes.[N].resolved_by.avatar_path
    string    用户头像路径
  [N].notes.[N].resolved_by.email
    string    用户邮箱
  [N].notes.[N].resolved_by.name_cn
    string    用户中文名称
  [N].notes.[N].resolved_by.web_url
    string    用户个人首页
  [N].notes.[N].resolved_by.nick_name
    string    用户昵称
  [N].notes.[N].resolved_by.tenant_name
    string    租户名称
  [N].notes.[N].resolved_by.error_message
    string    **参数解释：**
    部分查询接口校验到传参里的用户权限不足或不存在时，返回该用户但该字段不为空用于提示。
  [N].notes.[N].archived
    boolean    **参数解释：**
    是否已归档。
  [N].notes.[N].noteable_iid
    integer    **参数解释：**
    合并请求iid或issue iid。
  [N].notes.[N].review_categories
    string    **参数解释：**
    意见分类key。
  [N].notes.[N].review_categories_cn
    string    **参数解释：**
    意见分类中文名。
  [N].notes.[N].review_categories_en
    string    **参数解释：**
    合并请求版本信息。
  [N].notes.[N].review_modules
    string    **参数解释：**
    合并请求版本信息。
  [N].notes.[N].severity
    string    **参数解释：**
    严重程度key。
  [N].notes.[N].severity_cn
    string    **参数解释：**
    严重程度中文。
    **约束限制：**
    - 建议
    - 一般
    - 严重
    - 致命
  [N].notes.[N].severity_en
    string    **参数解释：**
    严重程度英文。
  [N].notes.[N].file_path
    string    **参数解释：**
    文件路径(弃用)。
  [N].notes.[N].line
    string    **参数解释：**
    行号(弃用)。
  [N].notes.[N].assignee.id
    integer    **参数解释：**
    用户id。
  [N].notes.[N].assignee.name
    string    **参数解释：**
    用户名称。
  [N].notes.[N].assignee.username
    string    **参数解释：**
    用户名。
  [N].notes.[N].assignee.state
    string    **参数解释：**
    用户状态。
    **取值范围：**
    - active: 可用账户。
    - blocked: 被锁定用户。
    - error: 未查询到该用户。
  [N].notes.[N].assignee.service_license_status
    integer    服务级权限状态 0：停用 1：启用
  [N].notes.[N].assignee.avatar_url
    string    用户头像url
  [N].notes.[N].assignee.avatar_path
    string    用户头像路径
  [N].notes.[N].assignee.email
    string    用户邮箱
  [N].notes.[N].assignee.name_cn
    string    用户中文名称
  [N].notes.[N].assignee.web_url
    string    用户个人首页
  [N].notes.[N].assignee.nick_name
    string    用户昵称
  [N].notes.[N].assignee.tenant_name
    string    租户名称
  [N].notes.[N].assignee.error_message
    string    **参数解释：**
    部分查询接口校验到传参里的用户权限不足或不存在时，返回该用户但该字段不为空用于提示。
  [N].notes.[N].proposer.id
    integer    **参数解释：**
    用户id。
  [N].notes.[N].proposer.name
    string    **参数解释：**
    用户名称。
  [N].notes.[N].proposer.username
    string    **参数解释：**
    用户名。
  [N].notes.[N].proposer.state
    string    **参数解释：**
    用户状态。
    **取值范围：**
    - active: 可用账户。
    - blocked: 被锁定用户。
    - error: 未查询到该用户。
  [N].notes.[N].proposer.service_license_status
    integer    服务级权限状态 0：停用 1：启用
  [N].notes.[N].proposer.avatar_url
    string    用户头像url
  [N].notes.[N].proposer.avatar_path
    string    用户头像路径
  [N].notes.[N].proposer.email
    string    用户邮箱
  [N].notes.[N].proposer.name_cn
    string    用户中文名称
  [N].notes.[N].proposer.web_url
    string    用户个人首页
  [N].notes.[N].proposer.nick_name
    string    用户昵称
  [N].notes.[N].proposer.tenant_name
    string    租户名称
  [N].notes.[N].proposer.error_message
    string    **参数解释：**
    部分查询接口校验到传参里的用户权限不足或不存在时，返回该用户但该字段不为空用于提示。
  [N].notes.[N].is_reply
    boolean    **参数解释：**
    是否为回复。
  [N].notes.[N].from_robot
    boolean    **参数解释：**
    是否为AI工具提供的。
  [N].notes.[N].moderation_result
    boolean    **参数解释：**
    内容审核结果。
  [N].notes.[N].moderation_time
    integer    **参数解释：**
    内容审核时间。
  [N].notes.[N].moderation_status
    integer    **参数解释：**
    内容审核状态。
  [N].repository_id
    integer    **参数解释：**
    仓库id。
  [N].noteable_type
    string    **参数解释：**
    意见类型。
  [N].commit_id
    string    **参数解释：**
    提交记录id。
  [N].repository_full_path
    string    **参数解释：**
    仓库路径。
  [N].a_mode
    string    **参数解释：**
    文件旧权限(默认100644)。
  [N].b_mode
    string    **参数解释：**
    文件新权限(默认100644)。
  [N].deleted_file
    boolean    **参数解释：**
    是否为删除文件。
  [N].new_file
    boolean    **参数解释：**
    是否为新增文件。
  [N].diff_file
    boolean    **参数解释：**
    是否为修改文件。
  [N].added_lines
    integer    **参数解释：**
    检视意见所在文件的新增行数量。
  [N].removed_lines
    integer    **参数解释：**
    检视意见所在文件的删除行数量。
  [N].resolved
    boolean    **参数解释：**
    是否已解决。
  [N].archived
    boolean    **参数解释：**
    是否已归档。
  [N].review_categories
    string    **参数解释：**
    意见分类key。
  [N].review_categories_cn
    string    **参数解释：**
    意见分类中文。
  [N].review_categories_en
    string    **参数解释：**
    意见分类英文。
  [N].review_modules
    string    **参数解释：**
    意见模块。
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
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "a_mode": 0,
    "added_lines": 1,
    "archived": false,
    "b_mode": 100644,
    "commit_id": "c83350b89ac89633165814797d356e25d3f5b857",
    "deleted_file": false,
    "diff_file": "@@ -00 +10 @@\\n+233232\\n",
    "id": "e9d749e5605aa14c1a1d08d98a27c720be840a91",
    "individual_note": false,
    "new_file": true,
    "noteable_type": "Commit",
    "notes": [
      {
        "archived": false,
        "author": {
          "avatar_url": null,
          "email": "ac105e52a4764a4c8f29b306508f016d@example.com",
          "id": 21820,
          "name": "tr8",
          "name_cn": "tr8",
          "nick_name": "example_name",
          "state": "active",
          "tenant_name": "example_name",
          "username": "ac105e52a4764a4c8f29b306508f016d",
          "web_url": "https://example.com/ac105e52a4764a4c8f29b306508f016d"
        },
        "body": "test",
        "commit_id": "c83350b89ac89633165814797d356e25d3f5b857",
        "created_at": "2025-08-07T16:08:14+08:00",
        "diff": "@@ -00 +10 @@\\n+233232\\n",
        "diff_file": 232,
        "discussion_id": "e9d749e5605aa14c1a1d08d98a27c720be840a91",
        "from_robot": true,
        "id": 2112075950,
        "is_reply": false,
        "moderation_result": true,
        "moderation_status": 0,
        "moderation_time": 1754554094038,
        "noteable_type": "Commit",
        "position": {
          "base_sha": "51077424e80441d99c0acbac7d8f5fd91392b3d0",
          "head_sha": "c83350b89ac89633165814797d356e25d3f5b857",
          "is_left": false,
          "new_line": 1,
          "new_path": 232,
          "old_path": 232,
          "position_type": "text",
          "start_sha": "51077424e80441d99c0acbac7d8f5fd91392b3d0"
        },
        "proposer": {
          "avatar_url": null,
          "email": "ac105e52a4764a4c8f29b306508f016d@example.com",
          "id": 21820,
          "name": "tr8",
          "name_cn": "tr8",
          "nick_name": "example_name",
          "state": "active",
          "tenant_name": "example_name",
          "username": "ac105e52a4764a4c8f29b306508f016d",
          "web_url": "https://example.com/ac105e52a4764a4c8f29b306508f016d"
        },
        "resolvable": true,
        "resolved": false,
        "review_categories_cn": null,
        "review_categories_en": null,
        "severity": "suggestion",
        "severity_cn": "建议",
        "severity_en": "Suggestion",
        "system": false,
        "type": "DiffNote",
        "updated_at": "2025-08-07T16:08:14+08:00"
      }
    ],
    "proposer": {
      "avatar_url": null,
      "email": "ac105e52a4764a4c8f29b306508f016d@example.com",
      "id": 21820,
      "name": "tr8",
      "name_cn": "tr8",
      "nick_name": "example_name",
      "state": "active",
      "tenant_name": "example_name",
      "username": "ac105e52a4764a4c8f29b306508f016d",
      "web_url": "https://example.com/ac105e52a4764a4c8f29b306508f016d"
    },
    "removed_lines": 0,
    "repository_full_path": "63f8d09cf49448879c96ca2c2b38f139/1/33333",
    "repository_id": 2111987241,
    "resolved": false,
    "review_categories_cn": null,
    "review_categories_en": null,
    "severity": "suggestion",
    "severity_cn": "建议",
    "severity_en": "Suggestion"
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
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "CH.004403",
  "error_msg": "您没有操作权限，请升级权限后重试。"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
