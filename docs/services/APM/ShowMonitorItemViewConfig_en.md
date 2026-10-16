# ShowMonitorItemViewConfig

This API is used to query monitoring item configurations.

- Service: APM (APM)
- API Version: v1
- Request: `GET /v1/apm2/openapi/view/config/get-monitor-item-view-config`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --x-business-id
    required    integer    header    Application ID.
  --collector_id
    required    integer    query    Collector ID.
  --env_id
    required    integer    query    Environment ID.
```

## Examples

```bash
hcloud APM ShowMonitorItemViewConfig --cli-profile=profileName --x-business-id=1 --collector_id=1 --env_id=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "collector_name": "Url",
  "style": "tab",
  "title": "Url",
  "view_row_list": [
    {
      "title": "",
      "view_list": [
        {
          "collector_name": "Url",
          "field_item_list": [
            {
              "as": "Number of calls",
              "default_value": null,
              "function": "SUM(invokeCount)",
              "precision": null,
              "trace": null,
              "unit": null,
              "visible": true
            },
            {
              "as": "Average response time (ms)",
              "default_value": null,
              "function": "SUM(totalTime)/SUM(invokeCount)",
              "precision": null,
              "trace": null,
              "unit": null,
              "visible": true
            },
            {
              "as": "Number of errors",
              "default_value": null,
              "function": "SUM(errorCount)",
              "precision": null,
              "trace": null,
              "unit": null,
              "visible": true
            },
            {
              "as": "Maximum concurrency",
              "default_value": null,
              "function": "MAX(concurrentMax)",
              "precision": null,
              "trace": null,
              "unit": null,
              "visible": true
            },
            {
              "as": "Maximum response time (ms)",
              "default_value": null,
              "function": "MAX(maxTime)",
              "precision": null,
              "trace": null,
              "unit": null,
              "visible": true
            },
            {
              "as": "0ms-10ms",
              "default_value": null,
              "function": "SUM(range1)",
              "precision": null,
              "trace": null,
              "unit": null,
              "visible": false
            },
            {
              "as": "10ms-100ms",
              "default_value": null,
              "function": "SUM(range2)",
              "precision": null,
              "trace": null,
              "unit": null,
              "visible": false
            },
            {
              "as": "100ms-500ms",
              "default_value": null,
              "function": "SUM(range3)",
              "precision": null,
              "trace": null,
              "unit": null,
              "visible": false
            },
            {
              "as": "500ms-1s",
              "default_value": null,
              "function": "SUM(range4)",
              "precision": null,
              "trace": null,
              "unit": null,
              "visible": false
            },
            {
              "as": "1s-10s",
              "default_value": null,
              "function": "SUM(range5)",
              "precision": null,
              "trace": null,
              "unit": null,
              "visible": false
            },
            {
              "as": "10s-n",
              "default_value": null,
              "function": "SUM(range6)",
              "precision": null,
              "trace": null,
              "unit": null,
              "visible": false
            }
          ],
          "filter": "",
          "group_by": "url,method",
          "latest": null,
          "metric_set": "url",
          "order_by": null,
          "span": true,
          "span_field": "source",
          "table_direction": null,
          "title": "URL Summary",
          "view_type": "sumtable"
        }
      ]
    },
    {
      "title": "",
      "view_list": [
        {
          "collector_name": "Url",
          "field_item_list": [
            {
              "as": "Count",
              "default_value": null,
              "function": "SUM(count)",
              "precision": null,
              "trace": null,
              "unit": null,
              "visible": true
            },
            {
              "as": "Latest URL",
              "default_value": null,
              "function": "LAST(url)",
              "precision": null,
              "trace": null,
              "unit": null,
              "visible": true
            }
          ],
          "filter": "",
          "group_by": "code",
          "latest": null,
          "metric_set": "statuscode",
          "order_by": null,
          "span": true,
          "span_field": "code",
          "table_direction": null,
          "title": "Status Code Summary",
          "view_type": "sumtable"
        }
      ]
    },
    {
      "title": "",
      "view_list": [
        {
          "collector_name": "Url",
          "field_item_list": [
            {
              "as": "Number of calls",
              "default_value": null,
              "function": "SUM(invokeCount)",
              "precision": null,
              "trace": null,
              "unit": null,
              "visible": true
            },
            {
              "as": "Average response time (ms)",
              "default_value": null,
              "function": "SUM(totalTime)/SUM(invokeCount)",
              "precision": null,
              "trace": null,
              "unit": null,
              "visible": true
            },
            {
              "as": "Number of errors",
              "default_value": null,
              "function": "SUM(errorCount)",
              "precision": null,
              "trace": null,
              "unit": null,
              "visible": true
            }
          ],
          "filter": "",
          "group_by": "clusterId",
          "latest": null,
          "metric_set": "user",
          "order_by": null,
          "span": null,
          "span_field": null,
          "table_direction": null,
          "title": "Cluster Summary",
          "view_type": "sumtable"
        }
      ]
    },
    {
      "title": "",
      "view_list": [
        {
          "collector_name": "Url",
          "field_item_list": [
            {
              "as": "Total number of requests",
              "default_value": null,
              "function": "SUM(invokeCount)",
              "precision": null,
              "trace": null,
              "unit": null,
              "visible": true
            },
            {
              "as": "Average response time (ms)",
              "default_value": null,
              "function": "SUM(totalTime)/SUM(invokeCount)",
              "precision": null,
              "trace": null,
              "unit": null,
              "visible": true
            },
            {
              "as": "Number of errors",
              "default_value": null,
              "function": "SUM(errorCount)",
              "precision": null,
              "trace": null,
              "unit": null,
              "visible": true
            }
          ],
          "filter": "",
          "group_by": "",
          "latest": null,
          "metric_set": "total",
          "order_by": null,
          "span": null,
          "span_field": null,
          "table_direction": null,
          "title": "Dashboard",
          "view_type": "trend"
        }
      ]
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
