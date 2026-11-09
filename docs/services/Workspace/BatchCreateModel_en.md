# BatchCreateModel

Create models in batches. (If the provider already exists, new models will be added.)

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v3/ai-agents/model-providers/{{provider_id}}/models/batch`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --provider_id
    required    string    path    Provider ID.
  --models.[N].name
    required    string    body    Model name.
  --models.[N].provider_model_id
    required    string    body    Model ID on the provider side.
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
  --models.[N].reasoning
    optional    boolean    body    Whether inference is supported.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace BatchCreateModel --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace BatchCreateModel --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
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
    ]
  },
  "path": {
    "provider_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace BatchCreateModel --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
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
  total
    integer    Total number of created models.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "created_models": [
    {
      "id": "model-uuid-001",
      "input": [
        "text"
      ],
      "is_builtin": true,
      "name": "Qwen3-72B-Chat",
      "provider_model_id": "qwen3-72b-chat"
    },
    {
      "id": "model-uuid-002",
      "input": [
        "text",
        "image"
      ],
      "is_builtin": true,
      "name": "Qwen3-VL-Plus",
      "provider_model_id": "qwen3-vl-plus:free"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
