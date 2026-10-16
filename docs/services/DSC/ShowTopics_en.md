# ShowTopics

This API is used to query alarm notification topics. The default topic, number of confirmed topics, and list are returned.

- Service: DSC (DSC)
- API Version: v1
- Request: `GET /v1/{{project_id}}/sdg/smn/topics`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    integer    query    Page limit
  --offset
    optional    integer    query    Page number
```

## Examples

```bash
hcloud DSC ShowTopics --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    DSC alarm topic ID (Not Simple Message Notification topic ID)
  default_topic_urn
    string    Unique resource identifier of the default SMN topic
  topic_count
    integer    Number of confirmed SMN topics
  topics.[N].name
    string    SMN topic name
  topics.[N].topic_urn
    string    Unique resource identifier of an SMN topic
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "default_topic_urn": "xxxxxx",
  "topic_count": 1,
  "topics": [
    {
      "name": "xxxxxx",
      "topic_urn": "xxxxxx"
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "dsc.40000011",
  "error_msg": "Invalid parameter"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
