# ListSample

This API is used to query time series data within a specified period. You can specify a dimension or period to query.

- Service: AOM (AOM)
- API Version: v2
- Request: `POST /v2/{{project_id}}/samples`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --fill_value
    optional    string    query    Value filled for breakpoints in time series data. Default value: –1.
    –1: Breakpoints are filled with –1.
    0: Breakpoints are filled with 0.
    null: Breakpoints are filled with null.
    average: Breakpoints are filled with the average value of the adjacent valid data. If there is no valid data, breakpoints are filled with null.
  --period
    required    integer    body    Granularity for monitoring data, which is an enumerated value.
    Values:
    60: The data monitoring granularity is 1 minute.
    300: The data monitoring granularity is 5 minutes.
    900: The data monitoring granularity is 15 minutes.
    3600: The data monitoring granularity is 1 hour.
  --samples.[N].metric_name
    required    string    body    Time series name. Length: 1 to 255 characters.
    Values:
    cpuUsage: CPU usage.
    cpuCoreUsed: used CPU cores.
    Custom time series names.
  --samples.[N].namespace
    required    string    body    Namespace of time series objects.
    Value range: PAAS.CONTAINER, PAAS.NODE, PAAS.SLA, PAAS.AGGR, or CUSTOMMETRICS.
    PAAS.CONTAINER: namespace of application time series objects.
    PAAS.NODE: namespace of node time series objects.
    PAAS.SLA: namespace of SLA time series objects.
    PAAS.AGGR: namespace of cluster time series objects.
    CUSTOMMETRICS: namespace of custom time series objects.
  --statistics.[N]
    required    array<string>    body    Statistic.
    Values:
    maximum, minimum, sum, average, and sampleCount.
  --time_range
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
  --samples.[N].dimensions.[N].name
    optional    string    body    Dimension name.
  --samples.[N].dimensions.[N].value
    optional    string    body    Dimension value.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud AOM ListSample/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AOM ListSample/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "period": 0,
    "samples": [
      {
        "dimensions": [
          {
            "name": "string",
            "value": "string"
          }
        ],
        "metric_name": "string",
        "namespace": "string"
      }
    ],
    "statistics": [
      {}
    ],
    "time_range": "string"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "fill_value": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud AOM ListSample/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  samples.[N].sample.namespace
    string    Namespace of time series objects.
    Value range: PAAS.CONTAINER, PAAS.NODE, PAAS.SLA, PAAS.AGGR, or CUSTOMMETRICS.
    PAAS.CONTAINER: namespace of application time series objects.
    PAAS.NODE: namespace of node time series objects.
    PAAS.SLA: namespace of SLA time series objects.
    PAAS.AGGR: namespace of cluster time series objects.
    CUSTOMMETRICS: namespace of custom time series objects.
  samples.[N].sample.dimensions.[N].name
    string    Dimension name.
  samples.[N].sample.dimensions.[N].value
    string    Dimension value.
  samples.[N].sample.metric_name
    string    Time series name. Length: 1 to 255 characters.
    Values:
    cpuUsage: CPU usage.
    cpuCoreUsed: used CPU cores.
    Custom time series names.
  samples.[N].data_points.[N].statistics.[N].statistic
    string    Statistic.
  samples.[N].data_points.[N].statistics.[N].value
    number    Statistical result.
  samples.[N].data_points.[N].timestamp
    integer    Timestamp.
  samples.[N].data_points.[N].unit
    string    Time series unit.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "samples": [
    {
      "data_points": [
        {
          "statistics": [
            {
              "statistic": "sum",
              "value": "23"
            }
          ],
          "timestamp": 1694673300000,
          "unit": "Percent"
        }
      ],
      "sample": {
        "dimensions": [
          {
            "name": "appName",
            "value": "aomApp"
          }
        ],
        "metric_name": "aom_process_cpu_usage",
        "namespace": "PAAS.CONTAINER"
      }
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "AOM.04008105",
  "error_msg": "Query metric data samples is invalid",
  "error_type": "BAD_REQUEST",
  "trace_id": ""
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
