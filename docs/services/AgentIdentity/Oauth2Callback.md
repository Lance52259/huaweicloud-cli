# Oauth2Callback

OAuth2 redirect callback endpoint to receive authorization result after user consent/denial

- 云服务：AgentIdentity（AgentIdentity）
- 接口版本：v1
- 请求方式：`GET /v1/oauth2/callback/{{credential_provider_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --credential_provider_id
    required    string    path    Unique identifier of the credential provider
  --state
    required    string    query    OAuth2.0 Standard CSRF Protection State - opaque string, echo of original request state. PRESENT FOR BOTH SUCCESS AND ERROR.
  --code
    optional    string    query    OAuth2.0 Standard Authorization Code - one-time use, short-lived token for access token exchange. Present ONLY on successful authorization.
  --error
    optional    string    query    OAuth2.0 Standard Error Code - present ONLY on authorization failure (denial/expiry/invalid). e.g. access_denied, invalid_scope, server_error
  --error_description
    optional    string    query    OAuth2.0 Standard Error Description - human-readable error message, paired with error param, URL-encoded for safe transmission
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud AgentIdentity Oauth2Callback --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AgentIdentity Oauth2Callback --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "credential_provider_id": "value"
  },
  "query": {
    "code": "value",
    "error": "value",
    "error_description": "value",
    "state": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud AgentIdentity Oauth2Callback --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
