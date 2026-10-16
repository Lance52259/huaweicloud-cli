# ShowRocketMqConfigs

This API is used to query RocketMQ configurations. Configuration details will be returned.

- Service: RocketMQ (RocketMQ)
- API Version: v2
- Request: `GET /v2/{{project_id}}/rocketmq/instances/{{instance_id}}/configs`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    **Definition**
    Instance ID. You can call the API for querying all instances to obtain the instance ID. The instance ID is in the response body.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --limit
    optional    integer    query    **Definition**
    Number of records to query.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --offset
    optional    integer    query    **Definition**
    Offset, which is the position where the query starts. The value must be greater than or equal to 0.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

```bash
hcloud RocketMQ ShowRocketMqConfigs --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total
    number    **Definition**
    Total number.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  next_offset
    integer    **Definition**
    Offset of the next page.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  previous_offset
    integer    **Definition**
    Offset of the previous page.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  rocketmq_configs.[N].name
    string    **Definition**
    RocketMQ configuration name.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  rocketmq_configs.[N].value
    string    **Definition**
    RocketMQ configuration current value.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  rocketmq_configs.[N].config_type
    string    **Definition**
    RocketMQ configuration type.
    **Constraints**
    N/A
    **Range**
    - **dynamic**
    - **static**
    **Default Value**
    N/A
  rocketmq_configs.[N].default_value
    string    **Definition**
    RocketMQ configuration default value.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  rocketmq_configs.[N].valid_values
    string    **Definition**
    RocketMQ configuration value range.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  rocketmq_configs.[N].value_type
    string    **Definition**
    RocketMQ configuration value type.
    **Constraints**
    N/A
    **Range**
    - **integer**
    - **boolean**
    **Default Value**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "next_offset": -1,
  "previous_offset": -1,
  "rocketmq_configs": [
    {
      "config_type": "dynamic",
      "default_value": "48",
      "name": "fileReservedTime",
      "valid_values": "1~720",
      "value": "48",
      "value_type": "integer"
    }
  ],
  "total": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
