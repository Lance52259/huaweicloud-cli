# ShowRabbitMqTags

This API is used to query instance tags.

- Service: RabbitMQ (RabbitMQ)
- API Version: v2
- Request: `GET /v2/{{project_id}}/rabbitmq/{{instance_id}}/tags`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
```

## Examples

```bash
hcloud RabbitMQ ShowRabbitMqTags --cli-profile=profileName --project_id=value --instance_id=value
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
    string    **Definition**
    Tag key.
    **Constraints**
    - Cannot be left blank.
    
    - Must be unique for the same instance.
    
    - Can contain 1 to 128 characters.
    
    - Can contain letters, digits, spaces, and special characters _.:=+-@
    
    - Cannot start with **_sys_**
    
    - Cannot start or end with a space.
    **Range**
    N/A
    **Default Value**
    N/A
  tags.[N].value
    string    **Definition**
    Tag value.
    **Constraints**
    - Can contain 0 to 255 characters.
    
    - Can contain letters, digits, spaces, and special characters _.:=+-@
    **Range**
    N/A
    **Default Value**
    N/A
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
      "value": "value1"
    },
    {
      "key": "key2",
      "value": "value2"
    }
  ],
  "total": 2
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
