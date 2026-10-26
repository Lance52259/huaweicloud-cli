# UpdatePolicy

Updates an existing policy.

- 云服务：AgentIdentity（AgentIdentity）
- 接口版本：v1
- 请求方式：`PUT /v1/policy-engines/{{policy_engine_id}}/policies/{{policy_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --policy_engine_id
    required    string    path    The system-generated unique identifier of the policy engine.
  --policy_id
    required    string    path    The system-generated unique identifier of the policy.
  --definition.cedar.statement
    optional    string    body    The Cedar policy statement that defines the authorization logic. This statement follows Cedar syntax and specifies principals, actions, resources, and conditions for fine-grained access control.
  --description
    optional    string    body    策略的更新描述。
  --validation_mode
    optional    string    body    The validation mode for policy creation/updates. FAIL_ON_ANY_FINDINGS (default) fails if the Cedar analyzer reports any findings; IGNORE_ALL_FINDINGS allows creation/update even if findings are detected.
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud AgentIdentity UpdatePolicy --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AgentIdentity UpdatePolicy --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "definition": {
      "cedar": {
        "statement": "value"
      }
    },
    "description": "value",
    "validation_mode": "value"
  },
  "path": {
    "policy_engine_id": "value",
    "policy_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud AgentIdentity UpdatePolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
