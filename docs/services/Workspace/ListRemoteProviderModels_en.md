# ListRemoteProviderModels

Lists available models of a third-party platform based on the provider configuration.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v3/ai-agents/model-providers/remote-models/query`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --api_key
    optional    string    body    API key of the provider (encrypted using SCC).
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
  --limit
    optional    integer    body    Number of records on each page. The default value is **20**, and the maximum value is **100**.
  --offset
    optional    integer    body    Offset, which starts from **0**.
  --provider_id
    optional    string    body    Provider ID.
  --provider_type
    optional    string    body    Provider type.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace ListRemoteProviderModels --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace ListRemoteProviderModels --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace ListRemoteProviderModels --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total number of remote models.
  remote_models.[N].id
    string    Model ID.
  remote_models.[N].name
    string    Model name.
  remote_models.[N].input.[N]
    array<string>    Input type array.
  remote_models.[N].context_window
    integer    Maximum context window.
  remote_models.[N].max_tokens
    integer    Maximum number of output tokens.
  remote_models.[N].reasoning
    boolean    Whether inference is supported.
  remote_models.[N].cost.input
    number    Fee per million input tokens.
  remote_models.[N].cost.output
    number    Fee per million output tokens.
  remote_models.[N].cost.cache_read
    number    Cache reading fee per million tokens.
  remote_models.[N].cost.cache_write
    number    Cache writing fee per million tokens.
  remote_models.[N].compat.supports_usage_streaming
    boolean    Whether usage streaming transmission is supported.
  remote_models.[N].compat.supports_developer_role
    boolean    Whether the developer role is supported.
  remote_models.[N].is_builtin
    boolean    Whether the model is a built-in model.
```

## Output Examples

### Successful response example (HTTP 200)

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

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
