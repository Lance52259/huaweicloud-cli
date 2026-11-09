# BatchCreateModel

批量创建模型（供应商已存在后追加新增模型）。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`POST /v3/ai-agents/model-providers/{{provider_id}}/models/batch`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --provider_id
    required    string    path    供应商id。
  --models.[N].name
    required    string    body    模型名称。
  --models.[N].provider_model_id
    required    string    body    供应商侧模型标识。
  --models.[N].compat.supports_developer_role
    optional    boolean    body    是否支持开发者角色。
  --models.[N].compat.supports_usage_streaming
    optional    boolean    body    是否支持使用量流式传输。
  --models.[N].context_window
    optional    integer    body    最大上下文窗口。
  --models.[N].cost.cache_read
    optional    number    body    每百万缓存读取Token费用。
  --models.[N].cost.cache_write
    optional    number    body    每百万缓存写入Token费用。
  --models.[N].cost.input
    optional    number    body    每百万输入Token费用。
  --models.[N].cost.output
    optional    number    body    每百万输出Token费用。
  --models.[N].description
    optional    string    body    模型描述。
  --models.[N].input.[N]
    optional    array<string>    body    输入类型数组。
  --models.[N].max_tokens
    optional    integer    body    最大输出Token数。
  --models.[N].reasoning
    optional    boolean    body    是否支持推理。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Workspace BatchCreateModel --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace BatchCreateModel --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "models": [
      {
        "compat": {
          "supports_developer_role": true,
          "supports_usage_streaming": true
        },
        "context_window": 128000,
        "cost": {
          "cache_read": 0,
          "cache_write": 0,
          "input": 0,
          "output": 0
        },
        "description": "多模态理解大模型",
        "input": [
          {}
        ],
        "max_tokens": 8192,
        "name": "Qwen3-VL-Plus",
        "provider_model_id": "qwen3-vl-plus:free",
        "reasoning": true
      }
    ]
  },
  "path": {
    "provider_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Workspace BatchCreateModel --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  created_models.[N].id
    string    模型id。
  created_models.[N].name
    string    模型名称。
  created_models.[N].provider_model_id
    string    供应商侧模型标识。
  created_models.[N].input.[N]
    array<string>    输入类型数组。
  created_models.[N].description
    string    模型描述。
  created_models.[N].is_builtin
    boolean    是否为内置模型。
  total
    integer    创建总数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "created_models": [
    {
      "id": "model-uuid-001",
      "input": [
        "text"
      ],
      "is_builtin": true,
      "name": "Qwen3-72B-Chat",
      "provider_model_id": "qwen3-72b-chat"
    },
    {
      "id": "model-uuid-002",
      "input": [
        "text",
        "image"
      ],
      "is_builtin": true,
      "name": "Qwen3-VL-Plus",
      "provider_model_id": "qwen3-vl-plus:free"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
