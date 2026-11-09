# DescribePermissionSet

根据权限集ID，查询指定权限集的详情信息。此操作只能由组织的管理账号或作为服务委托管理员的成员账号调用。

- 云服务：IdentityCenter（IdentityCenter）
- 接口版本：v1
- 请求方式：`GET /v1/instances/{{instance_id}}/permission-sets/{{permission_set_id}}`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Security-Token
    optional    string    header    如果正在使用临时安全凭据，则此header是必需的，该值是临时安全凭据的安全令牌（会话令牌）。
  --instance_id
    required    string    path    IAM Identity Center实例的全局唯一标识符（ID）
  --permission_set_id
    required    string    path    权限集的全局唯一标识符（ID）
```

## 请求示例

```bash
hcloud IdentityCenter DescribePermissionSet --cli-profile=profileName --instance_id=value --permission_set_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  permission_set
    string    包含权限集详细信息的对象
  permission_set.created_date
    integer    权限集的创建时间
  permission_set.description
    string    权限集的描述
  permission_set.name
    string    权限集的名称
  permission_set.permission_set_id
    string    权限集的唯一标识
  permission_set.relay_state
    string    用于在联合身份验证过程中重定向应用程序中的用户
  permission_set.session_duration
    string    应用程序用户会话在ISO-8601标准中有效的时间长度
  permission_set.permission_urn
    string    权限集的统一资源名称（URN）
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "permission_set": {
    "created_date": 1684794344964,
    "description": "示例权限集",
    "name": "example_0615",
    "permission_set_id": "ps-8603aaaaaaaa14bd",
    "permission_urn": "IdentityCenter::system:permissionSet:ps-8603aaaaaaaa14bd",
    "relay_state": "",
    "session_duration": "PT4H"
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
