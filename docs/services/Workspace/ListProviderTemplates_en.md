# ListProviderTemplates

Obtains the built-in provider template list (**hw_maas** and **deepseek**).

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v3/ai-agents/model-provider-templates`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
```

## Examples

```bash
hcloud Workspace ListProviderTemplates --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  templates.[N].provider_type
    string    Unique template ID (provider type).
  templates.[N].provider_id
    string    Provider ID.
  templates.[N].base_url
    string    Provider base URL.
  templates.[N].custom_config.model_list_api
    string    Address of the model list API, which is used to query the provider's remote models.
  templates.[N].custom_config.auth_header
    string    Name of the authentication request header.
  templates.[N].custom_config.auth_prefix
    string    Authentication prefix (for example, **Bearer**).
  templates.[N].custom_config.model_id_field
    string    Field name of the model ID in the provider model list.
  templates.[N].custom_config.model_name_field
    string    Field name of the model name in the provider model list.
  templates.[N].custom_config.headers.{*}
    string    Customized HTTP request header, which is added when the provider API is called.
  templates.[N].api_type
    string    API protocol type (OpenAI/Anthropic).
```

## Output Examples

### Successful response example (HTTP 200)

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

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
