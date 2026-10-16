# UpdateWorkloadIdentity

Updates an existing workload identity.

- 云服务：AgentIdentity（AgentIdentity）
- 接口版本：v1
- 请求方式：`PUT /v1/workload-identities/{{workload_identity_name}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --workload_identity_name
    required    string    path    The name of the workload identity.
  --allowed_resource_oauth2_return_urls.[N]
    optional    array<string>    body    The list item of allowed OAuth2 return URLs for resources associated with this workload identity.
  --authorizer_configuration.custom_jwt.allowed_audience.[N]
    optional    array<string>    body    Audience values allowed for inbound JWT validation.
  --authorizer_configuration.custom_jwt.allowed_clients.[N]
    optional    array<string>    body    Client identifiers allowed for inbound JWT validation.
  --authorizer_configuration.custom_jwt.allowed_scopes.[N]
    optional    array<string>    body    Scope values allowed for inbound JWT validation.
  --authorizer_configuration.custom_jwt.custom_claims.[N].authorizing_claim_match_value.claim_match_operator
    optional    string    body    Defines the relationship between the claim field value and the value or values you're matching for.
  --authorizer_configuration.custom_jwt.custom_claims.[N].authorizing_claim_match_value.claim_match_value.match_value_string
    optional    string    body    The string value to match for.
  --authorizer_configuration.custom_jwt.custom_claims.[N].authorizing_claim_match_value.claim_match_value.match_value_string_list.[N]
    optional    array<string>    body    A string item in the match value list.
  --authorizer_configuration.custom_jwt.custom_claims.[N].inbound_token_claim_name
    optional    string    body    The name of the custom claim field to check.
  --authorizer_configuration.custom_jwt.custom_claims.[N].inbound_token_claim_value_type
    optional    string    body    The data type of the claim value to check for.
  --authorizer_configuration.custom_jwt.discovery_url
    optional    string    body    This URL is used to fetch OpenID Connect configuration.
  --authorizer_configuration.key_auth.api_keys.[N].api_key
    optional    string    body    The API key values. During rotation, any one of the keys can be used. If empty, a random string will be generated.
  --authorizer_configuration.key_auth.api_keys.[N].api_key_name
    optional    string    body    The name of the API key.
  --tags.[N].key
    optional    string    body    标签键，可以包含任意语种字母、数字、空格以及"_"、"."、":"、"="、"+"、"-"、"@"符号的任意组合，但是首尾不能包含空格以及不能使用"\_sys\_"为开头，长度范围[1,128]。
  --tags.[N].value
    optional    string    body    标签值，可以包含任意语种字母、数字、空格以及"_"、"."、":"、"/"、"="、"+"、"-"、"@"符号的任意组合，可以是空字符串，长度范围[0,255]。
```

## 请求示例

1. 执行 `hcloud AgentIdentity UpdateWorkloadIdentity --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AgentIdentity UpdateWorkloadIdentity --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "allowed_resource_oauth2_return_urls": [
      {}
    ],
    "authorizer_configuration": {
      "custom_jwt": {
        "allowed_audience": [
          {}
        ],
        "allowed_clients": [
          {}
        ],
        "allowed_scopes": [
          {}
        ],
        "custom_claims": [
          {
            "authorizing_claim_match_value": {
              "claim_match_operator": "value",
              "claim_match_value": {
                "match_value_string": "value",
                "match_value_string_list": [
                  {}
                ]
              }
            },
            "inbound_token_claim_name": "value",
            "inbound_token_claim_value_type": "value"
          }
        ],
        "discovery_url": "value"
      },
      "key_auth": {
        "api_keys": [
          {
            "api_key": "value",
            "api_key_name": "value"
          }
        ]
      }
    },
    "tags": [
      {
        "key": "value",
        "value": "value"
      }
    ]
  },
  "path": {
    "workload_identity_name": "value"
  }
}
```

```bash
hcloud AgentIdentity UpdateWorkloadIdentity --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  workload_identity
    string    -
  workload_identity.allowed_resource_oauth2_return_urls
    array    -
  workload_identity.api_key_secret
    string    -
  workload_identity.api_key_secret.secret_id
    string    The secret identifier.
  workload_identity.api_key_secret.secret_name
    string    The secret name.
  workload_identity.authorizer_type
    string    -
  workload_identity.created_at
    string    -
  workload_identity.created_by
    string    -
  workload_identity.created_by.identifier
    string    工作负载身份创建者标识
  workload_identity.created_by.type
    string    工作负载身份创建者类型
  workload_identity.name
    string    -
  workload_identity.tags
    array    自定义标签列表。
  workload_identity.tags.key
    string    标签键，可以包含任意语种字母、数字、空格以及"_"、"."、":"、"="、"+"、"-"、"@"符号的任意组合，但是首尾不能包含空格以及不能使用"\_sys\_"为开头，长度范围[1,128]。
  workload_identity.tags.value
    string    标签值，可以包含任意语种字母、数字、空格以及"_"、"."、":"、"/"、"="、"+"、"-"、"@"符号的任意组合，可以是空字符串，长度范围[0,255]。
  workload_identity.updated_at
    string    -
  workload_identity.urn
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "workload_identity": {
    "allowed_resource_oauth2_return_urls": [
      "string"
    ],
    "api_key_secret": {
      "secret_id": "string",
      "secret_name": "string"
    },
    "authorizer_type": "CUSTOM_JWT",
    "created_at": "2025-01-01T00:00:00Z",
    "created_by": {
      "identifier": "string",
      "type": "CUSTOMER"
    },
    "name": "string",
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
### 错误响应示例（HTTP 409）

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
