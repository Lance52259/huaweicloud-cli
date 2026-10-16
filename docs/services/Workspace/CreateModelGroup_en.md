# CreateModelGroup

Adds a model group and associates it with a provider.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v3/ai-agents/model-groups`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --name
    required    string    body    Group name.
  --description
    optional    string    body    Group description.
  --provider_ids.[N]
    optional    array<string>    body    (Optional) List of initially associated provider IDs.
```

## Examples

1. Run `hcloud Workspace CreateModelGroup --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace CreateModelGroup --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "description": "value",
    "name": "value",
    "provider_ids": [
      {}
    ]
  }
}
```

```bash
hcloud Workspace CreateModelGroup --cli-profile=profileName --cli-jsonInput=request.json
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
    string    Associated record ID.
  providers.[N].group_id
    string    Model group ID.
  providers.[N].provider_id
    string    Provider ID.
  providers.[N].create_time
    string    Creation time (in ISO 8601 format and UTC time zone).
  providers.[N].update_time
    string    Update time (in ISO 8601 format and UTC time zone).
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
  "default_model_id": "",
  "description": "All available providers and models for text summarization tasks.",
  "id": "group-uuid-001",
  "name": "Text Summarization Model Group",
  "priority": 0,
  "providers": [
    {
      "create_time": "2026-05-12T10:00:00Z",
      "group_id": "group-uuid-001",
      "id": "gp-uuid-001",
      "provider_id": "provider-uuid-001",
      "update_time": "2026-05-12T10:00:00Z"
    },
    {
      "create_time": "2026-05-12T10:00:00Z",
      "group_id": "group-uuid-001",
      "id": "gp-uuid-002",
      "provider_id": "provider-uuid-002",
      "update_time": "2026-05-12T10:00:00Z"
    }
  ],
  "update_time": "2026-05-12T10:00:00Z"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
