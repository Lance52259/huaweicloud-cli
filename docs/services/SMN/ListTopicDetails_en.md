# ListTopicDetails

This API is used to query details about a topic.

- Service: SMN (SMN)
- API Version: v2
- Request: `GET /v2/{{project_id}}/notifications/topics/{{topic_urn}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --topic_urn
    required    string    path    Specifies the resource identifier of the topic, which is unique. To obtain the resource identifier, see [Querying Topics](smn_api_51004.xml).
```

## Examples

```bash
hcloud SMN ListTopicDetails --cli-profile=profileName --project_id=value --topic_urn=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  update_time
    string    Specifies when the topic was updated. The UTC time is in YYYY-MM-DDTHH:MM:SSZ format.
  push_policy
    integer    Specifies the message push policy. 0 indicates that the message sending fails and the message is cached in the queue. 1 indicates that the failed message is discarded.
  create_time
    string    Specifies when the topic is created. The UTC time is in YYYY-MM-DDTHH:MM:SSZ format.
  name
    string    Specifies the topic name.
  topic_urn
    string    It is the unique identifier of a topic. To obtain the resource identifier, see [Querying Topics](smn_api_51004.xml).
  display_name
    string    Specifies the topic display name, which is presented as the name of the email sender in email messages.
  request_id
    string    Specifies the request ID, which is unique.
  enterprise_project_id
    string    Specifies the enterprise project ID.
  topic_id
    string    Specifies the topic ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "create_time": "2016-08-01T02:16:38Z",
  "display_name": "test create topic v2",
  "enterprise_project_id": "0",
  "name": "test_create_topic_v2",
  "push_policy": 0,
  "request_id": "6837531fd3f54550927b930180a706bf",
  "topic_id": "84698185946d44d08431aa441d8e2cf2",
  "topic_urn": "urn:smn:regionId:8bad8a40e0f7462f8c1676e3f93a8183:test_create_topic_v2",
  "update_time": "2016-08-01T02:16:38Z"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
