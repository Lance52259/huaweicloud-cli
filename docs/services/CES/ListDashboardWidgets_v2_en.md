# ListDashboardWidgets

This API is used to query graphs on a dashboard.

- Service: CES (CES)
- API Version: v2
- Request: `GET /v2/{{project_id}}/dashboards/{{dashboard_id}}/widgets`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --dashboard_id
    required    string    path    **Definition**
    Dashboard ID.
    **Constraints**
    N/A
    **Range**
    The value starts with **db** and is followed by 22 characters of letters, digits, or a combination of both. The total length is 24 characters.
    **Default Value**
    N/A
  --group_id
    optional    string    query    **Definition**
    ID of the group that the graph belongs to.
    **Constraints**
    N/A
    **Range**
    The value must start with **dg** and is followed by 22 characters of letters, digits, or a combination of both. The total length is 24 characters. The value can also be **default** (no grouping).
    **Default Value**
    N/A
```

## Examples

```bash
hcloud CES ListDashboardWidgets/v2 --cli-profile=profileName --project_id=value --dashboard_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  widgets.[N]
    array<string>    **Definition**
    Graph list.
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "create_time": 1111111111111,
    "location": {
      "height": 3,
      "left": 0,
      "top": 0,
      "width": 4
    },
    "metric_display_mode": "single",
    "metrics": [
      {
        "alias": [
          "cpuutilalias"
        ],
        "dimensions": {
          "filter_type": "specific_instances",
          "name": "instance_id",
          "values": [
            "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx"
          ]
        },
        "extra_info": {
          "custom_proc_name": "app.sh",
          "metric_prefix": "cpu",
          "metric_type": "type",
          "origin_metric_name": "cpu_util"
        },
        "metric_name": "cpu_util",
        "namespace": "SYS.ECS"
      }
    ],
    "properties": {
      "filter": "topN",
      "order": "desc",
      "topN": 100
    },
    "threshold": 0.7,
    "threshold_enabled": true,
    "title": "widget_title",
    "unit": "%",
    "view": "bar",
    "widget_id": "wg1234567890123456789012"
  }
]
```
### Error response example (HTTP 400)

```json
{
  "error_code": "ces.0001",
  "error_msg": "the request format is invalid",
  "request_id": "txnEntry-DESKTOP-4LPFH08.txnId-466541d0-f1a6-429b-b747-98d4991671c1.ts-1637909316688.c-95"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "ces.0001",
  "error_msg": "the request format is invalid",
  "request_id": "txnEntry-DESKTOP-4LPFH08.txnId-466541d0-f1a6-429b-b747-98d4991671c1.ts-1637909316688.c-95"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "ces.0001",
  "error_msg": "the request format is invalid",
  "request_id": "txnEntry-DESKTOP-4LPFH08.txnId-466541d0-f1a6-429b-b747-98d4991671c1.ts-1637909316688.c-95"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
