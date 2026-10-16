# ListModelGroupResources

Queries application objects (agent instances or desktop tags) associated with a model group by page.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v3/ai-agents/model-groups/{{group_id}}/resources`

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
  --resource_type
    optional    string    query    (Optional) Resource type filter. The value can be **DESKTOP** or **DESKTOP_TAG**.
```

## Examples

1. Run `hcloud Workspace ListModelGroupResources --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace ListModelGroupResources --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "group_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "resource_type": "value"
  }
}
```

```bash
hcloud Workspace ListModelGroupResources --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total quantity.
  items.[N].id
    integer    Associated record ID.
  items.[N].resource_type
    string    Resource type. The value can be **DESKTOP** (desktop instance) or **DESKTOP_TAG** (desktop tag).
  items.[N].resource_id
    string    Resource ID (agent instance ID or desktop tag ID).
  items.[N].resource_name
    string    Resource name (desktop instance name or desktop tag in **key:value** format).
  items.[N].created_time
    string    Association creation time (in ISO 8601 format and UTC time zone).
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "items": [
    {
      "created_time": "2026-05-12T10:00:00Z",
      "id": 1,
      "resource_id": "agent-instance-001",
      "resource_name": "desktop-001",
      "resource_type": "DESKTOP"
    },
    {
      "created_time": "2026-05-12T11:00:00Z",
      "id": 2,
      "resource_id": "env:production",
      "resource_name": "env:production",
      "resource_type": "DESKTOP_TAG"
    }
  ],
  "total": 2
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
