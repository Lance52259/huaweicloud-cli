# ShowModelGroup

Queries details about a model group, including the simplified information about the associated provider.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v3/ai-agents/model-groups/{{group_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --group_id
    required    string    path    Model group ID.
```

## Examples

```bash
hcloud Workspace ShowModelGroup --cli-profile=profileName --group_id=value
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
  "default_model_id": "model-uuid-001",
  "description": "All available providers and models for text summarization tasks.",
  "id": "group-uuid-001",
  "name": "Text Summarization Model Group",
  "priority": 0,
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
  "update_time": "2026-05-12T10:00:00Z"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
