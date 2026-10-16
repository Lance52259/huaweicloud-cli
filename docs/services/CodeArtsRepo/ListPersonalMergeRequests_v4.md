# ListPersonalMergeRequests

获取个人首页mr列表

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/merge-requests`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud CodeArtsRepo ListPersonalMergeRequests/v4 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo ListPersonalMergeRequests/v4 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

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

```bash
hcloud CodeArtsRepo ListPersonalMergeRequests/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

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
