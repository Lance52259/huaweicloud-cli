# CreateProvider

Creates a provider. Associated models can also be created in batches.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v3/ai-agents/model-providers`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --api_type
    required    string    body    API protocol type (OpenAI/Anthropic).
  --base_url
    required    string    body    Customized base URL.
  --provider_id
    required    string    body    Provider ID. (The value must be the same as that in the template when the template is created. You can specify the value when customizing the template.)
  --provider_name
    required    string    body    Provider name (customized by the tenant).
  --provider_type
    required    string    body    Provider type. (The value must be the same as that in the template when the template is created. The value is custom when the template is customized.)
  --api_key
    optional    string    body    API key of the provider (encrypted using SCC).
  --custom_config.auth_header
    optional    string    body    Name of the authentication request header.
  --custom_config.auth_prefix
    optional    string    body    Authentication prefix (for example, **Bearer**).
  --custom_config.headers.{*}
    optional    string    body    Customized HTTP request header, which is added when the provider API is called.
  --custom_config.model_id_field
    optional    string    body    Field name of the model ID in the provider model list.
  --custom_config.model_list_api
    optional    string    body    Address of the model list API, which is used to query the provider's remote models.
  --custom_config.model_name_field
    optional    string    body    Field name of the model name in the provider model list.
  --models.[N].compat.supports_developer_role
    optional    boolean    body    Whether the developer role is supported.
  --models.[N].compat.supports_usage_streaming
    optional    boolean    body    Whether usage streaming transmission is supported.
  --models.[N].context_window
    optional    integer    body    Maximum context window.
  --models.[N].cost.cache_read
    optional    number    body    Cache reading fee per million tokens.
  --models.[N].cost.cache_write
    optional    number    body    Cache writing fee per million tokens.
  --models.[N].cost.input
    optional    number    body    Fee per million input tokens.
  --models.[N].cost.output
    optional    number    body    Fee per million output tokens.
  --models.[N].description
    optional    string    body    Model description.
  --models.[N].input.[N]
    optional    array<string>    body    Input type array.
  --models.[N].max_tokens
    optional    integer    body    Maximum number of output tokens.
  --models.[N].name
    optional    string    body    Model name.
  --models.[N].provider_model_id
    optional    string    body    Model ID on the provider side.
  --models.[N].reasoning
    optional    boolean    body    Whether inference is supported.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace CreateProvider --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace CreateProvider --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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
        "description": "Multimodal Understanding Model",
        "input": [
          {}
        ],
        "max_tokens": 8192,
        "name": "Qwen3-VL-Plus",
        "provider_model_id": "qwen3-vl-plus:free",
        "reasoning": true
      }
    ],
    "provider_id": "hw_maas",
    "provider_name": "Huawei Cloud MaaS",
    "provider_type": "hw_maas"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace CreateProvider --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Provider ID.
  provider_type
    string    Provider type.
  provider_id
    string    Provider ID.
  provider_name
    string    Provider name.
  base_url
    string    Provider base URL.
  connection_status
    string    Connection status. The value can be **connected**, **disconnected**, or **unverified**.
  is_builtin
    boolean    Whether the provider is a built-in provider.
  api_type
    string    API protocol type (OpenAI/Anthropic).
  custom_config
    object    Customized configuration.
  last_verify_time
    string    Last verification time (in ISO 8601 format and UTC time zone).
  create_time
    string    Creation time (in ISO 8601 format and UTC time zone).
  update_time
    string    Update time (in ISO 8601 format and UTC time zone).
  created_models.[N].id
    string    Model ID.
  created_models.[N].name
    string    Model name.
  created_models.[N].provider_model_id
    string    Model ID on the provider side.
  created_models.[N].input.[N]
    array<string>    Input type array.
  created_models.[N].description
    string    Model description.
  created_models.[N].is_builtin
    boolean    Whether the model is a built-in model.
```

## Output Examples

### Successful response example (HTTP 200)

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
  "provider_name": "Huawei Cloud MaaS",
  "provider_type": "hw_maas",
  "update_time": "2026-05-12T10:00:00Z"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
