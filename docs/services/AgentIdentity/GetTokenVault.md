# GetTokenVault

Gets details of a token vault.

- 云服务：AgentIdentity（AgentIdentity）
- 接口版本：v1
- 请求方式：`GET /v1/token-vaults/{{token_vault_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --token_vault_id
    required    string    path    The unique identifier of the token vault.
```

## 请求示例

```bash
hcloud AgentIdentity GetTokenVault --cli-profile=profileName --token_vault_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  token_vault
    string    -
  token_vault.kms_configuration
    string    -
  token_vault.kms_configuration.key_type
    string    -
  token_vault.kms_configuration.kms_key_id
    string    -
  token_vault.policy_engine_configuration
    string    -
  token_vault.policy_engine_configuration.mode
    string    -
  token_vault.policy_engine_configuration.policy_engine_id
    string    -
  token_vault.tags
    array    自定义标签列表。
  token_vault.tags.key
    string    标签键，可以包含任意语种字母、数字、空格以及"_"、"."、":"、"="、"+"、"-"、"@"符号的任意组合，但是首尾不能包含空格以及不能使用"\_sys\_"为开头，长度范围[1,128]。
  token_vault.tags.value
    string    标签值，可以包含任意语种字母、数字、空格以及"_"、"."、":"、"/"、"="、"+"、"-"、"@"符号的任意组合，可以是空字符串，长度范围[0,255]。
  token_vault.token_vault_id
    string    -
  token_vault.updated_at
    string    -
  token_vault.urn
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "token_vault": {
    "kms_configuration": {
      "key_type": "CustomerManagedKey",
      "kms_key_id": "string"
    },
    "policy_engine_configuration": {
      "mode": "LOG_ONLY",
      "policy_engine_id": "string"
    },
    "tags": [
      {
        "key": "string",
        "value": "string"
      }
    ],
    "token_vault_id": "string",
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
