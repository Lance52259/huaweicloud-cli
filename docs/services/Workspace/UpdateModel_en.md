# UpdateModel

Updates model information.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `PUT /v3/ai-agents/model-providers/{{provider_id}}/models/{{model_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --model_id
    required    string    path    Model ID.
  --provider_id
    required    string    path    Provider ID.
  --compat.supports_developer_role
    optional    boolean    body    Whether the developer role is supported.
  --compat.supports_usage_streaming
    optional    boolean    body    Whether usage streaming transmission is supported.
  --context_window
    optional    integer    body    Maximum context window.
  --cost.cache_read
    optional    number    body    Cache reading fee per million tokens.
  --cost.cache_write
    optional    number    body    Cache writing fee per million tokens.
  --cost.input
    optional    number    body    Fee per million input tokens.
  --cost.output
    optional    number    body    Fee per million output tokens.
  --description
    optional    string    body    Model description.
  --input.[N]
    optional    array<string>    body    Input type array.
  --max_tokens
    optional    integer    body    Maximum number of output tokens.
  --name
    optional    string    body    Model name.
  --reasoning
    optional    boolean    body    Whether inference is supported.
```

## Examples

1. Run `hcloud Workspace UpdateModel --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace UpdateModel --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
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
    "reasoning": true
  },
  "path": {
    "model_id": "value",
    "provider_id": "value"
  }
}
```

```bash
hcloud Workspace UpdateModel --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Model ID.
  name
    string    Model name.
  input.[N]
    array<string>    Input type array.
  context_window
    integer    Maximum context window.
  max_tokens
    integer    Maximum number of output tokens.
  reasoning
    boolean    Whether inference is supported.
  cost.input
    number    Fee per million input tokens.
  cost.output
    number    Fee per million output tokens.
  cost.cache_read
    number    Cache reading fee per million tokens.
  cost.cache_write
    number    Cache writing fee per million tokens.
  compat.supports_usage_streaming
    boolean    Whether usage streaming transmission is supported.
  compat.supports_developer_role
    boolean    Whether the developer role is supported.
  is_builtin
    boolean    Whether the model is a built-in model.
  provider_model_id
    string    Model ID on the provider side.
  provider_id
    string    Provider ID.
  provider_name
    string    Provider name.
  description
    string    Model description.
  priority
    integer    Intra-group sorting priority.
  create_time
    string    Creation time.
  update_time
    string    Update time.
  groups.[N].id
    string    Group ID.
  groups.[N].name
    string    Group name.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "context_window": 128000,
  "id": "model-uuid-001",
  "input": [
    "text",
    "image"
  ],
  "max_tokens": 4096,
  "name": "Qwen3-VL-Plus (Updated)",
  "provider_model_id": "qwen3-vl-plus:free",
  "reasoning": true,
  "update_time": "2026-05-12T12:00:00Z"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
