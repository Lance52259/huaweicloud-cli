# ListBearerTokens

查询访问令牌列表。此操作只能由组织的管理账号或作为服务委托管理员的成员账号调用。

- 云服务：IdentityCenterStore（IdentityCenterStore）
- 接口版本：v1
- 请求方式：`GET /v1/identity-stores/{{identity_store_id}}/tenant/{{tenant_id}}/bearer-token`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Security-Token
    optional    string    header    如果正在使用临时安全凭据，则此header是必需的，该值是临时安全凭据的安全令牌（会话令牌）。
  --identity_store_id
    required    string    path    身份源的全局唯一标识符（ID）
  --tenant_id
    required    string    path    自动预置配置的全局唯一标识符（ID）
```

## 请求示例

```bash
hcloud IdentityCenterStore ListBearerTokens --cli-profile=profileName --identity_store_id=value --tenant_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  bearer_tokens.[N].creation_time
    number    创建时间
  bearer_tokens.[N].expiration_time
    number    过期时间
  bearer_tokens.[N].token_id
    string    访问令牌全局唯一标识（ID）
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "bearer_tokens": [
    {
      "creation_time": 1754277891140,
      "expiration_time": 1785813891000,
      "token_id": "5bd76fe3-48cc-4e4b-a235-a4e6xxxx"
    },
    {
      "creation_time": 1754278569276,
      "expiration_time": 1785814569000,
      "token_id": "715ad873-3b32-48a3-a08f-50fxxxxxx7"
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

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
