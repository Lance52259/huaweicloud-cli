# ListProviderTemplates

获取内置供应商模板列表（hw_maas、deepseek）。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v3/ai-agents/model-provider-templates`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
```

## 请求示例

```bash
hcloud Workspace ListProviderTemplates --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  templates.[N].provider_type
    string    模板唯一标识（供应商类型）。
  templates.[N].provider_id
    string    供应商id。
  templates.[N].base_url
    string    供应商base_url。
  templates.[N].custom_config.model_list_api
    string    模型列表接口地址，用于查询供应商远程模型。
  templates.[N].custom_config.auth_header
    string    认证请求头名称。
  templates.[N].custom_config.auth_prefix
    string    认证前缀（如Bearer）。
  templates.[N].custom_config.model_id_field
    string    供应商模型列表中模型ID字段名。
  templates.[N].custom_config.model_name_field
    string    供应商模型列表中模型名称字段名。
  templates.[N].custom_config.headers.{*}
    string    自定义HTTP请求头，调用供应商API时附加。
  templates.[N].api_type
    string    API协议类型（OpenAI/Anthropic）。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "templates": [
    {
      "api_type": "OpenAI",
      "base_url": "https://api-ap-southeast-1.modelarts-maas.com/v2",
      "custom_config": {
        "auth_header": "Authorization",
        "auth_prefix": "Bearer",
        "model_id_field": "id",
        "model_list_api": "https://api-ap-southeast-1.modelarts-maas.com/v2/models",
        "model_name_field": "id"
      },
      "provider_id": "provider-uuid-001",
      "provider_type": "hw_maas"
    },
    {
      "api_type": "OpenAI",
      "base_url": "https://api.deepseek.com/v2",
      "custom_config": {
        "auth_header": "Authorization",
        "auth_prefix": "Bearer",
        "model_id_field": "id",
        "model_list_api": "https://api.deepseek.com/v2/models",
        "model_name_field": "id"
      },
      "provider_id": "provider-uuid-002",
      "provider_type": "deepseek"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
