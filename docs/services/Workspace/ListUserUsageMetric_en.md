# ListUserUsageMetric

Queries user usage statistics.
Data within a maximum of 30 days can be queried.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/statistics/metrics/users`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --end_time
    required    string    query    Query end time (GMT).
  --start_time
    required    string    query    Query start time (GMT).
  --domain
    optional    string    query    Domain name.
  --enterprise_project_id
    optional    string    query    Enterprise project ID.
  --limit
    optional    integer    query    The value of **limit** ranges from 1 to 100 and defaults to **10**.
  --offset
    optional    integer    query    Query offset. The default value is **0**.
  --sort_field
    optional    string    query    Sorts desktops by metric.
    * `user_usage` - Sorts desktops by user usage duration.
  --sort_type
    optional    string    query    Direction of sorting by metric. This parameter must be used together with **sort_field**.
    * `DESC` - Returns data in descending order.
    * `ASC` - Returns data in ascending order.
  --usage_max_hours
    optional    integer    query    Maximum usage duration.
    If both **usage_min_hours** and **usage_max_hours** are specified, the value of **usage_max_hours** must be greater than or equal to that of **usage_min_hours**.
  --usage_min_hours
    optional    integer    query    Minimum usage duration.
  --username
    optional    string    query    Username (fuzzy match).
```

## Examples

1. Run `hcloud Workspace ListUserUsageMetric --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace ListUserUsageMetric --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "domain": "value",
    "end_time": "value",
    "enterprise_project_id": "value",
    "limit": 1,
    "offset": 1,
    "sort_field": "value",
    "sort_type": "value",
    "start_time": "value",
    "usage_max_hours": 1,
    "usage_min_hours": 1,
    "username": "value"
  }
}
```

```bash
hcloud Workspace ListUserUsageMetric --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Total number.
  items.[N].username
    string    Username.
  items.[N].enterprise_project_id
    string    Enterprise project ID.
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
      "username": "xxxx"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
