# ShowAverageEvaluation

获取合并请求的平均评价

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/repositories/{{repository_id}}/merge-requests/{{merge_request_iid}}/average-evaluation`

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
hcloud CodeArtsRepo ShowAverageEvaluation/v4 --cli-profile=profileName --merge_request_iid=1 --repository_id=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  merge_request_id
    integer    **参数解释：**
    合并请求id。
  average_evaluation_level
    number    **参数解释：**
    评价平均分。
  evaluations.[N].id
    integer    **参数解释：**
    评价id。
  evaluations.[N].merge_request_id
    integer    **参数解释：**
    合并请求id。
  evaluations.[N].level
    integer    **参数解释：**
    分数。
  evaluations.[N].created_at
    string    **参数解释：**
    创建时间。
  evaluations.[N].updated_at
    string    **参数解释：**
    更新时间。
  evaluations.[N].content
    string    **参数解释：**
    评价文本内容。
  evaluations.[N].user.id
    integer    **参数解释：**
    用户id。
  evaluations.[N].user.name
    string    **参数解释：**
    用户名称。
  evaluations.[N].user.username
    string    **参数解释：**
    用户名。
  evaluations.[N].user.state
    string    **参数解释：**
    用户状态。
    **取值范围：**
    - active: 可用账户。
    - blocked: 被锁定用户。
    - error: 未查询到该用户。
  evaluations.[N].user.service_license_status
    integer    服务级权限状态 0：停用 1：启用
  evaluations.[N].user.avatar_url
    string    用户头像url
  evaluations.[N].user.avatar_path
    string    用户头像路径
  evaluations.[N].user.email
    string    用户邮箱
  evaluations.[N].user.name_cn
    string    用户中文名称
  evaluations.[N].user.web_url
    string    用户个人首页
  evaluations.[N].user.nick_name
    string    用户昵称
  evaluations.[N].user.tenant_name
    string    租户名称
  evaluations.[N].user.error_message
    string    **参数解释：**
    部分查询接口校验到传参里的用户权限不足或不存在时，返回该用户但该字段不为空用于提示。
  custom_evaluations.[N].evaluation_type_id
    integer    **参数解释：**
    自定义评价维度id。
  custom_evaluations.[N].name
    string    **参数解释：**
    自定义评价维度名称。
  custom_evaluations.[N].level
    number    **参数解释：**
    自定义评价维度平均分。
```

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
