# ListCommitDiscussions

获取代码页单个提交下检视意见列表

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/repositories/{{repository_id}}/commits/{{sha}}/discussions`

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
  --sort
    optional    string    query    **参数解释：**
    检视意见返回排序
    - asc 按创建时间正序返回
    - desc 按创建时间倒序返回
```

## 请求示例

1. 执行 `hcloud CodeArtsRepo ListCommitDiscussions/v4 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo ListCommitDiscussions/v4 --skeleton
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
    "offset": 1,
    "sort": "value"
  }
}
```

```bash
hcloud CodeArtsRepo ListCommitDiscussions/v4 --cli-profile=profileName --cli-jsonInput=request.json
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
