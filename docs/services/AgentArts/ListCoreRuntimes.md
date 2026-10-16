# ListCoreRuntimes

该接口用于查询Agent运行时列表。支持按多种条件筛选和分页查询。
**适用场景：**
根据Agent运行时名称查询运行时列表，支持精确匹配和模糊匹配。
根据Agent运行时ID进行精确查询，支持批量查询多个运行时ID。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`GET /v1/core/runtimes`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --limit
    optional    integer    query    **参数解释**：
    每页返回的记录数。
    **默认取值**: 10
  --name
    optional    string    query    **参数解释**： 
    Agent运行时名称，必须以字母开头，只包含字母数字和连字符。
    **约束限制**:
    不涉及。
    **取值范围**：
    以小写字母开头，以小写字母或数字结尾，可以包含小写字母、数字和中划线，长度为2-48个字符。
  --offset
    optional    integer    query    **参数解释**：
    分页查询偏移量，表示从第几条记录开始查询，从1开始。
    **默认取值**: 1
  --runtime_ids
    optional    string    query    **参数解释**： 
    运行时ID列表精确查询，可选参数，如果有多个ID，ID之间用逗号分隔。
    **约束限制**:
    支持批量查询多个运行时ID，最多支持10个ID。
```

## 请求示例

1. 执行 `hcloud AgentArts ListCoreRuntimes --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AgentArts ListCoreRuntimes --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "limit": 1,
    "name": "value",
    "offset": 1,
    "runtime_ids": "value"
  }
}
```

```bash
hcloud AgentArts ListCoreRuntimes --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    **参数解释**:
    总记录数。
  items.[N].id
    string    **参数解释**:
    AgentRuntime唯一标识。
  items.[N].description
    string    **参数解释**:
    描述信息。
  items.[N].name
    string    **参数解释**:
    Agent名称。
  items.[N].latest_version
    string    **参数解释**:
    最新版本名称。
  items.[N].created_at
    string    **参数解释**:
    创建时间。
  items.[N].agent_gateway_id
    string    **参数解释**:
    Agent Gateway ID。
  items.[N].updated_at
    string    **参数解释**:
    最后更新时间。
  items.[N].workload_identity_urn
    string    **参数解释**:
    Identity URN。
  items.[N].tags.[N].key
    string    **参数解释**:
    标签键。
  items.[N].tags.[N].value
    string    **参数解释**:
    标签值。
  items.[N].arch
    string    **参数解释**:
    运行时架构。
    **取值范围**:
    arm64、x86_64
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "items": [
    {
      "agent_gateway_id": "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
      "arch": "arm64",
      "created_at": "string",
      "description": "首版本",
      "id": "f47ac10b-58cc-4372-a567-0e02b2c3d479",
      "latest_version": "prod",
      "name": "helloAgent",
      "tags": [
        {
          "key": "string",
          "value": "string"
        }
      ],
      "updated_at": "string",
      "workload_identity_urn": "xxxxxx"
    }
  ],
  "total": 100
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "AgentArts.03000400",
  "error_msg": "请求参数错误：name字段不能为空"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "AgentArts.03000401",
  "error_msg": "认证令牌已过期，请重新登录"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "coded_authorization_message": "eyJlcnJvciI6ICJVbmF1dGhvcml6ZWQifQ==",
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "error_code": "AgentArts.03000403",
  "error_msg": "无权访问该资源"
}
```
### 错误响应示例（HTTP 429）

```json
{
  "error_code": "AgentArts.03000429",
  "error_msg": "请求过于频繁，请稍后重试"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "AgentArts.03000500",
  "error_msg": "服务器内部错误，请稍后重试"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
