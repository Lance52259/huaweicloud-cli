# ShowRabbitMqProjectTags

This API is used to query project tags.

- Service: RabbitMQ (RabbitMQ)
- API Version: v2
- Request: `GET /v2/{{project_id}}/rabbitmq/tags`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
```

## Examples

```bash
hcloud RabbitMQ ShowRabbitMqProjectTags --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    **Definition**
    Total number of query results.
    **Range**
    N/A
  next_offset
    integer    **Definition**
    Next offset.
    **Range**
    N/A
  previous_offset
    integer    **Definition**
    Previous offset.
    **Range**
    N/A
  tags.[N].key
    string    **Definition**:
    Tag key.
    **Range**:
    N/A
  tags.[N].values.[N]
    array<string>    **Definition**:
    Tag value.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "next_offset": -1,
  "previous_offset": -1,
  "tags": [
    {
      "key": "key1",
      "values": [
        "value-test",
        "value1"
      ]
    },
    {
      "key": "key2",
      "values": [
        "value2"
      ]
    }
  ],
  "total": 2
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
