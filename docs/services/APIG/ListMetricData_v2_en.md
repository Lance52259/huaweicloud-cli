# ListMetricData

This API is used to query the monitoring metric data at a specified granularity in a specified period of time.

- Service: APIG (APIG)
- API Version: v2
- Request: `GET /v2/{{project_id}}/apigw/instances/{{instance_id}}/metric-data`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Gateway ID, which can be obtained from the gateway information on the APIG console.
  --dim
    required    string    query    Metric dimension.
    - inbound_eip: Inbound public network bandwidth, which is supported only by gateways that support load balancing.
    - outbound_eip: Outbound public network bandwidth.
  --filter
    required    string    query    Data rollup mode.
    - average: Average value of the metric data in the rollup period.
    - max: Maximum value of the metric data in the rollup period.
    - min: Minimum value of the metric data in the rollup period.
    - sum: Sum of the metric data in the rollup period.
    - variance: Variance value of the metric data in the rollup period.
  --from
    required    string    query    Start time of the query. The time is a UNIX timestamp and the unit is ms.
  --metric_name
    required    string    query    Metric name.
    - upstream_bandwidth: Outbound bandwidth.
    - downstream_bandwidth: Inbound bandwidth.
    - upstream_bandwidth_usage: Outbound bandwidth usage.
    - downstream_bandwidth_usage: Inbound bandwidth usage.
    - up_stream: Outbound traffic.
    - down_stream: Inbound traffic.
  --period
    required    integer    query    Monitoring data granularity.
    - 1: Real-time data.
    - 300: 5 minutes.
    - 1200: 20 minutes.
    - 3600: 1 hour.
    - 14400: 4 hours.
    - 86400: 1 day.
  --to
    required    string    query    End time of the query. The time is a UNIX timestamp and the unit is ms. The value of parameter from must be earlier than that of parameter to.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud APIG ListMetricData/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud APIG ListMetricData/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "dim": "value",
    "filter": "value",
    "from": "value",
    "metric_name": "value",
    "period": 1,
    "to": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud APIG ListMetricData/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  datapoints.[N].average
    integer    Average value of metric data within a rollup period. This parameter is supported only when the value of filter in the request is average.
  datapoints.[N].max
    integer    Maximum value of metric data within a rollup period. This parameter is supported only when the value of filter in the request is max.
  datapoints.[N].min
    integer    Minimum value of metric data within a rollup period. This parameter is supported only when the value of filter in the request is min.
  datapoints.[N].sum
    integer    Sum of metric data within a rollup period. This parameter is supported only when the value of filter in the request is sum.
  datapoints.[N].timestamp
    integer    Time when the metric is collected. It is a UNIX timestamp in milliseconds.
  datapoints.[N].unit
    string    Metric unit.
  datapoints.[N].variance
    integer    Variance value of metric data within a rollup period. This parameter is supported only when the value of filter in the request is variance.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "datapoints": [
    {
      "average": 5,
      "timestamp": 1665304920000,
      "unit": "Byte"
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "APIG.2012",
  "error_msg": "Invalid parameter value,parameterName:api_id. Please refer to the support documentation"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "APIG.1002",
  "error_msg": "Incorrect token or token resolution failed"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "APIG.1005",
  "error_msg": "No permissions to request this method"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "APIG.3002",
  "error_msg": "API 39bce6d25a3f470e8cf7b2c97174f7d9 does not exist"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "APIG.9999",
  "error_msg": "System error"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
