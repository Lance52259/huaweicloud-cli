# ListServerMetricData

Queries the monitoring data of a metric of a specified granularity in a specified time range.

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `GET /v1/{{project_id}}/app-servers/server-metric-data/{{server_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --server_id
    required    string    path    Unique ID of a server.
  --filter
    required    string    query    Data aggregation mode. The following aggregation modes are supported: - **average**: average value of metric data in an aggregation period; - **max**: maximum value of metric data in an aggregation period; - **min**: minimum value of metric data in an aggregation period; - **sum**: sum of metric data in an aggregation period; - **variance**: variance of metric data in an aggregation period
  --from
    required    string    query    Start time of the query. The time is a UNIX timestamp and the unit is ms.
  --metric_name
    required    string    query    Monitoring metric names: - Metric names of the **SYS.ECS** namespace. For details, see [Basic ECS Metrics](https://support.huaweicloud.com/intl/en-us/usermanual-ecs/ecs_03_1002.html).   - Metric names of the **AGT.ECS** namespace. For details, see [OS Metric: GPU](https://support.huaweicloud.com/intl/en-us/usermanual-ecs/ecs_03_1003.html#section11).
  --namespace
    required    string    query    Service namespace, for example, **SYS.ECS/AGT.ECS**. If the namespace is **AGT.ECS**, GPU monitoring metrics will be queried. - **SYS.ECS**: basic monitoring metrics of ECS - **AGT.ECS**: OS monitoring metrics (GPU metrics) of ECS
  --period
    required    integer    query    Monitoring data granularity.  Options: - **1**: real-time data - **300**: 5-minute granularity - **1200**: 20-minute granularity - **3600**: 1-hour granularity - **14400**: 4-hour granularity - **86400**: 1-day granularity
  --to
    required    string    query    End time of the query. The time is a UNIX timestamp and the unit is ms. The value of **from** must be earlier than that of **to**.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WorkspaceApp ListServerMetricData --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WorkspaceApp ListServerMetricData --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value",
    "server_id": "value"
  },
  "query": {
    "filter": "value",
    "from": "value",
    "metric_name": "value",
    "namespace": "value",
    "period": 1,
    "to": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud WorkspaceApp ListServerMetricData --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  server_metrics.[N].metric_name
    string    Metric name.
  server_metrics.[N].datapoints.[N].average
    number    Average value of metric data within a rollup period.
  server_metrics.[N].datapoints.[N].max
    number    Maximum value of metric data within a rollup period.
  server_metrics.[N].datapoints.[N].min
    number    Minimum value of metric data within a rollup period.
  server_metrics.[N].datapoints.[N].sum
    number    Sum of metric data within a rollup period.
  server_metrics.[N].datapoints.[N].variance
    number    Variance of metric data within a rollup period.
  server_metrics.[N].datapoints.[N].timestamp
    integer    Time when the metric is collected. It is a UNIX timestamp in millisecond.
  server_metrics.[N].datapoints.[N].unit
    string    Metric unit.
  server_metrics.[N].dimension_value
    string    Dimension value. This parameter is specified only when GPU monitoring information is queried.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "server_metrics": [
    {
      "datapoints": [
        {
          "average": 0.23,
          "timestamp": 1442341200000,
          "unit": "%"
        }
      ],
      "dimension_value": "2e84018fc8b4484b94e89aae212fe615",
      "metric_name": "gpu_usage_encoder"
    },
    {
      "datapoints": [
        {
          "average": 0.23,
          "timestamp": 1442341200000,
          "unit": "%"
        }
      ],
      "dimension_value": "7784018fc8b4484b94e89aae212fe455",
      "metric_name": "gpu_usage_encoder"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
