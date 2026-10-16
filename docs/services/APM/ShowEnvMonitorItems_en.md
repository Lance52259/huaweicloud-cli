# ShowEnvMonitorItems

This API is used to obtain the monitoring item information.

- Service: APM (APM)
- API Version: v1
- Request: `GET /v1/apm2/openapi/view/mainview/get-env-monitor-item-list`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --x-business-id
    required    integer    header    Application ID.
  --env_id
    required    integer    query    Environment ID.
```

## Examples

```bash
hcloud APM ShowEnvMonitorItems --cli-profile=profileName --x-business-id=1 --env_id=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "category_info_list": [
    {
      "category_id": 7,
      "category_name": "Url",
      "display_name": "URL",
      "sequence": 1
    },
    {
      "category_id": 5,
      "category_name": "Base",
      "display_name": "JVM",
      "sequence": 20
    },
    {
      "category_id": 4,
      "category_name": "Exception",
      "display_name": "Exception",
      "sequence": 30
    },
    {
      "category_id": 11,
      "category_name": "Web",
      "display_name": "Web Containers",
      "sequence": 80
    },
    {
      "category_id": 10,
      "category_name": "ProbeInfo",
      "display_name": "Agent Monitoring",
      "sequence": 90
    }
  ],
  "monitor_item_info_list": [
    {
      "category_id": 7,
      "collect_interval": 60,
      "collector_id": 50,
      "collector_name": "Url",
      "disabled": false,
      "display_name": "URL Monitoring",
      "monitor_item_id": 37,
      "sequence": 1,
      "show_in_total": true
    },
    {
      "category_id": 5,
      "collect_interval": 60,
      "collector_id": 36,
      "collector_name": "JVMInfo",
      "disabled": false,
      "display_name": "JVMInfo",
      "monitor_item_id": 16,
      "sequence": 5,
      "show_in_total": true
    },
    {
      "category_id": 5,
      "collect_interval": 60,
      "collector_id": 28,
      "collector_name": "JVM",
      "disabled": false,
      "display_name": "JVM Monitoring",
      "monitor_item_id": 14,
      "sequence": 10,
      "show_in_total": true
    },
    {
      "category_id": 5,
      "collect_interval": 60,
      "collector_id": 38,
      "collector_name": "GC",
      "disabled": false,
      "display_name": "GC Monitoring",
      "monitor_item_id": 18,
      "sequence": 10,
      "show_in_total": true
    },
    {
      "category_id": 5,
      "collect_interval": 60,
      "collector_id": 48,
      "collector_name": "Thread",
      "disabled": false,
      "display_name": "Threads",
      "monitor_item_id": 20,
      "sequence": 10,
      "show_in_total": true
    },
    {
      "category_id": 5,
      "collect_interval": 60,
      "collector_id": 20,
      "collector_name": "JavaMethod",
      "disabled": false,
      "display_name": "Java Method",
      "monitor_item_id": 13,
      "sequence": 15,
      "show_in_total": true
    },
    {
      "category_id": 4,
      "collect_interval": 60,
      "collector_id": 18,
      "collector_name": "Exception",
      "disabled": false,
      "display_name": "Exception Logs",
      "monitor_item_id": 12,
      "sequence": 20,
      "show_in_total": true
    },
    {
      "category_id": 11,
      "collect_interval": 60,
      "collector_id": 24,
      "collector_name": "Tomcat",
      "disabled": false,
      "display_name": "Tomcat Monitoring",
      "monitor_item_id": 41,
      "sequence": 55,
      "show_in_total": true
    },
    {
      "category_id": 10,
      "collect_interval": 60,
      "collector_id": 16,
      "collector_name": "ProbeInfo",
      "disabled": false,
      "display_name": "Agent Monitoring",
      "monitor_item_id": 11,
      "sequence": 60,
      "show_in_total": true
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
