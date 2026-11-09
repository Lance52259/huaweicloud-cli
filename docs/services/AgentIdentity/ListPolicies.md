# ListPolicies

Lists policies in the specified policy engine.

- 云服务：AgentIdentity（AgentIdentity）
- 接口版本：v1
- 请求方式：`GET /v1/policy-engines/{{policy_engine_id}}/policies`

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
hcloud AgentIdentity ListPolicies --cli-profile=profileName --policy_engine_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  policies.[N].policy_id
    string    System-generated unique identifier for the policy.
  policies.[N].name
    string    Human-readable display name for the policy
  policies.[N].description
    string    策略的可读描述。
  policies.[N].urn
    string    The URN of the policy.
  policies.[N].status
    string    策略的当前状态。CREATING - 策略正在创建中；ACTIVE - 策略已激活并可用；UPDATING - 策略正在更新中；DELETING - 策略正在删除中；CREATE_FAILED - 策略创建失败；UPDATE_FAILED - 策略更新失败；DELETE_FAILED - 策略删除失败。
  policies.[N].status_reasons.[N]
    array<string>    关于策略状态的额外信息，提供关于任何失败或策略创建过程当前状态的详细信息。
  policies.[N].created_at
    string    Timestamp in RFC 3339 format (UTC)
  policies.[N].updated_at
    string    Timestamp in RFC 3339 format (UTC)
  policies.[N].policy_engine_id
    string    System-generated unique identifier for the policy engine.
  page_info.next_marker
    string    如果存在，则表示还有后续的条目未显示在当前返回体中。请使用该值作为下一次请求的分页标记参数以获得下一页信息。请反复调用该接口直至该字段不存在。
  page_info.current_count
    integer    本页返回条目数量。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "page_info": {
    "current_count": 0,
    "next_marker": "string"
  },
  "policies": [
    {
      "created_at": "2025-01-01T00:00:00Z",
      "description": "string",
      "name": "string",
      "policy_engine_id": "string",
      "policy_id": "string",
      "status": "CREATING",
      "status_reasons": [
        "string"
      ],
      "updated_at": "2025-01-01T00:00:00Z",
      "urn": "string"
    }
  ]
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

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
