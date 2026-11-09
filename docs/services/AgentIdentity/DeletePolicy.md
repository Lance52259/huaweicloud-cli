# DeletePolicy

Deletes a policy.

- 云服务：AgentIdentity（AgentIdentity）
- 接口版本：v1
- 请求方式：`DELETE /v1/policy-engines/{{policy_engine_id}}/policies/{{policy_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --policy_engine_id
    required    string    path    The system-generated unique identifier of the policy engine.
  --policy_id
    required    string    path    The system-generated unique identifier of the policy.
```

## 请求示例

```bash
hcloud AgentIdentity DeletePolicy --cli-profile=profileName --policy_engine_id=value --policy_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 202）字段：

```text
  policy.policy_id
    string    System-generated unique identifier for the policy.
  policy.name
    string    Human-readable display name for the policy
  policy.description
    string    策略的可读描述。
  policy.urn
    string    The URN of the policy.
  policy.pending_definition.cedar.statement
    string    The Cedar policy statement that defines the authorization logic. This statement follows Cedar syntax and specifies principals, actions, resources, and conditions for fine-grained access control.
  policy.active_definition.cedar.statement
    string    The Cedar policy statement that defines the authorization logic. This statement follows Cedar syntax and specifies principals, actions, resources, and conditions for fine-grained access control.
  policy.status
    string    策略的当前状态。CREATING - 策略正在创建中；ACTIVE - 策略已激活并可用；UPDATING - 策略正在更新中；DELETING - 策略正在删除中；CREATE_FAILED - 策略创建失败；UPDATE_FAILED - 策略更新失败；DELETE_FAILED - 策略删除失败。
  policy.status_reasons.[N]
    array<string>    关于策略状态的额外信息，提供关于任何失败或策略创建过程当前状态的详细信息。
  policy.created_at
    string    Timestamp in RFC 3339 format (UTC)
  policy.updated_at
    string    Timestamp in RFC 3339 format (UTC)
  policy.policy_engine_id
    string    System-generated unique identifier for the policy engine.
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "policy": {
    "active_definition": {
      "cedar": {
        "statement": "string"
      }
    },
    "created_at": "2025-01-01T00:00:00Z",
    "description": "string",
    "name": "string",
    "pending_definition": {
      "cedar": {
        "statement": "string"
      }
    },
    "policy_engine_id": "string",
    "policy_id": "string",
    "status": "CREATING",
    "status_reasons": [
      "string"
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

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
