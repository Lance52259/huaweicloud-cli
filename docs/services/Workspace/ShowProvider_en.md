# ShowProvider

Obtains the details about a provider, including the associated group list and subordinate model list.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v3/ai-agents/model-providers/{{provider_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --provider_id
    required    string    path    Provider ID.
```

## Examples

```bash
hcloud Workspace ShowProvider --cli-profile=profileName --provider_id=value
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
  "provider_name": "Huawei Cloud MaaS",
  "provider_type": "hw_maas",
  "update_time": "2026-05-12T14:30:00Z"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
