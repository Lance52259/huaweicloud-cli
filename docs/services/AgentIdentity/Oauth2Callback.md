# Oauth2Callback

OAuth2 redirect callback endpoint to receive authorization result after user consent/denial

- 云服务：AgentIdentity（AgentIdentity）
- 接口版本：v1
- 请求方式：`GET /v1/oauth2/callback/{{credential_provider_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud AgentIdentity Oauth2Callback --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AgentIdentity Oauth2Callback --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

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

```bash
hcloud AgentIdentity Oauth2Callback --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
