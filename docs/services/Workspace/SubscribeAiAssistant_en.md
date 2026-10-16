# SubscribeAiAssistant

Subscribers can use AI-powered capabilities.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v3/users/ai-assistant/subscribe`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud Workspace SubscribeAiAssistant --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace SubscribeAiAssistant --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "add": {
      "project": {
        "project_id": "value"
      },
      "usergroups": [
        {
          "group_id": "value"
        }
      ],
      "users": [
        {
          "user_id": "value"
        }
      ]
    },
    "delete": {
      "project": {
        "project_id": "value"
      },
      "usergroups": [
        {
          "group_id": "value"
        }
      ],
      "users": [
        {
          "user_id": "value"
        }
      ]
    }
  }
}
```

```bash
hcloud Workspace SubscribeAiAssistant --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
