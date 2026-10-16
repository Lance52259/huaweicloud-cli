# ListRepositoryMergeRequests

获取仓库MR列表

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/repositories/{{repository_id}}/merge-requests`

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
  --author_id
    optional    string    query    **参数解释：**
    返回由指定ID用户创建的合并请求。
    多个ID以逗号','分隔，返回满足条件的合并请求并集。
  --labels
    optional    string    query    **参数解释：**
    查询包含指定labels的合并请求。
  --limit
    optional    integer    query    **参数解释：**
    返回数量。
  --offset
    optional    integer    query    **参数解释：**
    偏移量，从0开始。
  --only_count
    optional    boolean    query    **参数解释：**
    是否仅返回合并请求计数。
    **取值范围：**
    - true，仅返回合并请求计数。
    - false，返回合并请求详细信息。
  --order_by
    optional    string    query    **参数解释：**
    排序方式。
    **取值范围：**
    - created_at，创建时间。
    - updated_at，更新时间。
  --search
    optional    string    query    **参数解释：**
    合并请求关键字搜索。
    返回标题或者描述包含对应关键字的合并请求。
  --sort
    optional    string    query    **参数解释：**
    排序方式。
    **约束限制：**
    - asc，升序。
    - desc，降序。
  --source_branch
    optional    string    query    **参数解释：**
    返回指定源分支的合并请求。
  --source_repository_id
    optional    integer    query    **参数解释：**
    查询指定源仓库的数据。
  --state
    optional    string    query    **参数解释：**
    返回指定状态的合并请求。
    **约束限制：**
    - all，表示所有状态。
    - opened，表示开启中状态
    - closed，表示已关闭状态
    - merged，表示已合并状态
  --target_branch
    optional    string    query    **参数解释：**
    返回指定目标分支的合并请求。
```

## 请求示例

1. 执行 `hcloud CodeArtsRepo ListRepositoryMergeRequests/v4 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo ListRepositoryMergeRequests/v4 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "repository_id": 1
  },
  "query": {
    "author_id": "value",
    "labels": "value",
    "limit": 1,
    "offset": 1,
    "only_count": true,
    "order_by": "value",
    "search": "value",
    "sort": "value",
    "source_branch": "value",
    "source_repository_id": 1,
    "state": "value",
    "target_branch": "value"
  }
}
```

```bash
hcloud CodeArtsRepo ListRepositoryMergeRequests/v4 --cli-profile=profileName --cli-jsonInput=request.json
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
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "CH.00402000",
  "error_msg": "该仓库不存在,请检查后重试。"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
