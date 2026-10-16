# ListMergeRequestCommits

获取合并请求commit列表

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/repositories/{{repository_id}}/merge-requests/{{merge_request_iid}}/commits`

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
  --limit
    optional    integer    query    **参数解释：**
    返回数量。
  --offset
    optional    integer    query    **参数解释：**
    偏移量，从0开始。
  --view
    optional    string    query    **参数解释：**
    是否以简单模式展示commit，传值为simple时以简单模式展示，否则正常展示。
    **约束限制 **
    - simple, 以简单模式展示commit。
```

## 请求示例

1. 执行 `hcloud CodeArtsRepo ListMergeRequestCommits/v4 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo ListMergeRequestCommits/v4 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "merge_request_iid": 1,
    "repository_id": 1
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "view": "value"
  }
}
```

```bash
hcloud CodeArtsRepo ListMergeRequestCommits/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "author_name": "example_name",
  "authored_date": "2024-12-18T16:09:26+08:00",
  "committed_date": "2024-12-18T16:09:26+08:00",
  "committer_name": "2024-12-18T16:09:26+08:00",
  "created_at": "2024-12-18T16:09:26+08:00",
  "gpg_primary_key_id": "87E44B5F42161434",
  "id": "c31a08bc85418c82f96e70fed197781ad62d3891",
  "message": "更新 dev",
  "name": "example.com",
  "nick_name": "example_name",
  "open_gpg_verified": true,
  "parent_ids": [
    "ee792e378901e39008c6cbdd5bf01b056ba56e9b"
  ],
  "short_id": "c31a08bc",
  "tenant_name": "example_name",
  "title": "更新 dev",
  "user_name": "example_name",
  "verification_status": 1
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
