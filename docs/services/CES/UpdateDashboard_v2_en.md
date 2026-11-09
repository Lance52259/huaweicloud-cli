# UpdateDashboard

This API is used to modify a dashboard.

- Service: CES (CES)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/dashboards/{{dashboard_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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
  --dashboard_name
    optional    string    body    **Definition**
    Custom dashboard name.
    **Constraints**
    N/A
    **Range**
    The value allows 1 to 128 characters and con contain only letters, digits, underscores (_), and hyphens (-).
    **Default Value**
    N/A
  --extend_info.display_time
    optional    integer    body    **Definition**
    Display time.
    **Constraints**
    N/A
    **Range**
    The value can be:
    - **0**: custom.
    - **5**: 5 minutes.
    - **15**: 15 minutes.
    - **30**: 30 minutes.
    - **60**: 1 hour.
    - **120**: 2 hours.
    - **180**: 3 hours.
    - **720**: 12 hours.
    - **1440**: 24 hours.
    - **10080**: seven days.
    - **43200**: 30 days.
    **Default Value**
    N/A
  --extend_info.enable_legend
    optional    boolean    body    **Definition**
    Whether to display the legend.
    **Constraints**
    N/A
    **Range**
    - **true**: displayed.
    - **false**: not displayed.
    **Default Value**
    N/A
  --extend_info.enable_screen_auto_play
    optional    boolean    body    **Definition**
    Whether the monitoring dashboard can be automatically switched.
    **Constraints**
    N/A
    **Range**
    - **true**: automatically switched.
    - **false**: not automatically switched.
    **Default Value**
    N/A
  --extend_info.filter
    optional    string    body    **Definition**
    Metric aggregation method.
    **Constraints**
    N/A
    **Range**
    The value can be:
    - **average**
    - **min**: minimum value.
    - **max**: maximum value.
    - **sum**
    **Default Value**
    N/A
  --extend_info.from
    optional    integer    body    **Definition**
    Start time.
    **Constraints**
    N/A
    **Range**
    The timestamp value range is [0,9999999999999].
    **Default Value**
    N/A
  --extend_info.full_screen_widget_num
    optional    integer    body    **Definition**
    Number of graphs displayed on the dashboard.
    **Constraints**
    The value must be consistent with an available one on the console.
    **Range**
    [0,65535]
    **Default Value**
    N/A
  --extend_info.period
    optional    string    body    **Definition**
    Metric aggregation period.
    **Constraints**
    N/A
    **Range**
    - **1**: original value.
    - **60**: 1 minute.
    - **300**: 5 minutes.
    - **1200**: 20 minutes.
    - **3600**: 1 hour.
    - **14400**: 4 hours.
    - **86400**: 1 day.
    **Default Value**
    N/A
  --extend_info.refresh_time
    optional    integer    body    **Definition**
    Update time.
    **Constraints**
    N/A
    **Range**
    The value can be:
    - **0**: no update.
    - **10**: 10 seconds.
    - **60**: 1 minute.
    - **300**: 5 minutes.
    - **1200**: 20 minutes.
    **Default Value**
    N/A
  --extend_info.screen_color
    optional    string    body    **Definition**
    Background color of the dashboard.
    **Constraints**
    N/A
    **Range**
    100 characters.
    **Default Value**
    N/A
  --extend_info.time_interval
    optional    integer    body    **Definition**
    Automatic switchover interval of the dashboard.
    **Constraints**
    N/A
    **Range**
    Enumeration values:
     - **10000**: 10 seconds.
     - **30000**: 30 seconds.
     - **60000**: 1 minute.
    **Default Value**
    N/A
  --extend_info.to
    optional    integer    body    **Definition**
    End time.
    **Constraints**
    N/A
    **Range**
    The timestamp value range is [0,9999999999999].
    **Default Value**
    N/A
  --is_favorite
    optional    boolean    body    **Definition**
    Whether the dashboard is added to favorites.
    **Constraints**
    N/A
    **Range**
    - **true**: added to favorites.
    - **false**: not added to favorites.
    **Default Value**
    N/A
  --row_widget_num
    optional    integer    body    **Definition**
    How graphs are displayed.
    **Constraints**
    N/A
    **Range**
    - **0**: custom coordinates.
    - **1**: one graph per row.
    - **2**: two graphs per row.
    - **3**: three graphs per row.
    - **4**: four graphs per row.
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CES UpdateDashboard/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CES UpdateDashboard/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "dashboard_name": "Huawei Cloud full-screen monitoring dashboard.",
    "extend_info": {
      "display_time": 0,
      "enable_legend": true,
      "enable_screen_auto_play": true,
      "filter": "average",
      "from": 0,
      "full_screen_widget_num": 0,
      "period": "1",
      "refresh_time": 0,
      "screen_color": "string",
      "time_interval": 10000,
      "to": 0
    },
    "is_favorite": true,
    "row_widget_num": 3
  },
  "path": {
    "dashboard_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CES UpdateDashboard/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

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
