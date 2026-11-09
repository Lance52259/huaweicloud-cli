# VerifyProvider

验证供应商连通性和 API Key 有效性。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`POST /v3/ai-agents/model-providers/verify`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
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
  --id
    optional    string    body    供应商主键ID。传入时，其他空字段从数据库已保存的供应商记录中补充。
  --model_id
    optional    string    body    用于验证连接的模型ID。调用Chat Completion接口时作为model参数传入。
  --provider_id
    optional    string    body    供应商id（从模板实例化后的ID）。
  --provider_type
    optional    string    body    供应商类型。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Workspace VerifyProvider --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace VerifyProvider --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "api_key": "sk-xxxxxxxxxxxxxxxxxxxx",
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
    "id": "185482637293647",
    "model_id": "gpt-4o-mini",
    "provider_id": "provider-uuid-001",
    "provider_type": "hw_maas"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Workspace VerifyProvider --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  provider_id
    string    供应商id。
  success
    boolean    是否验证成功。
  message
    string    验证结果信息。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "message": "供应商连通性验证通过",
  "provider_id": "provider-uuid-001",
  "success": true
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
