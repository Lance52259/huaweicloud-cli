# CreateLoginProfileV5

该接口可以用于创建指定IAM用户的登录信息。

- 云服务：IAM（IAM）
- 接口版本：v5
- 请求方式：`POST /v5/users/{{user_id}}/login-profile`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --user_id
    required    string    path    IAM用户ID。
  --password
    required    string    body    IAM用户的密码。
  --password_reset_required
    required    boolean    body    IAM用户下次登录时是否需要修改密码。
```

## 请求示例

```bash
hcloud IAM CreateLoginProfileV5/v5 --cli-profile=profileName --user_id=value --password=value --password_reset_required=true
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "login_profile": {
    "created_at": "2023-09-13T08:03:10.781Z",
    "password_expires_at": "2023-09-13T08:03:10.781Z",
    "password_reset_required": true,
    "user_id": "user"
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
### 错误响应示例（HTTP 409）

```json
{
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
