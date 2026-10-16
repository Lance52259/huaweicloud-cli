# UpdateModelGroup

Updates information about a model group.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `PUT /v3/ai-agents/model-groups/{{group_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --group_id
    required    string    path    Model group ID.
  --default_model_id
    optional    string    body    Default model ID.
  --description
    optional    string    body    Group description.
  --name
    optional    string    body    Group name.
  --priority
    optional    integer    body    Group priority. The minimum value is **1**.
```

## Examples

1. Run `hcloud Workspace UpdateModelGroup --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace UpdateModelGroup --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "default_model_id": "value",
    "description": "value",
    "name": "value",
    "priority": 1
  },
  "path": {
    "group_id": "value"
  }
}
```

```bash
hcloud Workspace UpdateModelGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Group ID.
  name
    string    Group name.
  description
    string    Group description.
  priority
    integer    Group priority.
  default_model_id
    string    Default model ID.
  providers.[N].id
    string    Provider ID.
  providers.[N].provider_name
    string    Provider name.
  create_time
    string    Creation time (in ISO 8601 format and UTC time zone).
  update_time
    string    Update time (in ISO 8601 format and UTC time zone).
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "create_time": "2026-05-12T10:00:00Z",
  "default_model_id": "model-uuid-002",
  "description": "Updated description.",
  "id": "group-uuid-001",
  "name": "Text Summarization Model Group (Updated)",
  "priority": 1,
  "providers": [
    {
      "id": "provider-uuid-001",
      "provider_name": "OpenAI"
    },
    {
      "id": "provider-uuid-002",
      "provider_name": "Huawei Cloud MaaS"
    }
  ],
  "update_time": "2026-05-12T12:00:00Z"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
