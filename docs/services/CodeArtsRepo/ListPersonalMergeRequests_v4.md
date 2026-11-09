# ListPersonalMergeRequests

获取个人首页mr列表

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/merge-requests`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --author_id
    optional    string    query    **参数解释：**
    合并请求创建人
  --created_after
    optional    string    query    **参数解释：**
    指定时间后创建
  --created_before
    optional    string    query    **参数解释：**
    指定时间前创建
  --labels
    optional    string    query    **参数解释：**
    合并请求关联标签
  --limit
    optional    integer    query    **参数解释：**
    分页参数结果数量限制
  --merged_after
    optional    string    query    **参数解释：**
    指定时间后合入
  --merged_before
    optional    string    query    **参数解释：**
    指定时间前合入
  --merged_by
    optional    string    query    **参数解释：**
    合并请求合并人
  --offset
    optional    integer    query    **参数解释：**
    分页参数偏移量
  --only_count
    optional    boolean    query    **参数解释：**
    是否只返回合并请求总数
  --order_by
    optional    string    query    **参数解释：**
    排序方式
    **约束限制：**
    - created_at，根据创建时间排序。
    - updated_at，根据更新时间排序。
    - merged_at，根据合并时间排序。
  --scope
    optional    string    query    **参数解释：**
      - created_by_me 我创建的合并请求
      - assigned_to_me 待我合并的合并请求
      - need_my_review 待我检视的合并请求
      - need_my_approve 待我审核的合并请求
      - all 所有有权限访问的合并请求
  --search
    optional    string    query    **参数解释：**
    根据合并请求标题、描述信息过滤关键字
  --sort
    optional    string    query    **参数解释：**
    排序顺序
    **约束限制：**
      - asc，正序排序。
      - desc，倒序排序。
  --source_branch
    optional    string    query    **参数解释：**
    合并请求原分支
  --state
    optional    string    query    **参数解释：**
    合并请求状态
    **约束限制：**
    - all，返回所有状态的合并请求。
    - opened，返回开启中的合并请求。
    - closed，返回关闭的合并请求。
    - locked，返回锁定的合并请求。
    - merged，返回已合并的合并请求。
  --target_branch
    optional    string    query    **参数解释：**
    合并请求目标分支
  --updated_after
    optional    string    query    **参数解释：**
    指定时间后更新
  --updated_before
    optional    string    query    **参数解释：**
    指定时间前更新
  --view
    optional    string    query    **参数解释：**
    结果集属性，根据给定的参数返回不同的结果，
    simple，返回简单数据，basic返回基本数据。
  --wip
    optional    string    query    **参数解释：**
    合并请求标题是否有WIP关键字
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsRepo ListPersonalMergeRequests/v4 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo ListPersonalMergeRequests/v4 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "query": {
    "author_id": "value",
    "created_after": "value",
    "created_before": "value",
    "labels": "value",
    "limit": 1,
    "merged_after": "value",
    "merged_before": "value",
    "merged_by": "value",
    "offset": 1,
    "only_count": true,
    "order_by": "value",
    "scope": "value",
    "search": "value",
    "sort": "value",
    "source_branch": "value",
    "state": "value",
    "target_branch": "value",
    "updated_after": "value",
    "updated_before": "value",
    "view": "value",
    "wip": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsRepo ListPersonalMergeRequests/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].id
    integer    **参数解释：**
    合并请求ID。
  [N].iid
    integer    **参数解释：**
    合并请求位于当前仓库序号。
  [N].title
    string    **参数解释：**
    合并请求标题。
  [N].source_branch
    string    **参数解释：**
    合并请求源分支。
  [N].target_branch
    string    **参数解释：**
    合并请求目标分支。
  [N].state
    string    **参数解释：**
    合并请求状态。
  [N].created_at
    string    **参数解释：**
    合并请求创建时间。
  [N].updated_at
    string    **参数解释：**
    合并请求更新时间。
  [N].source_repository_id
    integer    **参数解释：**
    合并请求源仓库ID。
  [N].review_mode
    string    **参数解释：**
    合并请求检视模式。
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
  [N].closed_at
    string    **参数解释：**
    合并请求关闭时间。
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
  [N].merged_at
    string    **参数解释：**
    合并请求合并时间。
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
  [N].pipeline_status
    string    **参数解释：**
    合并请求流水线状态。
  [N].codequality_status
    string    **参数解释：**
    合并请求代码质量状态。
  [N].pipeline_status_with_code_quality
    string    **参数解释：**
    合并请求流水线状态。
  [N].notes
    integer    **参数解释：**
    合并请求检视意见。
  [N].source_repository.id
    integer    仓库id
  [N].source_repository.description
    string    仓库描述信息
  [N].source_repository.name
    string    仓库名称
  [N].source_repository.name_with_namespace
    string    组织名/组织名.../仓库名
  [N].source_repository.path
    string    仓库路径
  [N].source_repository.path_with_namespace
    string    仓库完整路径
  [N].source_repository.created_at
    string    创建时间
  [N].source_repository.updated_at
    string    更新时间
  [N].source_repository.archived
    boolean    是否归档
  [N].source_repository.is_kia
    boolean    是否机密
  [N].source_repository.ssh_url_to_repo
    string    仓库ssh地址
  [N].source_repository.http_url_to_repo
    string    仓库http地址
  [N].source_repository.web_url
    string    仓库页面链接
  [N].source_repository.readme_url
    string    仓库readme文件链接
  [N].source_repository.project_id
    string    项目id
  [N].source_repository.project_name
    string    项目名称
  [N].source_repository.develop_mode
    string    仓库开发模式：normal、CR
  [N].source_repository.moderation_result
    boolean    审核状态
  [N].target_repository.id
    integer    仓库id
  [N].target_repository.description
    string    仓库描述信息
  [N].target_repository.name
    string    仓库名称
  [N].target_repository.name_with_namespace
    string    组织名/组织名.../仓库名
  [N].target_repository.path
    string    仓库路径
  [N].target_repository.path_with_namespace
    string    仓库完整路径
  [N].target_repository.created_at
    string    创建时间
  [N].target_repository.updated_at
    string    更新时间
  [N].target_repository.archived
    boolean    是否归档
  [N].target_repository.is_kia
    boolean    是否机密
  [N].target_repository.ssh_url_to_repo
    string    仓库ssh地址
  [N].target_repository.http_url_to_repo
    string    仓库http地址
  [N].target_repository.web_url
    string    仓库页面链接
  [N].target_repository.readme_url
    string    仓库readme文件链接
  [N].target_repository.project_id
    string    项目id
  [N].target_repository.project_name
    string    项目名称
  [N].target_repository.develop_mode
    string    仓库开发模式：normal、CR
  [N].target_repository.moderation_result
    boolean    审核状态
  [N].web_url
    string    **参数解释：**
    合并请求URL地址。
  [N].added_lines
    integer    **参数解释：**
    合并请求新增代码行数。
  [N].removed_lines
    integer    **参数解释：**
    合并请求删除代码行数。
  [N].merge_request_type
    string    **参数解释：**
    合并请求检视模式。
  [N].source_git_url
    string    **参数解释：**
    合并请求git地址。
  [N].labels.[N].{*}
    object    -
  [N].score
    integer    **参数解释：**
    合并请求分数。
  [N].min_merged_score
    integer    **参数解释：**
    合并请求最小合入分数。
  [N].source_product_id
    string    **参数解释：**
    合并请求源项目ID。
  [N].target_product_id
    string    **参数解释：**
    合并请求目标项目ID。
  [N].product_name
    string    **参数解释：**
    合并请求项目名。
  [N].notes_count.notes_count
    integer    检视意见总数
  [N].notes_count.unresolved_notes_count
    integer    未解决的检视意见数量
  [N].notes_count.already_resolved_count
    integer    已解决的检视意见数量
  [N].notes_count.need_resolved_count
    integer    需要解决的检视意见总数
  [N].moderation_result
    boolean    **参数解释：**
    合并请求审核结果。
  [N].moderation_time
    integer    **参数解释：**
    合并请求审核时间。
  [N].moderation_status
    integer    **参数解释：**
    合并请求审核状态。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "added_lines": 0,
  "author": {
    "error_message": null,
    "id": 9124,
    "name": "test",
    "name_cn": "test",
    "nick_name": "beta_dv",
    "service_license_status": null,
    "state": "active",
    "tenant_name": "example_name",
    "username": "c369c68f1ff84679b5a8ed904d8bff1c"
  },
  "closed_at": "2025-05-21T12:03:32+08:00",
  "closed_by": null,
  "codequality_status": null,
  "created_at": "2025-05-21T12:03:32+08:00",
  "id": 72674,
  "iid": 7,
  "labels": [
    {
      "color": "#000",
      "description": "456",
      "id": 8,
      "name": "Bug",
      "textColor": "#FFFFFF",
      "title": "Bug",
      "type": null
    },
    {
      "color": "#000",
      "description": "456",
      "id": 7,
      "name": "bug",
      "textColor": "#FFFFFF",
      "title": "bug",
      "type": null
    }
  ],
  "merge_request_type": "MergeRequest",
  "merged_at": null,
  "merged_by": null,
  "min_merged_score": null,
  "moderation_result": null,
  "moderation_status": null,
  "moderation_time": null,
  "notes": 0,
  "notes_count": null,
  "pipeline_status": "",
  "pipeline_status_with_code_quality": "",
  "product_name": null,
  "removed_lines": 0,
  "review_mode": "approval",
  "score": 0,
  "source_branch": "ddd1",
  "source_git_url": "git@example.com:3e1f6634946144c2b1ccb46fb8152b8f/dddd.git",
  "source_project_id": "3e1f6634946144c2b1ccb46fb8152b8f",
  "source_repository": {
    "archived": false,
    "created_at": "2024-11-30T17:46:46+08:00",
    "description": "ddd",
    "develop_mode": null,
    "http_url_to_repo": "https://example.com/3e1f6634946144c2b1ccb46fb8152b8f/dddd.git",
    "id": 2111983939,
    "moderation_result": null,
    "name": "dddd",
    "name_with_namespace": "3e1f6634946144c2b1ccb46fb8152b8f / dddd",
    "path": "dddd",
    "path_with_namespace": "3e1f6634946144c2b1ccb46fb8152b8f/dddd",
    "project_id": null,
    "project_name": null,
    "ssh_url_to_repo": "git@example.com:3e1f6634946144c2b1ccb46fb8152b8f/dddd.git",
    "updated_at": "2024-11-30T17:46:46+08:00"
  },
  "source_repository_id": 2111983939,
  "state": "opened",
  "target_branch": "master",
  "target_project_id": null,
  "target_repository": {
    "archived": false,
    "created_at": "2024-11-30T17:46:46+08:00",
    "description": "ddd",
    "develop_mode": null,
    "http_url_to_repo": "https://example.com/3e1f6634946144c2b1ccb46fb8152b8f/dddd.git",
    "id": 2111983939,
    "moderation_result": null,
    "name": "dddd",
    "name_with_namespace": "3e1f6634946144c2b1ccb46fb8152b8f / dddd",
    "path": "dddd",
    "path_with_namespace": "3e1f6634946144c2b1ccb46fb8152b8f/dddd",
    "project_id": null,
    "project_name": null,
    "ssh_url_to_repo": "git@example.com:3e1f6634946144c2b1ccb46fb8152b8f/dddd.git",
    "updated_at": "2024-11-30T17:46:46+08:00"
  },
  "title": "新建文件",
  "updated_at": "2025-06-17T15:30:02+08:00",
  "web_url": "https://example.com/********/2111983939/7/mergedetail?source=ddd1\u0026target=master"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "CH.00000002",
  "error_msg": "认证信息无法识别"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
