# UpdateProvider

Updates provider information.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `PUT /v3/ai-agents/model-providers/{{provider_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --provider_id
    required    string    path    Provider ID.
  --api_key
    optional    string    body    API key of the provider (encrypted using SCC).
  --api_type
    optional    string    body    API protocol type (OpenAI/Anthropic).
  --base_url
    optional    string    body    Provider base URL.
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
  --provider_id
    optional    string    body    Provider ID. (The value must be the same as that in the template when the template is created. You can specify the value when customizing the template.)
  --provider_name
    optional    string    body    Provider name.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace UpdateProvider --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace UpdateProvider --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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
    "provider_name": "Huawei Cloud MaaS (Updated)"
  },
  "path": {
    "provider_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace UpdateProvider --cli-profile=profileName --cli-jsonInput=request.json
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
  last_verify_time
    string    Last verification time (in ISO 8601 format and UTC time zone).
  custom_config
    object    Customized provider configuration.
  groups.[N].id
    string    Group ID.
  groups.[N].name
    string    Group name.
  models.[N].id
    string    Model ID.
  models.[N].name
    string    Model name.
  models.[N].provider_model_id
    string    Model ID on the provider side.
  models.[N].input.[N]
    array<string>    Input type array.
  models.[N].description
    string    Model description.
  models.[N].is_builtin
    boolean    Whether the model is a built-in model.
  create_time
    string    Creation time (in ISO 8601 format and UTC time zone).
  update_time
    string    Update time (in ISO 8601 format and UTC time zone).
  api_type
    string    API protocol type (OpenAI/Anthropic).
```

## Output Examples

### Successful response example (HTTP 200)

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
      "group_name": "Text Summarization Model Group"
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
  "provider_name": "Huawei Cloud MaaS (Updated)",
  "provider_type": "hw_maas",
  "update_time": "2026-05-12T15:00:00Z"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
