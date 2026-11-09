# ShowMetricsData

This API is used to query monitoring data of metrics within a specified period. You can specify a dimension or period to query.

- Service: AOM (AOM)
- API Version: v2
- Request: `POST /v1/{{project_id}}/ams/metricdata`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --fillValue
    optional    string    query    Value filled for breakpoints in monitoring data. Default value: –1.
    –1: Breakpoints are filled with –1.
    0: Breakpoints are filled with 0.
    null: Breakpoints are filled with null.
    average: Breakpoints are filled with the average value of the adjacent valid data. If there is no valid data, breakpoints are filled with null.
  --metrics.[N].dimensions.[N].name
    required    string    body    Dimension name.
  --metrics.[N].dimensions.[N].value
    required    string    body    Dimension value.
  --metrics.[N].metricName
    required    string    body    Metric name. Length: 1 to 255 characters.
    Value range: cpuUsage, cpuCoreUsed, and other basic metrics provided by AOM.
    cpuUsage: CPU usage.
    cpuCoreUsed: used CPU cores.
    Custom metrics.
  --metrics.[N].namespace
    required    string    body    Metric namespace.
    Values:
    PAAS.CONTAINER: namespace of component, instance, process, and container metrics.
    PAAS.NODE: namespace of host, network, disk, and file system metrics.
    PAAS.SLA: namespace of SLA metrics.
    PAAS.AGGR: namespace of cluster metrics.
    CUSTOMMETRICS: default namespace of custom metrics.
  --period
    required    integer    body    Granularity for monitoring data, which is an enumerated value. 
    Values:
    60: The data monitoring granularity is 1 minute.
    300: The data monitoring granularity is 5 minutes.
    900: The data monitoring granularity is 15 minutes.
    3600: The data monitoring granularity is 1 hour.
  --statistics.[N]
    required    array<string>    body    Statistic.
    Values:
    maximum, minimum, sum, average, and sampleCount.
  --timerange
    required    string    body    Time range specified to query data of the last N minutes when the client time is inconsistent with the server time. It can also be used to accurately query the data of a specified period.
    
    
    Example:
    
    
    - -1.-1.60: indicates that the data of the latest 60 minutes is queried. This query is based on the server time regardless of the current client time.
    
    
    - 1650852000000.1650852300000.5: indicates the five minutes from 10:00:00 to 10:05:00 on April 25, 2022 GMT+08:00.
    
    
    Format:
    
    
    startTimeInMillis.endTimeInMillis.durationInMinutes
    
    
    Parameter description:
    
    
    - startTimeInMillis: Start time of the query, in milliseconds. If this parameter is set to -1, the server calculates the start time as follows: endTimeInMillis – durationInMinutes x 60 x 1000. For example, -1.1650852300000.5 is equivalent to 1650852000000.1650852300000.5.
    
    
    - endTimeInMillis: End time of the query, in milliseconds. If this parameter is set to -1, the server calculates the end time as follows: startTimeInMillis + durationInMinutes x 60 x 1000. If the calculated end time is later than the current system time, the current system time is used. For example, 1650852000000.-1.5 is equivalent to 1650852000000.1650852300000.5.
    
    
    
    - durationInMinutes: Time span, in minutes. The value must be greater than 0 and greater than or equal to the result of "(endTimeInMillis – startTimeInMillis)/(60 x 1000) – 1". If both the start time and end time are set to -1, the system sets the end time to the current UTC time (in milliseconds) and calculates the start time as follows: endTimeInMillis – durationInMinutes x 60 x 1000. For example, -1.-1.60 indicates the latest 60 minutes.
    
    
    Constraint:
    
    
    In a single request, the following condition must be met: durationInMinutes x 60/period ≤ 1440
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud AOM ShowMetricsData/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AOM ShowMetricsData/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "metrics": [
      {
        "dimensions": [
          {
            "name": "string",
            "value": "string"
          }
        ],
        "metricName": "string",
        "namespace": "string"
      }
    ],
    "period": 0,
    "statistics": [
      {}
    ],
    "timerange": "string"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "fillValue": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud AOM ShowMetricsData/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  errorCode
    string    Response code.
  errorMessage
    string    Response message.
  metrics.[N].dataPoints.[N].statistics.[N].statistic
    string    Statistic.
  metrics.[N].dataPoints.[N].statistics.[N].value
    number    Statistical result.
  metrics.[N].dataPoints.[N].timestamp
    integer    Timestamp.
  metrics.[N].dataPoints.[N].unit
    string    Time series unit.
  metrics.[N].metric.dimensions.[N].name
    string    Dimension name.
  metrics.[N].metric.dimensions.[N].value
    string    Dimension value.
  metrics.[N].metric.metricName
    string    Metric name. Length: 1 to 255 characters.
    Value range: cpuUsage, cpuCoreUsed, and other basic metrics provided by AOM.
    cpuUsage: CPU usage.
    cpuCoreUsed: used CPU cores.
    Custom metrics.
  metrics.[N].metric.namespace
    string    Metric namespace.
    Values:
    PAAS.CONTAINER: namespace of component, instance, process, and container metrics.
    PAAS.NODE: namespace of host, network, disk, and file system metrics.
    PAAS.SLA: namespace of SLA metrics.
    PAAS.AGGR: namespace of cluster metrics.
    CUSTOMMETRICS: default namespace of custom metrics.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "errorCode": "SVCSTG_AMS_2000000",
  "errorMessage": "success",
  "metrics": [
    {
      "dataPoints": [
        {
          "statistics": [
            {
              "statistic": "maximum",
              "value": "23"
            }
          ],
          "timestamp": "1467892800000",
          "unit": "Percent"
        }
      ],
      "metric": {
        "dimensions": [
          {
            "name": "appName",
            "value": "aomApp"
          }
        ],
        "metricName": "cpuUsage",
        "namespace": "PAAS.CONTAINER"
      }
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
