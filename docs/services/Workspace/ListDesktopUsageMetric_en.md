# ListDesktopUsageMetric

Queries desktop usage statistics.
The cloud service performs aggregation calculation at 02:00 every day to calculate the usage duration from 00:00:00 to 23:59:59 of the previous day, and aggregates data within the period range to the period boundary.
Cross-day records are calculated based on the statistical period.
Assume that you have logged in to the desktop multiple times in a day, for example, 09:00–12:00, 13:00–21:00, and 22:00–01:00 (next day).
The accumulated usage duration of the current day is aggregated to 23:59:59. The total usage duration is 3 hours (09:00–12:00) + 8 hours (13:00–21:00) + 2 hours (22:00–00:00).
Only aggregation calculation data in the last 180 days can be queried.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/statistics/metrics/desktops`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --end_time
    required    string    query    Query end time (GMT).
  --start_time
    required    string    query    Query start time (GMT)
    The cloud service performs aggregation calculation at 02:00 every day to calculate the usage duration from 00:00:00 to 23:59:59 of the previous day, and aggregates data within the period range to the period boundary.
    Cross-day records are calculated based on the statistical period.
    Assume that you have logged in to the desktop multiple times in a day, for example, 09:00–12:00, 13:00–21:00, and 22:00–01:00 (next day).
    The accumulated usage duration of the current day is aggregated to 23:59:59. The total usage duration is 3 hours (09:00–12:00) + 8 hours (13:00–21:00) + 2 hours (22:00–00:00).
    If the value of **from-to** is less than one period, the queried data may be empty.
  --enterprise_project_id
    optional    string    query    Enterprise project ID.
  --limit
    optional    integer    query    The value of **limit** ranges from 1 to 100 and defaults to **10**.
  --max_idle_days
    optional    integer    query    Maximum number of days when the desktop is idle.
    If both **min_idle_days** and **max_idle_days** are not empty, the value of **max_idle_days** must be greater than or equal to that of **min_idle_days**. Otherwise, no data can be queried.
  --min_idle_days
    optional    integer    query    Minimum number of days when the desktop is idle.
  --offset
    optional    integer    query    Query offset. The default value is **0**.
  --resource_id
    optional    string    query    Resource ID (exact match).
  --resource_name
    optional    string    query    Resource name (fuzzy match).
  --sort_field
    optional    string    query    Sorts desktops by metric.
    * `desktop_usage` - Sorts desktops by desktop usage duration.
    * `desktop_idle_duration` - Sorts desktops by idle period.
  --sort_type
    optional    string    query    Direction of sorting by metric. This parameter must be used together with **sort_field**.
    * `DESC` - Returns data in descending order.
    * `ASC` - Returns data in ascending order.
  --usage_max_hours
    optional    integer    query    Maximum usage duration (in hour). The value must be greater than or equal to **usage_min_hours**.
  --usage_min_hours
    optional    integer    query    Minimum usage duration (in hour).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace ListDesktopUsageMetric --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace ListDesktopUsageMetric --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "end_time": "value",
    "enterprise_project_id": "value",
    "limit": 1,
    "max_idle_days": 1,
    "min_idle_days": 1,
    "offset": 1,
    "resource_id": "value",
    "resource_name": "value",
    "sort_field": "value",
    "sort_type": "value",
    "start_time": "value",
    "usage_max_hours": 1,
    "usage_min_hours": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace ListDesktopUsageMetric --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Total number.
  items.[N].resource_id
    string    Desktop ID.
  items.[N].resource_pool_id
    string    Desktop pool ID. This parameter is available only for desktops in a desktop pool.
  items.[N].resource_pool_name
    string    Desktop pool name. This parameter is available only when there are desktops in the desktop pool.
  items.[N].resource_name
    string    Desktop name.
  items.[N].enterprise_project_id
    string    Enterprise project ID.
  items.[N].machine_sid
    string    VM SID.
  items.[N].latest_connect_username
    string    Last login user.
  items.[N].metric.[N].metric_name
    string    Metric name.
  items.[N].metric.[N].metric_value
    number    Metric value.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 0,
  "items": [
    {
      "metric": [
        {
          "metric_name": "desktop_state",
          "metric_value": 10
        }
      ],
      "resource_id": "xxx-xxx-xxx",
      "resource_name": "xxxx",
      "resource_pool_id": "xxx-xxx-xxx"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
