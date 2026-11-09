# SubscribeAiAssistant

Subscribers can use AI-powered capabilities.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v3/users/ai-assistant/subscribe`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --add.project.project_id
    optional    string    body    Project ID.
  --add.usergroups.[N].group_id
    optional    string    body    User group ID.
  --add.users.[N].user_id
    optional    string    body    User ID.
  --delete.project.project_id
    optional    string    body    Project ID.
  --delete.usergroups.[N].group_id
    optional    string    body    User group ID.
  --delete.users.[N].user_id
    optional    string    body    User ID.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace SubscribeAiAssistant --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace SubscribeAiAssistant --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "add": {
      "project": {
        "project_id": "proj-001"
      },
      "usergroups": [
        {
          "group_id": "group-001"
        }
      ],
      "users": [
        {
          "user_id": "1c873056-9f4d-11ec-b909-0242ac120002"
        }
      ]
    },
    "delete": {
      "project": {
        "project_id": "proj-001"
      },
      "usergroups": [
        {
          "group_id": "group-001"
        }
      ],
      "users": [
        {
          "user_id": "1c873056-9f4d-11ec-b909-0242ac120002"
        }
      ]
    }
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace SubscribeAiAssistant --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
