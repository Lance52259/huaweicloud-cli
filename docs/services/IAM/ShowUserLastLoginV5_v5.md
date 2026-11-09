# ShowUserLastLoginV5

该接口可以用于查询IAM用户的最后登录时间。

- 云服务：IAM（IAM）
- 接口版本：v5
- 请求方式：`GET /v5/users/{{user_id}}/last-login`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --user_id
    required    string    path    IAM用户ID。
```

## 请求示例

```bash
hcloud IAM ShowUserLastLoginV5/v5 --cli-profile=profileName --user_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  user_last_login.last_login_at
    string    IAM用户最后登录时间。若为null，则表示从未登录过。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "user_last_login": {
    "last_login_at": "2023-09-13T03:32:02.563Z"
  }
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
