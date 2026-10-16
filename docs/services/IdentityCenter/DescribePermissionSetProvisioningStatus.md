# DescribePermissionSetProvisioningStatus

根据请求Id，查询权限集预分配状态的详情信息。此操作只能由组织的管理账号或作为服务委托管理员的成员账号调用。

- 云服务：IdentityCenter（IdentityCenter）
- 接口版本：v1
- 请求方式：`GET /v1/instances/{{instance_id}}/permission-sets/provisioning-status/{{request_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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
hcloud IdentityCenter DescribePermissionSetProvisioningStatus --cli-profile=profileName --instance_id=value --request_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "permission_set_provisioning_status": {
    "account_id": "5146d03d8aaaaaaaaaaaabbae60620a5",
    "created_date": "1677175760379",
    "failure_reason": "",
    "permission_set_id": "ps-8603aaaaaaaa14bd",
    "request_id": "a1177591c8c7c49238e60563d34cad92",
    "status": "SUCCEEDED"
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
