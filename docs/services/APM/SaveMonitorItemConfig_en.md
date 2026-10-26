# SaveMonitorItemConfig

This API is used to save a monitoring item.

- Service: APM (APM)
- API Version: v1
- Request: `POST /v1/apm2/openapi/apm-service/monitor-item-mgr/save-monitor-item-config`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud APM SaveMonitorItemConfig --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud APM SaveMonitorItemConfig --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud APM SaveMonitorItemConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "flag": "ok"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
