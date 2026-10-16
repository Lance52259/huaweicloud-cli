# DeletePolicy

Deletes a policy.

- 云服务：AgentIdentity（AgentIdentity）
- 接口版本：v1
- 请求方式：`DELETE /v1/policy-engines/{{policy_engine_id}}/policies/{{policy_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 202）字段：

```text
  policy
    string    -
  policy.active_definition
    string    -
  policy.active_definition.cedar
    string    -
  policy.active_definition.cedar.statement
    string    The Cedar policy statement that defines the authorization logic. This statement follows Cedar syntax and specifies principals, actions, resources, and conditions for fine-grained access control.
  policy.created_at
    string    -
  policy.description
    string    策略的可读描述。
  policy.name
    string    -
  policy.pending_definition
    string    -
  policy.pending_definition.cedar
    string    -
  policy.pending_definition.cedar.statement
    string    The Cedar policy statement that defines the authorization logic. This statement follows Cedar syntax and specifies principals, actions, resources, and conditions for fine-grained access control.
  policy.policy_engine_id
    string    -
  policy.policy_id
    string    -
  policy.status
    string    -
  policy.status_reasons
    array    关于策略状态的额外信息，提供关于任何失败或策略创建过程当前状态的详细信息。
  policy.updated_at
    string    -
  policy.urn
    string    -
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
