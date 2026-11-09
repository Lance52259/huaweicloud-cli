# CreateWorkloadAccessTokenForUserId

Retrieves a workload access token for agentic workloads acting on behalf of a user, using the user's ID

- 云服务：AgentIdentity（AgentIdentity）
- 接口版本：v1
- 请求方式：`POST /v1/workload-access-token-for-user-id`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --user_id
    required    string    body    The ID of the user for whom to retrieve the access token
  --workload_name
    required    string    body    The unique identifier for the registered workload
```

## 请求示例

```bash
hcloud AgentIdentity CreateWorkloadAccessTokenForUserId --cli-profile=profileName --user_id=value --workload_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  workload_access_token
    string    An opaque token representing the identity of both the workload and the user (or just the workload if not acting on behalf of a user)
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "workload_access_token": "string"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "encoded_authorization_message": "string",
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
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```
### 错误响应示例（HTTP 429）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```
### 错误响应示例（HTTP 500）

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
