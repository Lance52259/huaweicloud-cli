# ListModels

Obtains the model list of a specified vendor. Pagination is supported.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v3/ai-agents/model-providers/{{provider_id}}/models`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --provider_id
    required    string    path    Provider ID.
  --group_id
    optional    string    query    Group ID for filtering.
  --limit
    optional    integer    query    Number of records on each page. The default value is **10**.
  --name
    optional    string    query    Fuzzy search by name.
  --offset
    optional    integer    query    Offset. The default value is **0**.
```

## Examples

1. Run `hcloud Workspace ListModels --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace ListModels --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "provider_id": "value"
  },
  "query": {
    "group_id": "value",
    "limit": 1,
    "name": "value",
    "offset": 1
  }
}
```

```bash
hcloud Workspace ListModels --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total quantity.
  items.[N]
    array<string>    Model list item information.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "items": [
    {
      "description": "Multimodal Understanding Model",
      "id": "model-uuid-001",
      "input": [
        "text",
        "image"
      ],
      "is_builtin": true,
      "name": "Qwen3-VL-Plus",
      "provider_model_id": "qwen3-vl-plus:free"
    },
    {
      "description": "General Dialog Model",
      "id": "model-uuid-002",
      "input": [
        "text"
      ],
      "is_builtin": true,
      "name": "Qwen3-72B-Chat",
      "provider_model_id": "qwen3-72b-chat"
    }
  ],
  "total": 2
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
