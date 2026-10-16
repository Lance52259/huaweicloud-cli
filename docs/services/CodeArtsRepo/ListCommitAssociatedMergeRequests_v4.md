# ListCommitAssociatedMergeRequests

获取提交关联的合并请求

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/repositories/{{repository_id}}/commits/{{sha}}/merge-requests`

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

1. 执行 `hcloud CodeArtsRepo ListCommitAssociatedMergeRequests/v4 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo ListCommitAssociatedMergeRequests/v4 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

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

```bash
hcloud CodeArtsRepo ListCommitAssociatedMergeRequests/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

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
