# ListModelGroups

Lists model groups. Fuzzy search is supported.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v3/ai-agents/model-groups`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --limit
    optional    integer    query    Page size. The default value is **20**.
  --name
    optional    string    query    Group name. Fuzzy match is supported.
  --offset
    optional    integer    query    Offset. The default value is **0**.
  --status
    optional    string    query    Group status. The value can be **draft**, **active**, **inactive**, or **deprecated**.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace ListModelGroups --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace ListModelGroups --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "limit": 1,
    "name": "value",
    "offset": 1,
    "status": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace ListModelGroups --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total quantity.
  items.[N].id
    string    Model group ID.
  items.[N].name
    string    Group name.
  items.[N].description
    string    Group description.
  items.[N].priority
    integer    Group priority.
  items.[N].default_model_id
    string    Default model ID.
  items.[N].provider_count
    integer    Number of associated providers.
  items.[N].resource_count
    integer    Number of associated application objects (agent instances and desktop tags).
  items.[N].create_time
    string    Creation time (in ISO 8601 format and UTC time zone).
  items.[N].update_time
    string    Update time (in ISO 8601 format and UTC time zone).
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "items": [
    {
      "create_time": "2026-05-12T10:00:00Z",
      "default_model_id": "model-uuid-001",
      "description": "All available providers and models for text summarization tasks.",
      "id": "group-uuid-001",
      "name": "Text Summarization Model Group",
      "priority": 0,
      "provider_count": 3,
      "resource_count": 5,
      "update_time": "2026-05-12T10:00:00Z"
    },
    {
      "create_time": "2026-05-12T11:00:00Z",
      "default_model_id": "",
      "description": "Code Generation and Completion Model",
      "id": "group-uuid-002",
      "name": "Code Generation Model Group",
      "priority": 1,
      "provider_count": 2,
      "resource_count": 3,
      "update_time": "2026-05-12T11:00:00Z"
    }
  ],
  "total": 2
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
