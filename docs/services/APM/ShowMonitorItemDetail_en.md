# ShowMonitorItemDetail

This API is used to obtain the details about a monitoring item.

- Service: APM (APM)
- API Version: v1
- Request: `GET /v1/apm2/openapi/apm-service/monitor-item-mgr/get-monitor-item-detail`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --x-business-id
    required    integer    header    Application ID.
  --env_id
    required    integer    query    Environment ID.
  --monitor_item_id
    required    integer    query    Monitored item ID.
```

## Examples

```bash
hcloud APM ShowMonitorItemDetail --cli-profile=profileName --x-business-id=1 --env_id=1 --monitor_item_id=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  collector_id
    string    Collector ID.
  config_item_list
    array    Collection parameter list.
  config_item_list.config_data_type
    string    Data type.
  config_item_list.config_name
    string    Configuration item name.
  config_item_list.dead_version
    string    End version.
  config_item_list.default_value
    string    Default value.
  config_item_list.display_name
    string    Display name.
  config_item_list.max_length
    integer    Maximum length.
  config_item_list.max_value
    number    Maximum value.
  config_item_list.min_value
    number    Minimum value.
  config_item_list.object_array_patterns
    array    Object array.
  config_item_list.object_array_patterns.hint
    string    Prompt information.
  config_item_list.object_array_patterns.key
    string    Key.
  config_item_list.object_array_patterns.max_length
    integer    Maximum length.
  config_item_list.object_array_patterns.max_value
    number    Maximum value.
  config_item_list.object_array_patterns.min_value
    number    Minimum value.
  config_item_list.object_array_patterns.nullable
    boolean    Whether this parameter can be left empty.
  config_item_list.object_array_patterns.type
    string    Object type.
  config_item_list.option_values
    array    Optional value.
  config_item_list.option_values.hint
    string    Prompt information.
  config_item_list.option_values.value
    string    Optional value.
  config_item_list.override_list
    array    Actual value.
  config_item_list.override_list.env_tag_id
    integer    Environment tag ID.
  config_item_list.override_list.env_tag_name
    string    Environment tag name.
  config_item_list.override_list.key
    string    Environment tag key.
  config_item_list.override_list.value
    string    Environment tag value.
  config_item_list.since_version
    string    Start version.
  config_item_list.value
    string    Value.
  interval
    string    Collection interval, in seconds.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "collector_id": "string",
  "config_item_list": [
    {
      "config_data_type": "string",
      "config_name": "string",
      "dead_version": "string",
      "default_value": "string",
      "display_name": "string",
      "max_length": 0,
      "max_value": 0,
      "min_value": 0,
      "object_array_patterns": [
        {
          "hint": "string",
          "key": "string",
          "max_length": 0,
          "max_value": 0,
          "min_value": 0,
          "nullable": true,
          "type": "string"
        }
      ],
      "option_values": [
        {
          "hint": "string",
          "value": "string"
        }
      ],
      "override_list": [
        {
          "env_tag_id": 0,
          "env_tag_name": "string",
          "key": "string",
          "value": "string"
        }
      ],
      "since_version": "string",
      "value": "string"
    }
  ],
  "interval": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
