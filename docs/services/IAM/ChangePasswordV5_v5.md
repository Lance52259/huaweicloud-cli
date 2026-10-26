# ChangePasswordV5

该接口可以用于IAM用户修改自己的密码。

- 云服务：IAM（IAM）
- 接口版本：v5
- 请求方式：`POST /v5/caller-password`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --new_password
    required    string    body    IAM用户的新密码。
  --old_password
    required    string    body    IAM用户的旧密码。
```

## 请求示例

```bash
hcloud IAM ChangePasswordV5/v5 --cli-profile=profileName --new_password=value --old_password=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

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
