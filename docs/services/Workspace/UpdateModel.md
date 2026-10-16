# UpdateModel

更新模型信息。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`PUT /v3/ai-agents/model-providers/{{provider_id}}/models/{{model_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud Workspace UpdateModel --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace UpdateModel --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "compat": {
      "supports_developer_role": true,
      "supports_usage_streaming": true
    },
    "context_window": 1,
    "cost": {
      "cache_read": 1,
      "cache_write": 1,
      "input": 1,
      "output": 1
    },
    "description": "value",
    "input": [
      {}
    ],
    "max_tokens": 1,
    "name": "value",
    "reasoning": true
  },
  "path": {
    "model_id": "value",
    "provider_id": "value"
  }
}
```

```bash
hcloud Workspace UpdateModel --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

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
