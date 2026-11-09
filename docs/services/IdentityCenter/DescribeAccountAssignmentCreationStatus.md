# DescribeAccountAssignmentCreationStatus

根据请求ID，查询指定IAM Identity Center实例下的账户分配创建状态详情信息。此操作只能由组织的管理账号或作为服务委托管理员的成员账号调用。

- 云服务：IdentityCenter（IdentityCenter）
- 接口版本：v1
- 请求方式：`GET /v1/instances/{{instance_id}}/account-assignments/creation-status/{{request_id}}`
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
  --request_id
    required    string    path    请求的唯一标识
```

## 请求示例

```bash
hcloud IdentityCenter DescribeAccountAssignmentCreationStatus --cli-profile=profileName --instance_id=value --request_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  account_assignment_creation_status
    string    描述权限集操作执行状态的对象
  account_assignment_creation_status.created_date
    integer    创建日期
  account_assignment_creation_status.failure_reason
    string    失败原因
  account_assignment_creation_status.permission_set_id
    string    权限集唯一标识
  account_assignment_creation_status.principal_id
    string    IAM身份中心中的一个实体身份唯一标识，例如用户或用户组
  account_assignment_creation_status.principal_type
    string    操作的实体类型
  account_assignment_creation_status.request_id
    string    请求唯一标识
  account_assignment_creation_status.status
    string    权限集授权状态
  account_assignment_creation_status.target_id
    string    目标实体的唯一标识
  account_assignment_creation_status.target_type
    string    实体类型
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "account_assignment_creation_status": {
    "created_date": 1677175760379,
    "failure_reason": "",
    "permission_set_id": "ps-8603aaaaaaaa14bd",
    "principal_id": "ac6aa714-daa7-1aaa-aaa2-6715aaaa4dd9",
    "principal_type": "USER",
    "request_id": "9238e6aaaaaaaaaaaaaaaaaaaa4cad92",
    "status": "IN_PROGRESS",
    "target_id": "5146d03d8aaaaaaaaaaaabbae60620a5",
    "target_type": "ACCOUNT"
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
