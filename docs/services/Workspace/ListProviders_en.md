# ListProviders

Lists suppliers. Pagination and multi-dimensional filtering are supported.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v3/ai-agents/model-providers`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --group_id
    optional    string    query    Filter by group (association query).
  --limit
    optional    integer    query    Number of records on each page. The default value is **10**, and the maximum value is **100**.
  --name
    optional    string    query    Fuzzy search by name.
  --offset
    optional    integer    query    Offset. The default value is **0**.
  --provider_type
    optional    string    query    Filter by provider type.
  --status
    optional    string    query    Filter by status. The value can be **connected**, **disconnected**, or **unverified**.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace ListProviders --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace ListProviders --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "group_id": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "provider_type": "value",
    "status": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace ListProviders --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total quantity.
  items.[N].id
    string    Provider ID.
  items.[N].provider_name
    string    Provider name.
  items.[N].provider_type
    string    Provider type.
  items.[N].provider_id
    string    Provider ID.
  items.[N].base_url
    string    Provider base URL.
  items.[N].connection_status
    string    Connection status. The value can be **connected**, **disconnected**, or **unverified**.
  items.[N].model_count
    integer    Number of subordinate models.
  items.[N].group_count
    integer    Number of associated model groups.
  items.[N].last_verify_time
    string    Last verification time.
  items.[N].create_time
    string    Creation time (in ISO 8601 format and UTC time zone).
  items.[N].update_time
    string    Update time (in ISO 8601 format and UTC time zone).
  items.[N].is_builtin
    boolean    Whether the provider is a built-in provider.
  items.[N].api_type
    string    API protocol type (OpenAI/Anthropic).
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "items": [
    {
      "api_type": "OpenAI",
      "base_url": "https://api-ap-southeast-1.modelarts-maas.com/v2",
      "connection_status": "connected",
      "create_time": "2026-05-12T10:00:00Z",
      "group_count": 3,
      "id": "provider-uuid-001",
      "is_builtin": true,
      "last_verify_time": "2026-05-12T14:30:00Z",
      "model_count": 12,
      "provider_id": "provider-uuid-001",
      "provider_name": "Huawei Cloud MaaS",
      "provider_type": "hw_maas",
      "update_time": "2026-05-12T14:30:00Z"
    },
    {
      "api_type": "OpenAI",
      "base_url": "https://api.openai.com/v2",
      "connection_status": "connected",
      "create_time": "2026-05-12T09:00:00Z",
      "group_count": 1,
      "id": "provider-uuid-002",
      "is_builtin": false,
      "last_verify_time": "2026-05-12T14:00:00Z",
      "model_count": 5,
      "provider_id": "provider-uuid-002",
      "provider_name": "OpenAI",
      "provider_type": "openai",
      "update_time": "2026-05-12T14:00:00Z"
    }
  ],
  "total": 2
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
