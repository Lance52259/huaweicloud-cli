# ListPolicyEngineAttachments

Lists the entities (gateways and token vaults) attached to the specified policy engine.

- 云服务：AgentIdentity（AgentIdentity）
- 接口版本：v1
- 请求方式：`GET /v1/policy-engines/{{policy_engine_id}}/attachments`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --policy_engine_id
    required    string    path    The system-generated unique identifier of the policy engine.
  --limit
    optional    integer    query    每页显示的条目数量。
  --marker
    optional    string    query    分页标记。
```

## 请求示例

```bash
hcloud AgentIdentity ListPolicyEngineAttachments --cli-profile=profileName --policy_engine_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  attachments.[N].entity_type
    string    The type of entity that can be attached to a policy engine.
  attachments.[N].entity_id
    string    The unique identifier of the attached entity.
  attachments.[N].mode
    string    策略集的强制模式。LOG_ONLY - 策略集会根据您的策略评估每个操作并添加工具调用是否允许或拒绝的跟踪，但不强制执行决策。使用此模式在启用强制执行之前测试和验证策略。ENFORCE - 策略集会根据您的策略评估操作并通过允许或拒绝代理操作来强制执行决策。在启用强制执行之前，请在 LOG_ONLY 模式下测试和验证策略，以避免意外拒绝或对生产流量产生不利影响。
  attachments.[N].attached_at
    string    Timestamp in RFC 3339 format (UTC)
  page_info.next_marker
    string    如果存在，则表示还有后续的条目未显示在当前返回体中。请使用该值作为下一次请求的分页标记参数以获得下一页信息。请反复调用该接口直至该字段不存在。
  page_info.current_count
    integer    本页返回条目数量。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "attachments": [
    {
      "attached_at": "2025-01-01T00:00:00Z",
      "entity_id": "string",
      "entity_type": "GATEWAY",
      "mode": "LOG_ONLY"
    }
  ],
  "page_info": {
    "current_count": 0,
    "next_marker": "string"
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
