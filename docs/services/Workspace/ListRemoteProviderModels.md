# ListRemoteProviderModels

根据供应商配置查询第三方平台的可用模型列表。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`POST /v3/ai-agents/model-providers/remote-models/query`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --api_key
    optional    string    body    供应商API Key（SCC加密存储）。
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
  --id
    optional    string    body    供应商主键ID。传入时，其他空字段从数据库已保存的供应商记录中补充。
  --limit
    optional    integer    body    每页数量，默认20，最大100。
  --offset
    optional    integer    body    偏移量，从0开始。
  --provider_id
    optional    string    body    供应商id。
  --provider_type
    optional    string    body    供应商类型。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Workspace ListRemoteProviderModels --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace ListRemoteProviderModels --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "api_key": "sk-xxxxxxxxxxxxxxxxxxxx",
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
    "id": "185482637293647",
    "limit": 0,
    "offset": 0,
    "provider_id": "provider-uuid-001",
    "provider_type": "hw_maas"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Workspace ListRemoteProviderModels --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    远端模型总数。
  remote_models.[N].id
    string    模型id。
  remote_models.[N].name
    string    模型名称。
  remote_models.[N].input.[N]
    array<string>    输入类型数组。
  remote_models.[N].context_window
    integer    最大上下文窗口。
  remote_models.[N].max_tokens
    integer    最大输出Token数。
  remote_models.[N].reasoning
    boolean    是否支持推理。
  remote_models.[N].cost.input
    number    每百万输入Token费用。
  remote_models.[N].cost.output
    number    每百万输出Token费用。
  remote_models.[N].cost.cache_read
    number    每百万缓存读取Token费用。
  remote_models.[N].cost.cache_write
    number    每百万缓存写入Token费用。
  remote_models.[N].compat.supports_usage_streaming
    boolean    是否支持使用量流式传输。
  remote_models.[N].compat.supports_developer_role
    boolean    是否支持开发者角色。
  remote_models.[N].is_builtin
    boolean    是否内置模型。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "remote_models": [
    {
      "input": [
        "text",
        "image"
      ],
      "name": "Qwen3-VL-Plus",
      "provider_model_id": "qwen3-vl-plus:free"
    },
    {
      "input": [
        "text"
      ],
      "name": "Qwen3-72B-Chat",
      "provider_model_id": "qwen3-72b-chat"
    }
  ],
  "total": 150
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
