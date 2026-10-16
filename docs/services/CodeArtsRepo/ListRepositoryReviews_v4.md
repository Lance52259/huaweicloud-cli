# ListRepositoryReviews

获取仓库检视意见列表

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/repositories/{{repository_id}}/reviews`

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

1. 执行 `hcloud CodeArtsRepo ListRepositoryReviews/v4 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo ListRepositoryReviews/v4 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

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

```bash
hcloud CodeArtsRepo ListRepositoryReviews/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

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
