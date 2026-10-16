# ListSubscribeAiAssistantUsers

Queries the projects, user groups, and users with AI Assistant Subscriptions.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v3/users/ai-assistant/subscribe`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --limit
    optional    integer    query    Limits the quantity of returned users in pagination query. If this parameter is not specified, all users who meet the query criteria are returned.
  --offset
    optional    integer    query    Start number of records in pagination query.
```

## Examples

```bash
hcloud Workspace ListSubscribeAiAssistantUsers --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total_count
    integer    Total number of users with subscriptions.
  users.[N].user_id
    string    User ID.
  users.[N].user_name
    string    Desktop username.
  users.[N].user_phone
    string    Mobile number of the user.
  users.[N].ai_func
    boolean    Whether the AI function is enabled.
    * **true**: enabled.
    * **false**: disabled.
  usergroups.[N].group_id
    string    User group ID.
  usergroups.[N].group_name
    string    User group name.
  usergroups.[N].ai_func
    boolean    Whether the AI function is enabled.
    * **true**: enabled
    * **false**: disabled
  project.project_id
    string    Project ID.
  project.ai_func
    boolean    Whether the AI function is enabled.
    * **true**: enabled
    * **false**: disabled
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "project": {
    "ai_func": true,
    "project_id": "2b31ed520xxxxxxebedb6e57xxxxxxxx"
  },
  "total_count": 100,
  "usergroups": [
    {
      "ai_func": false,
      "group_id": "8885bcc45da1f762015da20130a1000"
    }
  ],
  "users": [
    {
      "ai_func": true,
      "user_id": "1c873056-9f4d-11ec-b909-0242ac120002"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
