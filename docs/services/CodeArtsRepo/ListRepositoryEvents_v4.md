# ListRepositoryEvents

获取仓库动态（当前仅开放推送动态）

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/repositories/{{repository_id}}/events`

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
  --after
    optional    string    query    **参数解释：**
    结束日期。
  --author_id
    optional    integer    query    **参数解释：**
    操作者id。
  --before
    optional    string    query    **参数解释：**
    开始日期。
  --filter
    optional    string    query    **参数解释：**
    动态类型。
    **约束限制：**
    - all，表示全部。
    - push，表示推送。
  --limit
    optional    integer    query    **参数解释：**
    返回数量。
  --offset
    optional    integer    query    **参数解释：**
    偏移量，从0开始。
```

## 请求示例

1. 执行 `hcloud CodeArtsRepo ListRepositoryEvents/v4 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo ListRepositoryEvents/v4 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "repository_id": 1
  },
  "query": {
    "after": "value",
    "author_id": 1,
    "before": "value",
    "filter": "value",
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud CodeArtsRepo ListRepositoryEvents/v4 --cli-profile=profileName --cli-jsonInput=request.json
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
    "action_name": "pushed new",
    "author": {
      "avatar_url": "",
      "id": 9124,
      "name": "dev_test",
      "name_cn": "dev_test",
      "nick_name": "dev",
      "state": "active",
      "tenant_name": "test_tenant",
      "username": "c369c68f1ff84679b5a8ed904d8bff1c"
    },
    "author_id": 9124,
    "author_username": "c369c68f1ff84679b5a8ed904d8bff1c",
    "created_at": "2024-08-21T06:21:22Z",
    "push_data": {
      "action": "created",
      "commit_count": 0,
      "commit_from": null,
      "commit_title": null,
      "commit_to": "17933c207b320a74dc10af80e0d9d9720a90dd5e",
      "ref": "asdsada#fasdasda",
      "ref_type": "branch"
    },
    "repository_id": 2111694664,
    "repository_name": "lhtest00002/RepoProtal"
  }
]
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "CH.00000001",
  "error_msg": "未识别到用户认证信息"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "CH.00401008",
  "error_msg": "您没有操作权限，请升级权限后重试。"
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
