# CreateOauth2CredentialProvider

Creates a new OAuth2 credential provider.

- 云服务：AgentIdentity（AgentIdentity）
- 接口版本：v1
- 请求方式：`POST /v1/oauth2-credential-providers`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --credential_provider_vendor
    required    string    body    Supported OAuth2 provider vendors.
  --name
    required    string    body    The name of the credential provider.
  --oauth2_provider_config_input.custom_oauth2_provider_config.client_id
    optional    string    body    Client ID for OAuth2 application.
  --oauth2_provider_config_input.custom_oauth2_provider_config.client_secret
    optional    string    body    Client secret for OAuth2 application.
  --oauth2_provider_config_input.custom_oauth2_provider_config.oauth2_discovery.authorization_server_metadata.authorization_endpoint
    optional    string    body    Authorization endpoint of the authorization server.
  --oauth2_provider_config_input.custom_oauth2_provider_config.oauth2_discovery.authorization_server_metadata.issuer
    optional    string    body    Issuer identifier of the authorization server.
  --oauth2_provider_config_input.custom_oauth2_provider_config.oauth2_discovery.authorization_server_metadata.response_types.[N]
    optional    array<string>    body    Supported response types.
  --oauth2_provider_config_input.custom_oauth2_provider_config.oauth2_discovery.authorization_server_metadata.token_endpoint
    optional    string    body    Token endpoint of the authorization server.
  --oauth2_provider_config_input.custom_oauth2_provider_config.oauth2_discovery.authorization_server_metadata.token_endpoint_auth_methods.[N]
    optional    array<string>    body    Client authentication methods supported by the token endpoint.
  --oauth2_provider_config_input.custom_oauth2_provider_config.oauth2_discovery.discovery_url
    optional    string    body    This URL is used to fetch OpenID Connect configuration.
  --oauth2_provider_config_input.github_oauth2_provider_config.client_id
    optional    string    body    Client ID for OAuth2 application.
  --oauth2_provider_config_input.github_oauth2_provider_config.client_secret
    optional    string    body    Client secret for OAuth2 application.
  --oauth2_provider_config_input.google_oauth2_provider_config.client_id
    optional    string    body    Client ID for OAuth2 application.
  --oauth2_provider_config_input.google_oauth2_provider_config.client_secret
    optional    string    body    Client secret for OAuth2 application.
  --oauth2_provider_config_input.microsoft_oauth2_provider_config.client_id
    optional    string    body    Client ID for OAuth2 application.
  --oauth2_provider_config_input.microsoft_oauth2_provider_config.client_secret
    optional    string    body    Client secret for OAuth2 application.
  --oauth2_provider_config_input.microsoft_oauth2_provider_config.tenant_id
    optional    string    body    The tenant ID for the Microsoft OAuth2 provider.
  --tags.[N].key
    optional    string    body    标签键，可以包含任意语种字母、数字、空格以及"_"、"."、":"、"="、"+"、"-"、"@"符号的任意组合，但是首尾不能包含空格以及不能使用"\_sys\_"为开头，长度范围[1,128]。
  --tags.[N].value
    optional    string    body    标签值，可以包含任意语种字母、数字、空格以及"_"、"."、":"、"/"、"="、"+"、"-"、"@"符号的任意组合，可以是空字符串，长度范围[0,255]。
```

## 请求示例

1. 执行 `hcloud AgentIdentity CreateOauth2CredentialProvider --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AgentIdentity CreateOauth2CredentialProvider --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "credential_provider_vendor": "value",
    "name": "value",
    "oauth2_provider_config_input": {
      "custom_oauth2_provider_config": {
        "client_id": "value",
        "client_secret": "value",
        "oauth2_discovery": {
          "authorization_server_metadata": {
            "authorization_endpoint": "value",
            "issuer": "value",
            "response_types": [
              {}
            ],
            "token_endpoint": "value",
            "token_endpoint_auth_methods": [
              {}
            ]
          },
          "discovery_url": "value"
        }
      },
      "github_oauth2_provider_config": {
        "client_id": "value",
        "client_secret": "value"
      },
      "google_oauth2_provider_config": {
        "client_id": "value",
        "client_secret": "value"
      },
      "microsoft_oauth2_provider_config": {
        "client_id": "value",
        "client_secret": "value",
        "tenant_id": "value"
      }
    },
    "tags": [
      {
        "key": "value",
        "value": "value"
      }
    ]
  }
}
```

```bash
hcloud AgentIdentity CreateOauth2CredentialProvider --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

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

### 成功响应示例（HTTP 201）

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
### 错误响应示例（HTTP 409）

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

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
