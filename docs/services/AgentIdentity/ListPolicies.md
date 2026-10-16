# ListPolicies

Lists policies in the specified policy engine.

- 云服务：AgentIdentity（AgentIdentity）
- 接口版本：v1
- 请求方式：`GET /v1/policy-engines/{{policy_engine_id}}/policies`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  page_info
    string    -
  page_info.current_count
    integer    本页返回条目数量。
  page_info.next_marker
    string    如果存在，则表示还有后续的条目未显示在当前返回体中。请使用该值作为下一次请求的分页标记参数以获得下一页信息。请反复调用该接口直至该字段不存在。
  policies
    array    -
  policies.created_at
    string    -
  policies.description
    string    策略的可读描述。
  policies.name
    string    -
  policies.policy_engine_id
    string    -
  policies.policy_id
    string    -
  policies.status
    string    -
  policies.status_reasons
    array    关于策略状态的额外信息，提供关于任何失败或策略创建过程当前状态的详细信息。
  policies.updated_at
    string    -
  policies.urn
    string    -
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
