# CreateProvider

Creates a provider. Associated models can also be created in batches.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v3/ai-agents/model-providers`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud Workspace CreateProvider --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace CreateProvider --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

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

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
