# UpdatePolicyEngine

Updates a policy engine (description only).

- 云服务：AgentIdentity（AgentIdentity）
- 接口版本：v1
- 请求方式：`PUT /v1/policy-engines/{{policy_engine_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --policy_engine_id
    required    string    path    The system-generated unique identifier of the policy engine.
  --description
    optional    string    body    策略集的更新描述。
  --tags.[N].key
    optional    string    body    标签键，可以包含任意语种字母、数字、空格以及"_"、"."、":"、"="、"+"、"-"、"@"符号的任意组合，但是首尾不能包含空格以及不能使用"\_sys\_"为开头，长度范围[1,128]。
  --tags.[N].value
    optional    string    body    标签值，可以包含任意语种字母、数字、空格以及"_"、"."、":"、"/"、"="、"+"、"-"、"@"符号的任意组合，可以是空字符串，长度范围[0,255]。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud AgentIdentity UpdatePolicyEngine --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AgentIdentity UpdatePolicyEngine --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "description": "string",
    "tags": [
      {
        "key": "string",
        "value": "string"
      }
    ]
  },
  "path": {
    "policy_engine_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud AgentIdentity UpdatePolicyEngine --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  policy_engine.policy_engine_id
    string    System-generated unique identifier for the policy engine.
  policy_engine.name
    string    Customer-assigned immutable name for the policy engine.
  policy_engine.type
    string    策略集的类型。GATEWAY - 用于网关的策略集，可绑定到网关实例。TOKEN_VAULT - 用于 TokenVault 的策略集，只能绑定到 TokenVault 实例。
  policy_engine.description
    string    策略集的可读描述。
  policy_engine.urn
    string    The URN of the policy engine.
  policy_engine.tags.[N].key
    string    标签键，可以包含任意语种字母、数字、空格以及"_"、"."、":"、"="、"+"、"-"、"@"符号的任意组合，但是首尾不能包含空格以及不能使用"\_sys\_"为开头，长度范围[1,128]。
  policy_engine.tags.[N].value
    string    标签值，可以包含任意语种字母、数字、空格以及"_"、"."、":"、"/"、"="、"+"、"-"、"@"符号的任意组合，可以是空字符串，长度范围[0,255]。
  policy_engine.created_at
    string    Timestamp in RFC 3339 format (UTC)
  policy_engine.updated_at
    string    Timestamp in RFC 3339 format (UTC)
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
