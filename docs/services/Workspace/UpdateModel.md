# UpdateModel

更新模型信息。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`PUT /v3/ai-agents/model-providers/{{provider_id}}/models/{{model_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --model_id
    required    string    path    模型id。
  --provider_id
    required    string    path    供应商id。
  --compat.supports_developer_role
    optional    boolean    body    是否支持开发者角色。
  --compat.supports_usage_streaming
    optional    boolean    body    是否支持使用量流式传输。
  --context_window
    optional    integer    body    最大上下文窗口。
  --cost.cache_read
    optional    number    body    每百万缓存读取Token费用。
  --cost.cache_write
    optional    number    body    每百万缓存写入Token费用。
  --cost.input
    optional    number    body    每百万输入Token费用。
  --cost.output
    optional    number    body    每百万输出Token费用。
  --description
    optional    string    body    模型描述。
  --input.[N]
    optional    array<string>    body    输入类型数组。
  --max_tokens
    optional    integer    body    最大输出Token数。
  --name
    optional    string    body    模型名称。
  --reasoning
    optional    boolean    body    是否支持推理。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Workspace UpdateModel --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace UpdateModel --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "compat": {
      "supports_developer_role": true,
      "supports_usage_streaming": true
    },
    "context_window": 131072,
    "cost": {
      "cache_read": 0,
      "cache_write": 0,
      "input": 0,
      "output": 0
    },
    "description": "更新后的描述",
    "input": [
      {}
    ],
    "max_tokens": 8192,
    "name": "GPT-4o（已更新）",
    "reasoning": true
  },
  "path": {
    "model_id": "value",
    "provider_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Workspace UpdateModel --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    模型id。
  name
    string    模型名称。
  input.[N]
    array<string>    输入类型数组。
  context_window
    integer    最大上下文窗口。
  max_tokens
    integer    最大输出Token数。
  reasoning
    boolean    是否支持推理。
  cost.input
    number    每百万输入Token费用。
  cost.output
    number    每百万输出Token费用。
  cost.cache_read
    number    每百万缓存读取Token费用。
  cost.cache_write
    number    每百万缓存写入Token费用。
  compat.supports_usage_streaming
    boolean    是否支持使用量流式传输。
  compat.supports_developer_role
    boolean    是否支持开发者角色。
  is_builtin
    boolean    是否内置模型。
  provider_model_id
    string    供应商侧模型标识。
  provider_id
    string    供应商id。
  provider_name
    string    供应商名称。
  description
    string    模型描述。
  priority
    integer    组内排序优先级。
  create_time
    string    创建时间。
  update_time
    string    更新时间。
  groups.[N].id
    string    分组id。
  groups.[N].name
    string    分组名称。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "context_window": 128000,
  "id": "model-uuid-001",
  "input": [
    "text",
    "image"
  ],
  "max_tokens": 4096,
  "name": "Qwen3-VL-Plus（已更新）",
  "provider_model_id": "qwen3-vl-plus:free",
  "reasoning": true,
  "update_time": "2026-05-12T12:00:00Z"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
