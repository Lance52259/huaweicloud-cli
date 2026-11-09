# ListSessions

查询指定用户的登录会话信息。此操作只能由组织的管理账号或作为服务委托管理员的成员账号调用。

- 云服务：IdentityCenterStore（IdentityCenterStore）
- 接口版本：v1
- 请求方式：`GET /v1/identity-stores/{{identity_store_id}}/users/{{user_id}}/sessions`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Security-Token
    optional    string    header    如果正在使用临时安全凭据，则此header是必需的，该值是临时安全凭据的安全令牌（会话令牌）。
  --identity_store_id
    required    string    path    身份源的全局唯一标识符（ID）
  --user_id
    required    string    path    身份源中IdentityCenter用户的全局唯一标识符（ID）
```

## 请求示例

```bash
hcloud IdentityCenterStore ListSessions --cli-profile=profileName --identity_store_id=value --user_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  session_list.[N].creation_time
    integer    会话创建时间
  session_list.[N].ip_address
    string    用户IP地址
  session_list.[N].session_id
    string    会话ID
  session_list.[N].session_not_valid_after
    integer    会话失效时间
  session_list.[N].user_agent
    string    用户客户端信息
  session_list.[N].user_id
    string    用户唯一标识ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "session_list": [
    {
      "creation_time": 1753858567,
      "ip_address": "your ip",
      "session_id": "ea70c04b-d510-41c7-b0d1-51d56xxxx",
      "session_not_valid_after": 1753887367,
      "user_agent": "[Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/138.0.0.0 Safari/537.36]",
      "user_id": "201dca3f-965b-4311-xxxx-xxxx"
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
