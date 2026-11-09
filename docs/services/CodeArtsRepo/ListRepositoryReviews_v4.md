# ListRepositoryReviews

获取仓库检视意见列表

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/repositories/{{repository_id}}/reviews`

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
  --noteable_type
    required    string    query    **参数解释：**
    意见类型。
    **取值范围：**
    - Commit，提交。
    - MergeRequest，合并请求。
  --assignee_id
    optional    integer    query    **参数解释：**
    检视意见指派人id。
  --end_date
    optional    string    query    **参数解释：**
    结束日期。
  --include_reply
    optional    boolean    query    **参数解释：**
    是否包含回复。
    **取值范围：**
    - true，包含。
    - false，不包含。
  --limit
    optional    integer    query    **参数解释：**
    返回数量。
  --offset
    optional    integer    query    **参数解释：**
    偏移量，从0开始。
  --only_count
    optional    boolean    query    **参数解释：**
    是否仅返回带有提交计数和diffs计数的结果。
    **取值范围：**
    - true，仅返回带有提交计数和diffs计数的结果。
    - false，按照compare_view参数返回结果信息。
  --order_by
    optional    string    query    **参数解释：**
    排序方式。
    **取值范围：**
    - created，创建时间。
    - updated，更新时间。
  --proposer_id
    optional    integer    query    **参数解释：**
    检视意见检视人id。
  --review_categories
    optional    string    query    **参数解释：**
    搜索的检视意见分类。
    **取值范围：**
    字符串长度不少于1，不超过200。
  --review_modules
    optional    string    query    **参数解释：**
    搜索的检视意见模块。
    **取值范围：**
    字符串长度不少于1，不超过200。
  --search
    optional    string    query    **参数解释：**
    查询评论内容。
  --severity
    optional    string    query    **参数解释：**
    检视意见严重程度
  --sort
    optional    string    query    **参数解释：**
    检视意见返回排序
    - asc 按创建时间正序返回
    - desc 按创建时间倒序返回
  --start_date
    optional    string    query    **参数解释：**
    开始日期。
  --target_branch
    optional    string    query    **参数解释：**
    目标分支名称。
    **取值范围：**
    字符串长度不少于1，不超过2000。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsRepo ListRepositoryReviews/v4 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo ListRepositoryReviews/v4 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "repository_id": 1
  },
  "query": {
    "assignee_id": 1,
    "end_date": "value",
    "include_reply": true,
    "limit": 1,
    "noteable_type": "value",
    "offset": 1,
    "only_count": true,
    "order_by": "value",
    "proposer_id": 1,
    "review_categories": "value",
    "review_modules": "value",
    "search": "value",
    "severity": "value",
    "sort": "value",
    "start_date": "value",
    "target_branch": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsRepo ListRepositoryReviews/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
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
  [N].note
    string    **参数解释：**
    评论内容。
  [N].created_at
    string    **参数解释：**
    创建时间。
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
  [N].discussion_id
    string    **参数解释：**
    检视意见id(主评论和回复共用)。
  [N].repository_path
    string    **参数解释：**
    仓库路径。
  [N].repository_id
    integer    **参数解释：**
    仓库id。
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
    检视意见模块。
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
  [N].reviewer.id
    integer    **参数解释：**
    用户id。
  [N].reviewer.name
    string    **参数解释：**
    用户名称。
  [N].reviewer.username
    string    **参数解释：**
    用户名。
  [N].reviewer.state
    string    **参数解释：**
    用户状态。
    **取值范围：**
    - active: 可用账户。
    - blocked: 被锁定用户。
    - error: 未查询到该用户。
  [N].reviewer.service_license_status
    integer    服务级权限状态 0：停用 1：启用
  [N].reviewer.avatar_url
    string    用户头像url
  [N].reviewer.avatar_path
    string    用户头像路径
  [N].reviewer.email
    string    用户邮箱
  [N].reviewer.name_cn
    string    用户中文名称
  [N].reviewer.web_url
    string    用户个人首页
  [N].reviewer.nick_name
    string    用户昵称
  [N].reviewer.tenant_name
    string    租户名称
  [N].reviewer.error_message
    string    **参数解释：**
    部分查询接口校验到传参里的用户权限不足或不存在时，返回该用户但该字段不为空用于提示。
  [N].resolved
    boolean    **参数解释：**
    是否已解决。
  [N].resolved_at
    string    **参数解释：**
    解决时间。
  [N].link
    string    **参数解释：**
    合并请求或commit链接。
  [N].moderation_result
    boolean    **参数解释：**
    内容审核结果。
  [N].moderation_time
    integer    **参数解释：**
    内容审核时间。
  [N].moderation_status
    integer    **参数解释：**
    内容审核状态。
  [N].merge_request_id
    integer    **参数解释：**
    合并请求id(noteable_type=MergeRequest时返回)。
  [N].merge_request_iid
    integer    **参数解释：**
    合并请求iid(noteable_type=MergeRequest时返回)。
  [N].merge_request_title
    string    **参数解释：**
    合并请求标题(noteable_type=MergeRequest时返回)。
  [N].merge_request_state
    string    **参数解释：**
    合并请求状态(noteable_type=MergeRequest时返回)。
  [N].commit_id
    string    **参数解释：**
    commit id(noteable_type=Commit时返回)。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "assignee": {
      "avatar_path": null,
      "avatar_url": null,
      "email": "liujian@example.com",
      "error_message": null,
      "id": 9124,
      "name": "example_name",
      "name_cn": "example_name",
      "nick_name": "beta_dv",
      "service_license_status": null,
      "state": "active",
      "tenant_name": "example_name",
      "username": "c369c68f1ff84679b5a8ed904d8bff1c",
      "web_url": "https://example.com/c369c68f1ff84679b5a8ed904d8bff1c"
    },
    "author": {
      "avatar_path": null,
      "avatar_url": null,
      "email": "liujian@example.com",
      "error_message": null,
      "id": 9124,
      "name": "example_name",
      "name_cn": "example_name",
      "nick_name": "beta_dv",
      "service_license_status": null,
      "state": "active",
      "tenant_name": "example_name",
      "username": "c369c68f1ff84679b5a8ed904d8bff1c",
      "web_url": "https://example.com/c369c68f1ff84679b5a8ed904d8bff1c"
    },
    "created_at": "2025-06-19T21:56:37+08:00",
    "discussion_id": "ba3daf3922c7fa2f7adebff2457d40aaced95d00",
    "is_reply": false,
    "link": "https://example.com/********/2111987241/37/mergedetail?source=dev\u0026target=0319-test",
    "merge_request_id": 72447,
    "merge_request_iid": 37,
    "merge_request_state": "opened",
    "merge_request_title": "mr_title",
    "moderation_result": null,
    "moderation_status": null,
    "moderation_time": null,
    "note": "test",
    "proposer": {
      "avatar_path": null,
      "avatar_url": null,
      "email": "liujian@example.com",
      "error_message": null,
      "id": 9124,
      "name": "example_name",
      "name_cn": "example_name",
      "nick_name": "beta_dv",
      "service_license_status": null,
      "state": "active",
      "tenant_name": "example_name",
      "username": "c369c68f1ff84679b5a8ed904d8bff1c",
      "web_url": "https://example.com/c369c68f1ff84679b5a8ed904d8bff1c"
    },
    "repository_id": 2111987241,
    "repository_path": "4f96a4f00f17466bab756a2379236c85/mr_test",
    "resolved": false,
    "resolved_at": null,
    "resolved_by": null,
    "review_categories": "realize",
    "review_categories_cn": "算法实现",
    "review_categories_en": "Algorithm",
    "review_modules": 789,
    "reviewer": {
      "avatar_path": null,
      "avatar_url": null,
      "email": "liujian@example.com",
      "error_message": null,
      "id": 9124,
      "name": "example_name",
      "name_cn": "example_name",
      "nick_name": "beta_dv",
      "service_license_status": null,
      "state": "active",
      "tenant_name": "example_name",
      "username": "c369c68f1ff84679b5a8ed904d8bff1c",
      "web_url": "https://example.com/c369c68f1ff84679b5a8ed904d8bff1c"
    },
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

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
