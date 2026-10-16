# ShowProvider

获取供应商详情，包含关联的分组列表和下属模型列表。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v3/ai-agents/model-providers/{{provider_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --provider_id
    required    string    path    供应商id。
```

## 请求示例

```bash
hcloud Workspace ShowProvider --cli-profile=profileName --provider_id=value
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
  "connection_status": "connected",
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
  "provider_name": "华为云MAAS",
  "provider_type": "hw_maas",
  "update_time": "2026-05-12T14:30:00Z"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
