# GetResourceOauth2Token

Returns the OAuth2.0 token for the specified resource using the configured flow

- 云服务：AgentIdentity（AgentIdentity）
- 接口版本：v1
- 请求方式：`POST /v1/oauth2/token`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --oauth2_flow
    required    string    body    Type of OAuth2 flow to perform
  --resource_credential_provider_name
    required    string    body    Name of the resource's credential provider
  --custom_parameters.{*}
    optional    string    body    Additional custom parameters for the authorization request (does not override standard OAuth2 parameters)
  --custom_state
    optional    string    body    Opaque string for CSRF protection (returned in callback URL response as standard state parameter)
  --force_authentication
    optional    boolean    body    Whether to initiate a new 3LO flow regardless of existing sessions
  --resource_oauth2_return_url
    optional    string    body    Callback URL to redirect after token retrieval (must be configured for workload identity)
  --scopes.[N]
    optional    array<string>    body    OAuth scopes being requested (coarse-grained permissions, supplemented by rich_authorization_details for fine-grained control)
  --session_uri
    optional    string    body    Unique identifier for the user's authentication session (tracks OAuth2 flow state)
  --workload_access_token
    optional    string    body    Identity token of the workload requesting the OAuth2 token
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud AgentIdentity GetResourceOauth2Token --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AgentIdentity GetResourceOauth2Token --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "custom_parameters": {
      "{*}": "value"
    },
    "custom_state": "string",
    "force_authentication": true,
    "oauth2_flow": "USER_FEDERATION",
    "resource_credential_provider_name": "string",
    "resource_oauth2_return_url": "string",
    "scopes": [
      {}
    ],
    "session_uri": "string",
    "workload_access_token": "string"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud AgentIdentity GetResourceOauth2Token --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  access_token
    string    OAuth2.0 access token to use (embedded with RAR authorization details claims if rich_authorization_details were requested)
  authorization_url
    string    URL to initiate authorization (provided when user authorization is required, includes encoded RAR details for user consent)
  session_status
    string    Status of the user's authorization session (determines next steps in OAuth2 flow)
  session_uri
    string    Unique identifier for the user's authentication session (matches request session_uri)
  expires_at
    string    Absolute expiration time of the access token in RFC 3339 format, UTC timezone.
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "access_token": "string",
  "authorization_url": "string",
  "expires_at": "2026-04-29T03:47:57Z",
  "session_status": "IN_PROGRESS",
  "session_uri": "string"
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
