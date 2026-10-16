# ListRepositoryReviewAuthors

获取仓库下检视意见作者列表

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/repositories/{{repository_id}}/review-authors`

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
  --resolved_status
    required    string    query    **参数解释：**
    解决状态。
    **取值范围：**
    - resolved，已解决。
    - unresolved，未解决。  
    - all，全部。
  --limit
    optional    integer    query    **参数解释：**
    返回数量。
  --offset
    optional    integer    query    **参数解释：**
    偏移量，从0开始。
  --reviewers_filter
    optional    string    query    **参数解释：**
    根据检视人名字或用户名筛选意见。
```

## 请求示例

1. 执行 `hcloud CodeArtsRepo ListRepositoryReviewAuthors/v4 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo ListRepositoryReviewAuthors/v4 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "repository_id": 1
  },
  "query": {
    "limit": 1,
    "noteable_type": "value",
    "offset": 1,
    "resolved_status": "value",
    "reviewers_filter": "value"
  }
}
```

```bash
hcloud CodeArtsRepo ListRepositoryReviewAuthors/v4 --cli-profile=profileName --cli-jsonInput=request.json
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
    "avatar_path": "",
    "avatar_url": "",
    "email": "",
    "error_message": "",
    "id": 9124,
    "name": "dev_test",
    "name_cn": "dev_test",
    "nick_name": "dev",
    "service_license_status": 1,
    "state": "active",
    "tenant_name": "test_tenant",
    "username": "c369c68f1ff84679b5a8ed904d8bff1c",
    "web_url": ""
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
