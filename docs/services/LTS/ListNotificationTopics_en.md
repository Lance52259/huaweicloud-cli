# ListNotificationTopics

This interface is used to query SMN topics.

- Service: LTS (LTS)
- API Version: v2
- Request: `GET /v2/{{project_id}}/lts/notifications/topics`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    required    integer    query    Data volume per page. The maximum value is 100.
  --offset
    required    integer    query    Queries the cursor. The initial value is 0. The value is obtained from the previous return value.
```

## Examples

```bash
hcloud LTS ListNotificationTopics --cli-profile=profileName --project_id=value --limit=1 --offset=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    request_id
  topic_count
    integer    Number of topics
  topics
    array    Subject Information
  topics.display_name
    string    Display name of a topic, which is displayed as the email sender when an email message is pushed.
  topics.name
    string    Subject Name
  topics.push_policy
    integer    Message push policy
  topics.topic_urn
    string    Unique resource ID of a topic.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "request_id": "string",
  "topic_count": 0,
  "topics": [
    {
      "display_name": "string",
      "name": "string",
      "push_policy": 0,
      "topic_urn": "string"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
