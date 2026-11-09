# UpdateTokenVault

Updates the token vault configuration including KMS and policy engine settings.

- 云服务：AgentIdentity（AgentIdentity）
- 接口版本：v1
- 请求方式：`PUT /v1/token-vaults/{{token_vault_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --token_vault_id
    required    string    path    The unique identifier of the token vault.
  --policy_engine_configuration.mode
    optional    string    body    策略集的强制模式。LOG_ONLY - 策略集会根据您的策略评估每个操作并添加工具调用是否允许或拒绝的跟踪，但不强制执行决策。使用此模式在启用强制执行之前测试和验证策略。ENFORCE - 策略集会根据您的策略评估操作并通过允许或拒绝代理操作来强制执行决策。在启用强制执行之前，请在 LOG_ONLY 模式下测试和验证策略，以避免意外拒绝或对生产流量产生不利影响。
  --policy_engine_configuration.policy_engine_id
    optional    string    body    System-generated unique identifier for the policy engine.
```

## 请求示例

```bash
hcloud AgentIdentity UpdateTokenVault --cli-profile=profileName --token_vault_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  token_vault.token_vault_id
    string    The unique identifier of the token vault.
  token_vault.urn
    string    TokenVault 对象统一资源标识（URN）。
  token_vault.kms_configuration.key_type
    string    The type of KMS key (CustomerManagedKey or ServiceManagedKey).
  token_vault.kms_configuration.kms_key_id
    string    The identifier of the KMS key used for the token vault.
  token_vault.policy_engine_configuration.policy_engine_id
    string    System-generated unique identifier for the policy engine.
  token_vault.policy_engine_configuration.mode
    string    策略集的强制模式。LOG_ONLY - 策略集会根据您的策略评估每个操作并添加工具调用是否允许或拒绝的跟踪，但不强制执行决策。使用此模式在启用强制执行之前测试和验证策略。ENFORCE - 策略集会根据您的策略评估操作并通过允许或拒绝代理操作来强制执行决策。在启用强制执行之前，请在 LOG_ONLY 模式下测试和验证策略，以避免意外拒绝或对生产流量产生不利影响。
  token_vault.updated_at
    string    Timestamp in RFC 3339 format (UTC)
  token_vault.tags.[N].key
    string    标签键，可以包含任意语种字母、数字、空格以及"_"、"."、":"、"="、"+"、"-"、"@"符号的任意组合，但是首尾不能包含空格以及不能使用"\_sys\_"为开头，长度范围[1,128]。
  token_vault.tags.[N].value
    string    标签值，可以包含任意语种字母、数字、空格以及"_"、"."、":"、"/"、"="、"+"、"-"、"@"符号的任意组合，可以是空字符串，长度范围[0,255]。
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
