# ListMergeRequestChanges

获取合并请求文件变更列表

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/repositories/{{repository_id}}/merge-requests/{{merge_request_iid}}/changes`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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
  --file_path
    required    string    query    **参数解释：**
    文件路径。
    **取值范围：**
    字符串长度不少于1，不超过10000。
  --force_encode
    optional    boolean    query    **参数解释：**
    是否强制将文件内容转码为utf-8
    **约束限制 **
    - true, 强制将文件内容转码为utf-8。
    - false, 不强制将文件内容转码为utf-8。
  --from_diff_id
    optional    integer    query    **参数解释：**
    文件变更对比源版本id
  --ignore_whitespace_change
    optional    boolean    query    **参数解释：**
    是否忽略空白数量更改。
    **取值范围：**
    - true，忽略空白数量的更改。
    - false，不会忽略空白数量的更改。
  --limit
    optional    integer    query    **参数解释：**
    返回数量。
  --offset
    optional    integer    query    **参数解释：**
    偏移量，从0开始。
  --to_diff_id
    optional    integer    query    **参数解释：**
    文件变更对比目标版本id
```

## 请求示例

1. 执行 `hcloud CodeArtsRepo ListMergeRequestChanges/v4 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo ListMergeRequestChanges/v4 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "merge_request_iid": 1,
    "repository_id": 1
  },
  "query": {
    "file_path": "value",
    "force_encode": true,
    "from_diff_id": 1,
    "ignore_whitespace_change": true,
    "limit": 1,
    "offset": 1,
    "to_diff_id": 1
  }
}
```

```bash
hcloud CodeArtsRepo ListMergeRequestChanges/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "added_lines": null,
  "author": {
    "email": "e2dd5152774149298b749e245523bc78@example.com",
    "id": 10311,
    "name": "repo_xuxu",
    "name_cn": "repo_xuxu",
    "nick_name": "repo_xx",
    "state": "active",
    "tenant_name": "example_name",
    "username": "e2dd5152774149298b749e245523bc78",
    "web_url": "https://example.com/e2dd5152774149298b749e245523bc78"
  },
  "change_count": 1,
  "changes": [
    {
      "a_mode": 33188,
      "added_lines": 1,
      "b_mode": 33188,
      "binary": false,
      "collapsed": false,
      "content_sha": "7817fb2d9d65e64389ce4cebc542aa2948f45da5",
      "deleted_file": false,
      "diff": "@@ -1,3 +1,3 @@\\n-dev1111\\n+dev11112222222333\\n",
      "diff_refs": {
        "base_sha": "ee792e378901e39008c6cbdd5bf01b056ba56e9b",
        "head_sha": "7817fb2d9d65e64389ce4cebc542aa2948f45da5",
        "start_sha": "283ae4a61aefac2c6c559544ca2af6d1a85ee02b"
      },
      "file_path": "dev",
      "file_type": "text_type",
      "mode_changed": false,
      "new_file": false,
      "new_path": "dev",
      "old_path": "dev",
      "removed_lines": 1,
      "renamed_file": false,
      "too_large": false
    }
  ],
  "create_at": "2025-02-18T15:20:50+08:00",
  "description": "merge \\\"dev\\\" into \\\"master\\\"\\n更新 dev",
  "diff_refs": {
    "base_sha": "ee792e378901e39008c6cbdd5bf01b056ba56e9b",
    "head_sha": "7817fb2d9d65e64389ce4cebc542aa2948f45da5",
    "start_sha": "283ae4a61aefac2c6c559544ca2af6d1a85ee02b"
  },
  "id": 61415,
  "removed_lines": null,
  "repository_id": 2111784689,
  "sha": "7817fb2d9d65e64389ce4cebc542aa2948f45da5",
  "source_branch": "dev",
  "state": "opened",
  "target_branch": "master",
  "title": "更新 dev",
  "update_at": "2025-02-26T14:45:45+08:00",
  "web_url": "https://example.com/yx_test_repo_yangxu00001/author_approval_test/merge_requests/12"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "CH.00405011",
  "error_msg": "错误请求"
}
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
