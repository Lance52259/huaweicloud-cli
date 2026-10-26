# ListModels

Obtains the model list of a specified vendor. Pagination is supported.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v3/ai-agents/model-providers/{{provider_id}}/models`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace ListModels --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace ListModels --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace ListModels --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
