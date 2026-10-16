# CreateProvider

创建供应商，支持同时批量创建关联的模型。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`POST /v3/ai-agents/model-providers`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --api_type
    required    string    body    API协议类型（OpenAI/Anthropic）。
  --base_url
    required    string    body    自定义Base URL。
  --provider_id
    required    string    body    供应商标识（模板创建时与模板保持一致，自定义时可指定）。
  --provider_name
    required    string    body    供应商名称（租户自定义）。
  --provider_type
    required    string    body    供应商类型（模板创建时与模板保持一致，自定义时为custom）。
  --api_key
    optional    string    body    供应商API Key（SCC加密存储）。
  --custom_config.auth_header
    optional    string    body    认证请求头名称。
  --custom_config.auth_prefix
    optional    string    body    认证前缀（如Bearer）。
  --custom_config.headers.{*}
    optional    string    body    自定义HTTP请求头，调用供应商API时附加。
  --custom_config.model_id_field
    optional    string    body    供应商模型列表中模型ID字段名。
  --custom_config.model_list_api
    optional    string    body    模型列表接口地址，用于查询供应商远程模型。
  --custom_config.model_name_field
    optional    string    body    供应商模型列表中模型名称字段名。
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
  --models.[N].name
    optional    string    body    模型名称。
  --models.[N].provider_model_id
    optional    string    body    供应商侧模型标识。
  --models.[N].reasoning
    optional    boolean    body    是否支持推理。
```

## 请求示例

1. 执行 `hcloud Workspace CreateProvider --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace CreateProvider --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "api_key": "value",
    "api_type": "value",
    "base_url": "value",
    "custom_config": {
      "auth_header": "value",
      "auth_prefix": "value",
      "headers": {
        "{*}": "value"
      },
      "model_id_field": "value",
      "model_list_api": "value",
      "model_name_field": "value"
    },
    "models": [
      {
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
        "provider_model_id": "value",
        "reasoning": true
      }
    ],
    "provider_id": "value",
    "provider_name": "value",
    "provider_type": "value"
  }
}
```

```bash
hcloud Workspace CreateProvider --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    供应商id。
  provider_type
    string    供应商类型。
  provider_id
    string    供应商id。
  provider_name
    string    供应商名称。
  base_url
    string    供应商base_url。
  connection_status
    string    连接状态（connected/disconnected/unverified）。
  is_builtin
    boolean    是否内置供应商。
  api_type
    string    API协议类型（OpenAI/Anthropic）。
  custom_config
    object    自定义配置。
  last_verify_time
    string    最后验证时间（ISO8601格式，UTC时区）。
  create_time
    string    创建时间（ISO8601格式，UTC时区）。
  update_time
    string    更新时间（ISO8601格式，UTC时区）。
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
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "api_type": "OpenAI",
  "base_url": "https://api-ap-southeast-1.modelarts-maas.com/v2",
  "connection_status": "unverified",
  "create_time": "2026-05-12T10:00:00Z",
  "created_models": [],
  "custom_config": {
    "auth_header": "Authorization",
    "auth_prefix": "Bearer",
    "model_id_field": "id",
    "model_list_api": "https://api-ap-southeast-1.modelarts-maas.com/v2/models",
    "model_name_field": "id"
  },
  "id": "provider-uuid-001",
  "is_builtin": true,
  "last_verify_time": "",
  "provider_id": "provider-uuid-001",
  "provider_name": "华为云MAAS",
  "provider_type": "hw_maas",
  "update_time": "2026-05-12T10:00:00Z"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
