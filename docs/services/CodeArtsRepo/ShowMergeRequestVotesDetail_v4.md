# ShowMergeRequestVotesDetail

获取合并请求打分

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/repositories/{{repository_id}}/merge-requests/{{merge_request_iid}}/votes`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

## 响应结构

成功响应（HTTP 200）字段：

```text
  scores
    integer    **参数解释：**
    多人合计总分数。
  merge_request_id
    integer    **参数解释：**
    合并请求id。
  merge_request_creator
    string    **参数解释：**
    合并请求作者名。
  votes.[N].id
    integer    **参数解释：**
    打分记录的id。
  votes.[N].score
    integer    **参数解释：**
    分数。
  votes.[N].author_name
    string    **参数解释：**
    作者名。
  votes.[N].author_username
    string    **参数解释：**
    作者用户名。
  votes.[N].created_at
    string    **参数解释：**
    创建时间。
  votes.[N].updated_at
    string    **参数解释：**
    更新时间。
  votes.[N].last_committed_id
    string    **参数解释：**
    最后一次提交记录的id。
  votes.[N].author_id
    integer    **参数解释：**
    作者id。
  votes.[N].avatar_url
    string    **参数解释：**
    作者头像url。
  votes.[N].nick_name
    string    **参数解释：**
    作者昵称。
  votes.[N].tenant_name
    string    **参数解释：**
    作者租户名称。
```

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
