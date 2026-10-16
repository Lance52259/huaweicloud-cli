# ListModelGroupProviders

Queries providers associated with a model group by page.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v3/ai-agents/model-groups/{{group_id}}/providers`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --group_id
    required    string    path    Model group ID.
  --limit
    optional    integer    query    Page size. The default value is **20**.
  --offset
    optional    integer    query    Offset. The default value is **0**.
```

## Examples

```bash
hcloud Workspace ListModelGroupProviders --cli-profile=profileName --group_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total quantity.
  items.[N].id
    string    Associated record ID.
  items.[N].group_id
    string    Group ID.
  items.[N].provider_id
    string    Provider ID.
  items.[N].provider_name
    string    Provider name.
  items.[N].provider_type
    string    Provider type.
  items.[N].base_url
    string    Provider base URL.
  items.[N].connection_status
    string    Connection status.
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
      "base_url": "https://api.openai.com/v3/ai-agents",
      "connection_status": "connected",
      "create_time": "2026-05-12T10:00:00Z",
      "group_id": "group-uuid-001",
      "id": "gp-uuid-001",
      "provider_id": "provider-uuid-001",
      "provider_name": "OpenAI",
      "provider_type": "openai",
      "update_time": "2026-05-12T10:00:00Z"
    },
    {
      "base_url": "https://api-ap-southeast-1.modelarts-maas.com/v2",
      "connection_status": "connected",
      "create_time": "2026-05-12T10:00:00Z",
      "group_id": "group-uuid-001",
      "id": "gp-uuid-002",
      "provider_id": "provider-uuid-002",
      "provider_name": "Huawei Cloud MaaS",
      "provider_type": "hw_maas",
      "update_time": "2026-05-12T10:00:00Z"
    }
  ],
  "total": 2
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
