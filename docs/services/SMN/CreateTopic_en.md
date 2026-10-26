# CreateTopic

This API is used to create a topic. Each user can create up to 3,000 topics. In high-concurrent scenarios, a user may create a few topics more than 3,000.
The API is idempotent. It returns a successful result after creating a topic. If a topic of the same name already exists, the status code is 200. Otherwise, the status code is 201.

- Service: SMN (SMN)
- API Version: v2
- Request: `POST /v2/{{project_id}}/notifications/topics`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --display_name
    required    string    body    Specifies the topic display name, which is presented as the name of the email sender in email messages. The display name cannot exceed 192 bytes. display_name is left blank by default.
  --name
    required    string    body    Specifies the topic name. Enter 1 to 255 characters. Only letters, digits, hyphens (-), and underscores (_) are allowed. The topic name must start with a letter or digit.
  --enterprise_project_id
    optional    string    body    Specifies the enterprise project ID. It is required only when the enterprise project function is enabled.
```

## Examples

```bash
hcloud SMN CreateTopic --cli-profile=profileName --project_id=value --display_name=value --name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  request_id
    string    Specifies the request ID, which is unique.
  topic_urn
    string    Specifies the resource identifier of the topic, which is unique. To obtain the resource identifier, see [Querying Topics].
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "request_id": "6a63a18b8bab40ffb71ebd9cb80d0085",
  "topic_urn": "urn:smn:regionId:f96188c7ccaf4ffba0c9aa149ab2bd57:test_topic_v2"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
