# SaveMonitorItemConfig

This API is used to save a monitoring item.

- Service: APM (APM)
- API Version: v1
- Request: `POST /v1/apm2/openapi/apm-service/monitor-item-mgr/save-monitor-item-config`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --x-business-id
    required    integer    header    Application ID.
  --env_id
    required    integer    body    Environment ID.
  --monitor_item_id
    required    integer    body    Monitoring item ID.
  --config_value_list.[N].config_name
    optional    string    body    Configuration item name.
  --config_value_list.[N].config_value
    optional    string    body    Configuration item value.
  --config_value_list.[N].should_override
    optional    boolean    body    Rewrite or not.
  --interval
    optional    integer    body    Collection interval, in seconds.
```

## Examples

1. Run `hcloud APM SaveMonitorItemConfig --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud APM SaveMonitorItemConfig --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "config_value_list": [
      {
        "config_name": "value",
        "config_value": "value",
        "should_override": true
      }
    ],
    "env_id": 1,
    "interval": 1,
    "monitor_item_id": 1
  }
}
```

```bash
hcloud APM SaveMonitorItemConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "flag": "ok"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
