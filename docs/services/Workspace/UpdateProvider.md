# UpdateProvider

更新供应商信息。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`PUT /v3/ai-agents/model-providers/{{provider_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --provider_id
    required    string    path    供应商id。
  --api_key
    optional    string    body    供应商API Key（SCC加密存储）。
  --api_type
    optional    string    body    API协议类型（OpenAI/Anthropic）。
  --base_url
    optional    string    body    供应商base_url。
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
  --provider_id
    optional    string    body    供应商标识（模板创建时与模板保持一致，自定义时可指定）。
  --provider_name
    optional    string    body    供应商名称。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Workspace UpdateProvider --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace UpdateProvider --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "api_key": "sk-new-key-xxxxxxxx",
    "api_type": "OpenAI",
    "base_url": "https://api-ap-southeast-1.modelarts-maas.com/v2",
    "custom_config": {
      "auth_header": "Authorization",
      "auth_prefix": "Bearer",
      "headers": {
        "{*}": "value"
      },
      "model_id_field": "id",
      "model_list_api": "https://api-ap-southeast-1.modelarts-maas.com/v2/models",
      "model_name_field": "id"
    },
    "provider_id": "hw_maas",
    "provider_name": "华为云MAAS（已更新）"
  },
  "path": {
    "provider_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Workspace UpdateProvider --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
  last_verify_time
    string    最后验证时间（ISO8601格式，UTC时区）。
  custom_config
    object    自定义Provider配置。
  groups.[N].id
    string    分组id。
  groups.[N].name
    string    分组名称。
  models.[N].id
    string    模型id。
  models.[N].name
    string    模型名称。
  models.[N].provider_model_id
    string    供应商侧模型标识。
  models.[N].input.[N]
    array<string>    输入类型数组。
  models.[N].description
    string    模型描述。
  models.[N].is_builtin
    boolean    是否为内置模型。
  create_time
    string    创建时间（ISO8601格式，UTC时区）。
  update_time
    string    更新时间（ISO8601格式，UTC时区）。
  api_type
    string    API协议类型（OpenAI/Anthropic）。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "api_type": "OpenAI",
  "base_url": "https://api-ap-southeast-1.modelarts-maas.com/v2",
  "connection_status": "unverified",
  "create_time": "2026-05-12T10:00:00Z",
  "custom_config": {
    "auth_header": "Authorization",
    "auth_prefix": "Bearer",
    "model_id_field": "id",
    "model_list_api": "https://api-ap-southeast-1.modelarts-maas.com/v2/models",
    "model_name_field": "id"
  },
  "groups": [
    {
      "group_id": "group-uuid-001",
      "group_name": "文本摘要模型组"
    }
  ],
  "id": "provider-uuid-001",
  "is_builtin": true,
  "last_verify_time": "2026-05-12T14:30:00Z",
  "models": [
    {
      "id": "model-uuid-001",
      "input": [
        "text",
        "image"
      ],
      "is_builtin": true,
      "name": "Qwen3-VL-Plus",
      "provider_model_id": "qwen3-vl-plus:free"
    }
  ],
  "provider_id": "provider-uuid-001",
  "provider_name": "华为云MAAS（已更新）",
  "provider_type": "hw_maas",
  "update_time": "2026-05-12T15:00:00Z"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
