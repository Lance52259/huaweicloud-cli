# ListIdentityStoreAssociation

获取IAM身份中心服务实例中的身份源配置信息。此操作只能由组织的管理账号或作为服务委托管理员的成员账号调用。

- 云服务：IdentityCenter（IdentityCenter）
- 接口版本：v1
- 请求方式：`GET /v1/instances/{{instance_id}}/identity-store-associations`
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
```

## 请求示例

```bash
hcloud IdentityCenter ListIdentityStoreAssociation --cli-profile=profileName --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  identity_store_associations.[N].identity_store_id
    string    关联到IAM身份中心实例的身份源的全局唯一标识符（ID）。
  identity_store_associations.[N].identity_store_type
    string    身份源类型
  identity_store_associations.[N].authentication_type
    string    登录认证类型
  identity_store_associations.[N].provisioning_type.[N]
    array<string>    预配类型
  identity_store_associations.[N].status
    string    身份源是否启用状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "identity_store_associations": [
    {
      "authentication_type": "SAML_2.0",
      "identity_store_id": "d-xxxxx",
      "identity_store_type": "UserPool",
      "provisioning_type": [
        "DEFAULT"
      ],
      "status": "ENABLED"
    }
  ]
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
