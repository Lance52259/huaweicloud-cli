# ShowAverageEvaluation

获取合并请求的平均评价

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/repositories/{{repository_id}}/merge-requests/{{merge_request_iid}}/average-evaluation`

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
hcloud CodeArtsRepo ShowAverageEvaluation/v4 --cli-profile=profileName --merge_request_iid=1 --repository_id=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "average_evaluation_level": 4,
  "custom_evaluations": null,
  "evaluations": [
    {
      "content": 5,
      "created_at": "2025-06-20T19:10:59.028+08:00",
      "id": 119953,
      "level": 5,
      "merge_request_id": 3302539,
      "updated_at": "2025-06-20T19:10:59.028+08:00",
      "user": {
        "avatar_path": null,
        "avatar_url": "https://example.com/w3lab/rest/yellowpage/face/example_name/120",
        "email": "example_name_nobody@example.com",
        "id": 223385,
        "name": "example_name",
        "name_cn": "example_name example_name",
        "nick_name": null,
        "state": "active",
        "tenant_name": null,
        "username": "example_name",
        "web_url": "https://example.com/example_name"
      }
    }
  ],
  "merge_request_id": 3302539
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
