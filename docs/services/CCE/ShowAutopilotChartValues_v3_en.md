# ShowAutopilotChartValues

This API is used to obtain chart values.

- Service: CCE (CCE)
- API Version: v3
- Request: `GET /autopilot/v2/charts/{{chart_id}}/values`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --chart_id
    required    string    path    **Definition** 
    Chart ID 
    **Constraints** 
    N/A 
    **Range** 
    N/A 
    **Default Value** 
    N/A
```

## Examples

```bash
hcloud CCE ShowAutopilotChartValues/v3 --cli-profile=profileName --chart_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  values.basic
    object    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "values": {
    "basic": {
      "admin_password": "******",
      "admin_username": "username"
    },
    "global": {
      "magento_EIP": "127.0.0.1",
      "magento_EPORT": 32080,
      "namespace": "demo"
    },
    "image": {
      "magento_image": "example.com/demo/magento:latest",
      "mysql_image": "example.com/demo/mysql:5.7.14"
    }
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
