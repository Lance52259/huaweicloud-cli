# GetPolicyEngine

Gets details of a policy engine.

- 云服务：AgentIdentity（AgentIdentity）
- 接口版本：v1
- 请求方式：`GET /v1/policy-engines/{{policy_engine_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --policy_engine_id
    required    string    path    The system-generated unique identifier of the policy engine.
```

## 请求示例

```bash
hcloud AgentIdentity GetPolicyEngine --cli-profile=profileName --policy_engine_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  policy_engine
    string    -
  policy_engine.created_at
    string    -
  policy_engine.description
    string    策略集的可读描述。
  policy_engine.name
    string    -
  policy_engine.policy_engine_id
    string    -
  policy_engine.tags
    array    自定义标签列表。
  policy_engine.tags.key
    string    标签键，可以包含任意语种字母、数字、空格以及"_"、"."、":"、"="、"+"、"-"、"@"符号的任意组合，但是首尾不能包含空格以及不能使用"\_sys\_"为开头，长度范围[1,128]。
  policy_engine.tags.value
    string    标签值，可以包含任意语种字母、数字、空格以及"_"、"."、":"、"/"、"="、"+"、"-"、"@"符号的任意组合，可以是空字符串，长度范围[0,255]。
  policy_engine.type
    string    -
  policy_engine.updated_at
    string    -
  policy_engine.urn
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "policy_engine": {
    "created_at": "2025-01-01T00:00:00Z",
    "description": "string",
    "name": "string",
    "policy_engine_id": "string",
    "tags": [
      {
        "key": "string",
        "value": "string"
      }
    ],
    "type": "GATEWAY",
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
