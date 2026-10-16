# GetOauth2CredentialProvider

Gets details of an OAuth2 credential provider.

- 云服务：AgentIdentity（AgentIdentity）
- 接口版本：v1
- 请求方式：`GET /v1/oauth2-credential-providers/{{credential_provider_name}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --credential_provider_name
    required    string    path    The name of the credential provider.
```

## 请求示例

```bash
hcloud AgentIdentity GetOauth2CredentialProvider --cli-profile=profileName --credential_provider_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  credential_provider
    string    -
  credential_provider.callback_url
    string    OAuth2 提供方认证完成后跳转回调的 URL。
  credential_provider.client_secret
    string    -
  credential_provider.client_secret.secret_id
    string    The secret identifier.
  credential_provider.client_secret.secret_name
    string    The secret name.
  credential_provider.created_at
    string    -
  credential_provider.credential_provider_vendor
    string    -
  credential_provider.name
    string    -
  credential_provider.oauth2_provider_config_output
    string    -
  credential_provider.oauth2_provider_config_output.custom_oauth2_provider_config
    string    -
  credential_provider.oauth2_provider_config_output.custom_oauth2_provider_config.client_id
    string    -
  credential_provider.oauth2_provider_config_output.custom_oauth2_provider_config.oauth2_discovery
    string    -
  credential_provider.oauth2_provider_config_output.custom_oauth2_provider_config.oauth2_discovery.authorization_server_metadata
    string    -
  credential_provider.oauth2_provider_config_output.custom_oauth2_provider_config.oauth2_discovery.authorization_server_metadata.authorization_endpoint
    string    Authorization endpoint of the authorization server.
  credential_provider.oauth2_provider_config_output.custom_oauth2_provider_config.oauth2_discovery.authorization_server_metadata.issuer
    string    Issuer identifier of the authorization server.
  credential_provider.oauth2_provider_config_output.custom_oauth2_provider_config.oauth2_discovery.authorization_server_metadata.response_types
    array    Supported response types.
  credential_provider.oauth2_provider_config_output.custom_oauth2_provider_config.oauth2_discovery.authorization_server_metadata.token_endpoint
    string    Token endpoint of the authorization server.
  credential_provider.oauth2_provider_config_output.custom_oauth2_provider_config.oauth2_discovery.authorization_server_metadata.token_endpoint_auth_methods
    array    Client authentication methods supported by the token endpoint.
  credential_provider.oauth2_provider_config_output.custom_oauth2_provider_config.oauth2_discovery.discovery_url
    string    -
  credential_provider.oauth2_provider_config_output.github_oauth2_provider_config
    string    -
  credential_provider.oauth2_provider_config_output.github_oauth2_provider_config.client_id
    string    -
  credential_provider.oauth2_provider_config_output.github_oauth2_provider_config.oauth2_discovery
    string    -
  credential_provider.oauth2_provider_config_output.github_oauth2_provider_config.oauth2_discovery.authorization_server_metadata
    string    -
  credential_provider.oauth2_provider_config_output.github_oauth2_provider_config.oauth2_discovery.authorization_server_metadata.authorization_endpoint
    string    Authorization endpoint of the authorization server.
  credential_provider.oauth2_provider_config_output.github_oauth2_provider_config.oauth2_discovery.authorization_server_metadata.issuer
    string    Issuer identifier of the authorization server.
  credential_provider.oauth2_provider_config_output.github_oauth2_provider_config.oauth2_discovery.authorization_server_metadata.response_types
    array    Supported response types.
  credential_provider.oauth2_provider_config_output.github_oauth2_provider_config.oauth2_discovery.authorization_server_metadata.token_endpoint
    string    Token endpoint of the authorization server.
  credential_provider.oauth2_provider_config_output.github_oauth2_provider_config.oauth2_discovery.authorization_server_metadata.token_endpoint_auth_methods
    array    Client authentication methods supported by the token endpoint.
  credential_provider.oauth2_provider_config_output.github_oauth2_provider_config.oauth2_discovery.discovery_url
    string    -
  credential_provider.oauth2_provider_config_output.google_oauth2_provider_config
    string    -
  credential_provider.oauth2_provider_config_output.google_oauth2_provider_config.client_id
    string    -
  credential_provider.oauth2_provider_config_output.google_oauth2_provider_config.oauth2_discovery
    string    -
  credential_provider.oauth2_provider_config_output.google_oauth2_provider_config.oauth2_discovery.authorization_server_metadata
    string    -
  credential_provider.oauth2_provider_config_output.google_oauth2_provider_config.oauth2_discovery.authorization_server_metadata.authorization_endpoint
    string    Authorization endpoint of the authorization server.
  credential_provider.oauth2_provider_config_output.google_oauth2_provider_config.oauth2_discovery.authorization_server_metadata.issuer
    string    Issuer identifier of the authorization server.
  credential_provider.oauth2_provider_config_output.google_oauth2_provider_config.oauth2_discovery.authorization_server_metadata.response_types
    array    Supported response types.
  credential_provider.oauth2_provider_config_output.google_oauth2_provider_config.oauth2_discovery.authorization_server_metadata.token_endpoint
    string    Token endpoint of the authorization server.
  credential_provider.oauth2_provider_config_output.google_oauth2_provider_config.oauth2_discovery.authorization_server_metadata.token_endpoint_auth_methods
    array    Client authentication methods supported by the token endpoint.
  credential_provider.oauth2_provider_config_output.google_oauth2_provider_config.oauth2_discovery.discovery_url
    string    -
  credential_provider.oauth2_provider_config_output.microsoft_oauth2_provider_config
    string    -
  credential_provider.oauth2_provider_config_output.microsoft_oauth2_provider_config.client_id
    string    -
  credential_provider.oauth2_provider_config_output.microsoft_oauth2_provider_config.oauth2_discovery
    string    -
  credential_provider.oauth2_provider_config_output.microsoft_oauth2_provider_config.oauth2_discovery.authorization_server_metadata
    string    -
  credential_provider.oauth2_provider_config_output.microsoft_oauth2_provider_config.oauth2_discovery.authorization_server_metadata.authorization_endpoint
    string    Authorization endpoint of the authorization server.
  credential_provider.oauth2_provider_config_output.microsoft_oauth2_provider_config.oauth2_discovery.authorization_server_metadata.issuer
    string    Issuer identifier of the authorization server.
  credential_provider.oauth2_provider_config_output.microsoft_oauth2_provider_config.oauth2_discovery.authorization_server_metadata.response_types
    array    Supported response types.
  credential_provider.oauth2_provider_config_output.microsoft_oauth2_provider_config.oauth2_discovery.authorization_server_metadata.token_endpoint
    string    Token endpoint of the authorization server.
  credential_provider.oauth2_provider_config_output.microsoft_oauth2_provider_config.oauth2_discovery.authorization_server_metadata.token_endpoint_auth_methods
    array    Client authentication methods supported by the token endpoint.
  credential_provider.oauth2_provider_config_output.microsoft_oauth2_provider_config.oauth2_discovery.discovery_url
    string    -
  credential_provider.tags
    array    自定义标签列表。
  credential_provider.tags.key
    string    标签键，可以包含任意语种字母、数字、空格以及"_"、"."、":"、"="、"+"、"-"、"@"符号的任意组合，但是首尾不能包含空格以及不能使用"\_sys\_"为开头，长度范围[1,128]。
  credential_provider.tags.value
    string    标签值，可以包含任意语种字母、数字、空格以及"_"、"."、":"、"/"、"="、"+"、"-"、"@"符号的任意组合，可以是空字符串，长度范围[0,255]。
  credential_provider.updated_at
    string    -
  credential_provider.urn
    string    凭证提供者的唯一资源名称（URN）。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "credential_provider": {
    "callback_url": "string",
    "client_secret": {
      "secret_id": "string",
      "secret_name": "string"
    },
    "created_at": "2025-01-01T00:00:00Z",
    "credential_provider_vendor": "MicrosoftOauth2",
    "name": "string",
    "oauth2_provider_config_output": {
      "custom_oauth2_provider_config": {
        "client_id": "string",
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
      },
      "github_oauth2_provider_config": {
        "client_id": "string",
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
      },
      "google_oauth2_provider_config": {
        "client_id": "string",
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
      },
      "microsoft_oauth2_provider_config": {
        "client_id": "string",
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
    },
    "tags": [
      {
        "key": "string",
        "value": "string"
      }
    ],
    "updated_at": "2025-01-01T00:00:00Z",
    "urn": "string"
  }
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
### 错误响应示例（HTTP 404）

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
