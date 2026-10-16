# ShowMergeRequestVotesDetail

获取合并请求打分

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/repositories/{{repository_id}}/merge-requests/{{merge_request_iid}}/votes`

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
```

## 请求示例

```bash
hcloud CodeArtsRepo ShowMergeRequestVotesDetail/v4 --cli-profile=profileName --merge_request_iid=1 --repository_id=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "merge_request_creator": "zhangsan",
  "merge_request_id": 3276215,
  "scores": -1,
  "votes": [
    {
      "author_id": 57858,
      "author_name": "example_name",
      "author_username": "example_name",
      "avatar_url": "https://example.com/w3lab/rest/yellowpage/face/example_name/120",
      "created_at": "2025-06-10T17:22:44.249+08:00",
      "id": 801569,
      "last_committed_id": "709acacadc93b51470441375209278276c93af92",
      "score": 1,
      "updated_at": "2025-06-10T17:22:44.249+08:00"
    },
    {
      "author_id": 84986,
      "author_name": "zhangsan",
      "author_username": "ex",
      "avatar_url": "https://example.com/w3lab/rest/yellowpage/face/ex/120",
      "created_at": "2025-06-10T17:22:26.008+08:00",
      "id": 801568,
      "last_committed_id": "709acacadc93b51470441375209278276c93af92",
      "score": -2,
      "updated_at": "2025-06-10T17:22:26.008+08:00"
    }
  ]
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
