# ListCommitAssociatedMergeRequests

获取提交关联的合并请求

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/repositories/{{repository_id}}/commits/{{sha}}/merge-requests`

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
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsRepo ListCommitAssociatedMergeRequests/v4 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo ListCommitAssociatedMergeRequests/v4 --skeleton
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
    "offset": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsRepo ListCommitAssociatedMergeRequests/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].id
    integer    **参数解释：**
    合并请求的ID。
  [N].iid
    integer    **参数解释：**
    合并请求的序号。
  [N].title
    string    **参数解释：**
    合并请求的标题。
  [N].description
    string    **参数解释：**
    合并请求的详细描述。
  [N].state
    string    **参数解释：**
    合并请求的状态。
  [N].created_at
    string    **参数解释：**
    合并请求创建的时间。
  [N].updated_at
    string    **参数解释：**
    合并请求最后一次更新的时间。
  [N].merged_by.id
    integer    **参数解释：**
    用户id。
  [N].merged_by.name
    string    **参数解释：**
    用户名称。
  [N].merged_by.username
    string    **参数解释：**
    用户名。
  [N].merged_by.state
    string    **参数解释：**
    用户状态。
    **取值范围：**
    - active: 可用账户。
    - blocked: 被锁定用户。
    - error: 未查询到该用户。
  [N].merged_by.service_license_status
    integer    服务级权限状态 0：停用 1：启用
  [N].merged_by.avatar_url
    string    用户头像url
  [N].merged_by.avatar_path
    string    用户头像路径
  [N].merged_by.email
    string    用户邮箱
  [N].merged_by.name_cn
    string    用户中文名称
  [N].merged_by.web_url
    string    用户个人首页
  [N].merged_by.nick_name
    string    用户昵称
  [N].merged_by.tenant_name
    string    租户名称
  [N].merged_by.error_message
    string    **参数解释：**
    部分查询接口校验到传参里的用户权限不足或不存在时，返回该用户但该字段不为空用于提示。
  [N].merged_at
    string    **参数解释：**
    合并请求被合并的时间。
  [N].closed_by.id
    integer    **参数解释：**
    用户id。
  [N].closed_by.name
    string    **参数解释：**
    用户名称。
  [N].closed_by.username
    string    **参数解释：**
    用户名。
  [N].closed_by.state
    string    **参数解释：**
    用户状态。
    **取值范围：**
    - active: 可用账户。
    - blocked: 被锁定用户。
    - error: 未查询到该用户。
  [N].closed_by.service_license_status
    integer    服务级权限状态 0：停用 1：启用
  [N].closed_by.avatar_url
    string    用户头像url
  [N].closed_by.avatar_path
    string    用户头像路径
  [N].closed_by.email
    string    用户邮箱
  [N].closed_by.name_cn
    string    用户中文名称
  [N].closed_by.web_url
    string    用户个人首页
  [N].closed_by.nick_name
    string    用户昵称
  [N].closed_by.tenant_name
    string    租户名称
  [N].closed_by.error_message
    string    **参数解释：**
    部分查询接口校验到传参里的用户权限不足或不存在时，返回该用户但该字段不为空用于提示。
  [N].closed_at
    string    **参数解释：**
    合并请求被关闭的时间。
  [N].target_branch
    string    **参数解释：**
    合并请求的目标分支名称。
  [N].source_branch
    string    **参数解释：**
    合并请求的源分支名称。
  [N].user_notes_count
    integer    **参数解释：**
    合并请求中检视意见的数量。
  [N].upvotes
    integer    **参数解释：**
    合并请求的正向评分数量。
  [N].downvotes
    integer    **参数解释：**
    合并请求的负向评分数量。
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
  [N].assignee.[N]
    array<object>    用户信息
  [N].source_repository_id
    integer    **参数解释：**
    源仓库的唯一标识符。
  [N].target_repository_id
    integer    **参数解释：**
    目标仓库的唯一标识符。
  [N].labels.[N]
    array<string>    **参数解释：**
    合并请求关联的标签列表。
  [N].work_in_progress
    boolean    **参数解释：**
    表示合并请求是否处于“工作进行中”状态。
  [N].milestone.id
    integer    里程碑id
  [N].milestone.iid
    integer    里程碑iid
  [N].milestone.repository_id
    integer    仓库id
  [N].milestone.title
    string    里程碑标题
  [N].milestone.description
    string    里程碑描述
  [N].milestone.state
    string    状态
  [N].milestone.created_at
    string    创建时间
  [N].milestone.updated_at
    string    更新时间
  [N].milestone.due_date
    string    到期时间
  [N].milestone.start_date
    string    开始时间
  [N].milestone.repository_path
    string    仓库路径
  [N].milestone.web_url
    string    主页url
  [N].merge_when_pipeline_succeeds
    boolean    **参数解释：**
    表示是否在CI/CD管道成功时自动合并请求。
  [N].merge_status
    string    **参数解释：**
    合并请求的合并状态。
  [N].sha
    string    **参数解释：**
    合并请求的提交哈希值。
  [N].merge_commit_sha
    string    **参数解释：**
    合并提交的哈希值。
  [N].discussion_locked
    boolean    **参数解释：**
    表示合并请求的讨论是否被锁定。
  [N].force_remove_source_branch
    boolean    **参数解释：**
    表示是否强制删除源分支。
  [N].should_remove_source_branch
    boolean    **参数解释：**
    表示是否应该删除源分支。
  [N].allow_collaboration
    boolean    **参数解释：**
    表示是否允许协作者参与。
  [N].allow_maintainer_to_push
    boolean    **参数解释：**
    表示是否允许维护者推送代码。
  [N].web_url
    string    **参数解释：**
    合并请求的网页URL链接。
  [N].time_stats.time_estimate
    integer    合并请求时间估计
  [N].time_stats.total_time_spent
    integer    合并请求总时长
  [N].time_stats.human_time_estimate
    string    合并请求人类时间估计
  [N].time_stats.human_total_time_spent
    string    合并请求人类总时长
  [N].squash
    boolean    **参数解释：**
    表示是否在合并时将提交压缩为一个。
  [N].merge_request_type
    string    **参数解释：**
    合并请求的类型。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "allow_collaboration": null,
  "allow_maintainer_to_push": null,
  "assignee": null,
  "author": {
    "error_message": null,
    "id": 9124,
    "name": "example_name",
    "name_cn": "c369c68f1ff84679b5a8ed904d8bff1c",
    "nick_name": null,
    "service_license_status": null,
    "state": "active",
    "tenant_name": null,
    "username": "c369c68f1ff84679b5a8ed904d8bff1c"
  },
  "closed_at": "2025-05-21T12:03:32+08:00",
  "closed_by": null,
  "created_at": "2025-05-21T20:03:32+08:00",
  "description": "test",
  "discussion_locked": null,
  "downvotes": 0,
  "force_remove_source_branch": false,
  "id": 72674,
  "iid": 7,
  "labels": [
    "Bug",
    "bug"
  ],
  "merge_commit_sha": null,
  "merge_request_type": "MergeRequest",
  "merge_status": "can_be_merged",
  "merge_when_pipeline_succeeds": false,
  "merged_at": null,
  "merged_by": null,
  "milestone": null,
  "sha": "2ce8081da020a9bc394164925394b3de7609c7a0",
  "should_remove_source_branch": false,
  "source_branch": "ddd1",
  "source_repository_id": 2111983939,
  "squash": false,
  "state": "opened",
  "target_branch": "master",
  "target_repository_id": 2111983939,
  "time_stats": {
    "human_time_estimate": null,
    "human_total_time_spent": null,
    "time_estimate": null,
    "total_time_spent": 0
  },
  "title": "新建文件",
  "updated_at": "2025-06-17T23:30:02+08:00",
  "upvotes": 0,
  "user_notes_count": 0,
  "web_url": "https://example.com/********/2111983939/7/mergedetail?source=ddd1\u0026target=master",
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
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
