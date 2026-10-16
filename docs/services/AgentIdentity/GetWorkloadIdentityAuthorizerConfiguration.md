# GetWorkloadIdentityAuthorizerConfiguration

Gets the authorizer configuration of a workload identity.

- 云服务：AgentIdentity（AgentIdentity）
- 接口版本：v1
- 请求方式：`GET /v1/workload-identities/{{workload_identity_name}}/authorizer-configuration`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --workload_identity_name
    required    string    path    The name of the workload identity.
```

## 请求示例

```bash
hcloud AgentIdentity GetWorkloadIdentityAuthorizerConfiguration --cli-profile=profileName --workload_identity_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  workload_identity_authorizer_configuration
    string    -
  workload_identity_authorizer_configuration.authorizer_configuration
    string    -
  workload_identity_authorizer_configuration.authorizer_configuration.custom_jwt
    string    -
  workload_identity_authorizer_configuration.authorizer_configuration.custom_jwt.allowed_audience
    array    -
  workload_identity_authorizer_configuration.authorizer_configuration.custom_jwt.allowed_clients
    array    -
  workload_identity_authorizer_configuration.authorizer_configuration.custom_jwt.allowed_scopes
    array    -
  workload_identity_authorizer_configuration.authorizer_configuration.custom_jwt.custom_claims
    array    Custom claim validation rules applied to inbound JWTs.
  workload_identity_authorizer_configuration.authorizer_configuration.custom_jwt.custom_claims.authorizing_claim_match_value
    string    -
  workload_identity_authorizer_configuration.authorizer_configuration.custom_jwt.custom_claims.authorizing_claim_match_value.claim_match_operator
    string    Defines the relationship between the claim field value and the value or values you're matching for.
  workload_identity_authorizer_configuration.authorizer_configuration.custom_jwt.custom_claims.authorizing_claim_match_value.claim_match_value
    string    -
  workload_identity_authorizer_configuration.authorizer_configuration.custom_jwt.custom_claims.authorizing_claim_match_value.claim_match_value.match_value_string
    string    The string value to match for.
  workload_identity_authorizer_configuration.authorizer_configuration.custom_jwt.custom_claims.authorizing_claim_match_value.claim_match_value.match_value_string_list
    array    -
  workload_identity_authorizer_configuration.authorizer_configuration.custom_jwt.custom_claims.inbound_token_claim_name
    string    The name of the custom claim field to check.
  workload_identity_authorizer_configuration.authorizer_configuration.custom_jwt.custom_claims.inbound_token_claim_value_type
    string    The data type of the claim value to check for.
  workload_identity_authorizer_configuration.authorizer_configuration.custom_jwt.discovery_url
    string    -
  workload_identity_authorizer_configuration.authorizer_configuration.key_auth
    string    -
  workload_identity_authorizer_configuration.authorizer_configuration.key_auth.api_keys
    array    -
  workload_identity_authorizer_configuration.authorizer_configuration.key_auth.api_keys.api_key
    string    The API key values. During rotation, any one of the keys can be used. If empty, a random string will be generated.
  workload_identity_authorizer_configuration.authorizer_configuration.key_auth.api_keys.api_key_name
    string    The name of the API key.
  workload_identity_authorizer_configuration.authorizer_type
    string    -
  workload_identity_authorizer_configuration.workload_identity_name
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "workload_identity_authorizer_configuration": {
    "authorizer_configuration": {
      "custom_jwt": {
        "allowed_audience": [
          "string"
        ],
        "allowed_clients": [
          "string"
        ],
        "allowed_scopes": [
          "string"
        ],
        "custom_claims": [
          {
            "authorizing_claim_match_value": {
              "claim_match_operator": "EQUALS",
              "claim_match_value": {
                "match_value_string": "acme"
              }
            },
            "inbound_token_claim_name": "tenant",
            "inbound_token_claim_value_type": "STRING"
          },
          {
            "authorizing_claim_match_value": {
              "claim_match_operator": "CONTAINS_ANY",
              "claim_match_value": {
                "match_value_string_list": [
                  "admin",
                  "editor"
                ]
              }
            },
            "inbound_token_claim_name": "roles",
            "inbound_token_claim_value_type": "STRING_ARRAY"
          }
        ],
        "discovery_url": "string"
      },
      "key_auth": {
        "api_keys": [
          {
            "api_key": "string",
            "api_key_name": "string"
          }
        ]
      }
    },
    "authorizer_type": "CUSTOM_JWT",
    "workload_identity_name": "string"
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
