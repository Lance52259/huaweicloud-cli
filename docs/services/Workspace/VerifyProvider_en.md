# VerifyProvider

Verifies the provider connectivity and API key validity.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v3/ai-agents/model-providers/verify`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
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
  --id
    optional    string    body    Primary key ID of the provider. If this parameter is specified, other empty fields are supplemented from the provider records saved in the database.
  --model_id
    optional    string    body    ID of the model used to verify the connection. This parameter is transferred as the model parameter when the Chat Completion API is called.
  --provider_id
    optional    string    body    Provider ID (ID after template instantiation).
  --provider_type
    optional    string    body    Provider type.
```

## Examples

1. Run `hcloud Workspace VerifyProvider --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace VerifyProvider --skeleton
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
    "id": "value",
    "model_id": "value",
    "provider_id": "value",
    "provider_type": "value"
  }
}
```

```bash
hcloud Workspace VerifyProvider --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  provider_id
    string    Provider ID.
  success
    boolean    Whether the verification is successful.
  message
    string    Verification result.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "message": "Provider connectivity verification passed.",
  "provider_id": "provider-uuid-001",
  "success": true
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
