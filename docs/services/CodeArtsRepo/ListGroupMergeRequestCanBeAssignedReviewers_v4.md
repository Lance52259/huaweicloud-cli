# ListGroupMergeRequestCanBeAssignedReviewers

获取代码组检视人

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/groups/{{group_id}}/merge-requests/reviewers`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --group_id
    required    integer    path    **参数解释：**
    代码组id，代码组首页，Group ID后的数字Id
    **默认取值：**
    不涉及。
  --limit
    optional    integer    query    **参数解释：**
    返回数量。
  --offset
    optional    integer    query    **参数解释：**
    偏移量，从0开始。
```

## 请求示例

```bash
hcloud CodeArtsRepo ListGroupMergeRequestCanBeAssignedReviewers/v4 --cli-profile=profileName --group_id=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    integer    **参数解释：**
    用户id。
  name
    string    **参数解释：**
    用户名称。
  username
    string    **参数解释：**
    用户名。
  state
    string    **参数解释：**
    用户状态。
    **取值范围：**
    - active: 可用账户。
    - blocked: 被锁定用户。
    - error: 未查询到该用户。
  service_license_status
    integer    服务级权限状态 0：停用 1：启用
  avatar_url
    string    用户头像url
  avatar_path
    string    用户头像路径
  email
    string    用户邮箱
  name_cn
    string    用户中文名称
  web_url
    string    用户个人首页
  nick_name
    string    用户昵称
  tenant_name
    string    租户名称
  error_message
    string    **参数解释：**
    部分查询接口校验到传参里的用户权限不足或不存在时，返回该用户但该字段不为空用于提示。
```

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
    "service_license_status": null,
    "state": "active",
    "tenant_name": "test_tenant",
    "username": "c369c68f1ff84679b5a8ed904d8bff1c",
    "web_url": ""
  },
  {
    "avatar_path": "",
    "avatar_url": "",
    "email": "",
    "error_message": "",
    "id": 9125,
    "name": "dev_test1",
    "name_cn": "dev_test1",
    "nick_name": "dev1",
    "service_license_status": null,
    "state": "active",
    "tenant_name": "test_tenant1",
    "username": "c369c68f1ff84679b5a8ed904d8bff11",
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
