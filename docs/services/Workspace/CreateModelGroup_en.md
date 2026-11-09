# CreateModelGroup

Adds a model group and associates it with a provider.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v3/ai-agents/model-groups`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --name
    required    string    body    Group name.
  --description
    optional    string    body    Group description.
  --provider_ids.[N]
    optional    array<string>    body    (Optional) List of initially associated provider IDs.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace CreateModelGroup --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace CreateModelGroup --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "description": "All available providers and models for text summarization tasks.",
    "name": "Text summarization model group.",
    "provider_ids": [
      {}
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace CreateModelGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
