# UpdateCustomModelProviderModel

更新模型服务。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`PUT /v1/core/custom-model-providers/{{custom_model_provider_id}}/models/{{model_id}}`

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
  --model_id
    required    string    path    **参数解释：**
    模型配置ID。
    **约束限制：**
    长度固定为36字符，必须为UUID格式。
    **取值范围：**
    匹配标准的UUID格式（8-4-4-4-12的十六进制数字串，由连字符分隔），符合正则条件^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$。
    **默认取值：**
    不涉及。
  --description
    optional    string    body    **参数解释：**
    模型的详细描述。
    **取值范围：**
    长度为 0-1000 个字符。
  --model
    optional    string    body    **参数解释：**
    模型名称。
    **约束限制：**
    不涉及。
    **取值范围：**
    长度为1-256个字符。由字母、数字、连字符、点、下划线、星号、问号和@符号组成的字符，支持*的前缀通配以及后缀通配。
    **默认取值：**
    不涉及。
  --model_service_name
    optional    string    body    **参数解释：**
    显示名称。
    **约束限制：**
    不涉及。
    **取值范围：**
    长度为2-64个字符，支持中英文、数字及符号: . _ / | \ -，须以中英文或数字开头结尾。符合正则条件^[\u4e00-\u9fa5A-Za-z0-9][\u4e00-\u9fa5A-Za-z0-9._/|\\-]{0,62}[\u4e00-\u9fa5A-Za-z0-9]$。
    **默认取值：**
    不涉及。
  --protocol
    optional    string    body    **参数解释：**
    API接口协议。
    **约束限制：**
    不涉及。
    **取值范围：**
    - openai: 标准OpenAI协议
    - anthropic: Anthropic协议
    - maas_v1: MaaS标准API V1
    **默认取值：**
    不涉及。
  --type.[N]
    optional    array<string>    body    **参数解释：**
    模型的类型。
    **约束限制：**
    不涉及。
    **取值范围：**
    - completions: 文本对话/图像理解
    - responses: 多模态对话
    - embeddings: 文本向量化
    - rerank: 文本排序
    - messages: 文本对话/图像理解
    - realtime: 实时语音对话
    - token_count: token计数
    **默认取值：**
    不涉及。
```

## 请求示例

1. 执行 `hcloud AgentArts UpdateCustomModelProviderModel --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AgentArts UpdateCustomModelProviderModel --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "description": "value",
    "model": "value",
    "model_service_name": "value",
    "protocol": "value",
    "type": [
      {}
    ]
  },
  "path": {
    "custom_model_provider_id": "value",
    "model_id": "value"
  }
}
```

```bash
hcloud AgentArts UpdateCustomModelProviderModel --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  model
    string    **参数解释：**
    模型名称。
    **约束限制：**
    不涉及。
    **取值范围：**
    长度为1-256个字符。由字母、数字、连字符、点、下划线、星号、问号和@符号组成的字符，支持*的前缀通配以及后缀通配。
    **默认取值：**
    不涉及。
  model_service_name
    string    **参数解释：**
    显示名称。
    **约束限制：**
    不涉及。
    **取值范围：**
    长度为2-64个字符，支持中英文、数字及符号: . _ / | \ -，须以中英文或数字开头结尾。符合正则条件^[\u4e00-\u9fa5A-Za-z0-9][\u4e00-\u9fa5A-Za-z0-9._/|\\-]{0,62}[\u4e00-\u9fa5A-Za-z0-9]$。
    **默认取值：**
    不涉及。
  type.[N]
    array<string>    **参数解释：**
    模型的类型。
    **约束限制：**
    不涉及。
    **取值范围：**
    - completions: 文本对话/图像理解
    - responses: 多模态对话
    - embeddings: 文本向量化
    - rerank: 文本排序
    - messages: 文本对话/图像理解
    - realtime: 实时语音对话
    - token_count: token计数
    **默认取值：**
    不涉及。
  protocol
    string    **参数解释：**
    API接口协议。
    **约束限制：**
    不涉及。
    **取值范围：**
    - openai: 标准OpenAI协议
    - anthropic: Anthropic协议
    - maas_v1: MaaS标准API V1
    **默认取值：**
    不涉及。
  description
    string    **参数解释：**
    模型的详细描述。
    **取值范围：**
    长度为 0-1000 个字符。
  id
    string    **参数解释：**
    模型配置ID。
    **取值范围：**
    匹配标准的UUID格式（8-4-4-4-12的十六进制数字串，由连字符分隔），符合正则条件^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$。
  created_at
    string    **参数解释：**
    模型配置创建时间戳。
    **取值范围：**
    遵循ISO 8601标准格式，例如：2022-11-09 16:37:24。
  updated_at
    string    **参数解释：**
    模型配置最后更新时间戳。
    **取值范围：**
    遵循ISO 8601标准格式，例如：2022-11-09 16:37:24。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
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
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "AgentArts.02000100",
  "error_msg": "资源未找到",
  "error_reason": "资源未找到",
  "error_suggestion": "请检查对应资源是否存在"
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
