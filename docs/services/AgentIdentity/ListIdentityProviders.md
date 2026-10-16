# ListIdentityProviders

Lists identity providers.

- 云服务：AgentIdentity（AgentIdentity）
- 接口版本：v1
- 请求方式：`GET /v1/identity-providers`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
```

## 请求示例

```bash
hcloud AgentIdentity ListIdentityProviders --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  identity_providers
    array    List of identity providers.
  identity_providers.display_name
    string    Display name of the identity provider.
  identity_providers.identity_provider
    string    -
  identity_providers.oauth2_discovery
    string    -
  identity_providers.oauth2_discovery.authorization_server_metadata
    string    -
  identity_providers.oauth2_discovery.authorization_server_metadata.authorization_endpoint
    string    Authorization endpoint of the authorization server.
  identity_providers.oauth2_discovery.authorization_server_metadata.issuer
    string    Issuer identifier of the authorization server.
  identity_providers.oauth2_discovery.authorization_server_metadata.response_types
    array    Supported response types.
  identity_providers.oauth2_discovery.authorization_server_metadata.token_endpoint
    string    Token endpoint of the authorization server.
  identity_providers.oauth2_discovery.authorization_server_metadata.token_endpoint_auth_methods
    array    Client authentication methods supported by the token endpoint.
  identity_providers.oauth2_discovery.discovery_url
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "identity_providers": [
    {
      "display_name": "string",
      "identity_provider": "string",
      "oauth2_discovery": {
        "authorization_server_metadata": {
          "authorization_endpoint": "string",
          "issuer": "string",
          "response_types": [
            "string"
          ],
          "token_endpoint": "string",
          "token_endpoint_auth_methods": [
            "string"
          ]
        },
        "discovery_url": "string"
      }
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
