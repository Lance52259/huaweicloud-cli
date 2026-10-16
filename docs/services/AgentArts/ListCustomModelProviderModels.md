# ListCustomModelProviderModels

检索所有模型服务，支持可选的过滤和分页功能。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`GET /v1/core/custom-model-providers/{{custom_model_provider_id}}/models`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --custom_model_provider_id
    required    string    path    **参数解释：**
    模型提供商ID。
    **约束限制：**
    长度固定为36字符，必须为UUID格式。
    **取值范围：**
    匹配标准的UUID格式（8-4-4-4-12的十六进制数字串，由连字符分隔），符合正则条件^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$。
    **默认取值：**
    不涉及。
  --id
    optional    string    query    **参数解释：**
    按模型ID过滤，支持多个ID（最多支持20个ID）。
    示例: id=id1&id=id2
    **约束限制：**
    长度固定为36字符，必须为UUID格式。
    **取值范围：**
    匹配标准的UUID格式（8-4-4-4-12的十六进制数字串，由连字符分隔），符合正则条件^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$。
    **默认取值：**
    不涉及。
  --limit
    optional    integer    query    **参数解释：**
    返回的最大结果数。
    **约束限制：**
    不涉及。
    **取值范围：**
    整数类型，取值为1-100。
    **默认取值：**
    50
  --model_service_name
    optional    string    query    **参数解释：**
    按显示名称过滤模型，支持模糊匹配。
    **约束限制：**
    不涉及。
    **取值范围：**
    长度为2-64个字符。
    **默认取值：**
    不涉及。
  --offset
    optional    integer    query    **参数解释：**
    返回结果偏移量。
    **约束限制：**
    不涉及。
    **取值范围：**
    整数类型，取值为0-100000。
    **默认取值：**
    0
```

## 请求示例

1. 执行 `hcloud AgentArts ListCustomModelProviderModels --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AgentArts ListCustomModelProviderModels --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "custom_model_provider_id": "value"
  },
  "query": {
    "id": "value",
    "limit": 1,
    "model_service_name": "value",
    "offset": 1
  }
}
```

```bash
hcloud AgentArts ListCustomModelProviderModels --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  models.[N]
    array<string>    **参数解释：**
    模型配置列表。
    **取值范围：**
    数组长度为 0-100。
  size
    integer    **参数解释：**
    当前页返回的模型配置数量。
    **取值范围：**
    取值 0-100。
  total
    integer    **参数解释：**
    模型配置总数。
    **取值范围：**
    取值 0-1000000。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "models": [
    {
      "created_at": "2022-11-09 16:37:24",
      "id": "0eaf6464-03f8-43db-b265-c37febdcadee",
      "model": "DeepSeek-V4-Pro",
      "model_service_name": "my-model",
      "protocol": "openai",
      "type": [
        "completions"
      ],
      "updated_at": "2022-11-09 16:37:24"
    }
  ],
  "size": 1,
  "total": 1
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "AgentArts.02000001",
  "error_msg": "请求参数错误",
  "error_reason": "请求参数错误",
  "error_suggestion": "根据接口返回的具体原因修改请求参数"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "AgentArts.02000300",
  "error_msg": "认证信息无法识别",
  "error_reason": "认证信息无法识别",
  "error_suggestion": "使用正确的认证信息访问"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "details": [
    {
      "error_code": "IAM.0082",
      "error_msg": "权限不足，拒绝访问"
    }
  ],
  "encoded_authorization_message": "eyJlcnJvciI6ICJVbmF1dGhvcml6ZWQifQ==",
  "error_code": "AgentArts.02000200",
  "error_msg": "没有权限执行该操作",
  "error_reason": "没有权限执行该操作",
  "error_suggestion": "请检查权限是否配置正确"
}
```
### 错误响应示例（HTTP 429）

```json
{
  "error_code": "AgentArts.02000400",
  "error_msg": "请求过于频繁，请稍后重试",
  "error_reason": "请求过于频繁，请稍后重试",
  "error_suggestion": "稍后重试"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "AgentArts.02000500",
  "error_msg": "服务连接超时",
  "error_reason": "服务连接超时",
  "error_suggestion": "请稍后重试"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
