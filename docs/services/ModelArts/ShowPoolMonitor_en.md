# ShowPoolMonitor

This API is used to obtain the real-time or historical monitoring information about a specified resource pool. This API is used when you need to obtain the monitoring data of a resource pool in real time, such as resource usage, performance status, or historical data. Before using this API, ensure that the resource pool exists and you have the administrator permissions. After the API is called, the system returns the monitoring information of the resource pool, including the resource usage, performance metrics, and historical trends. If the resource pool does not exist, the user does not have the permission to perform the operation, or the resource pool is unavailable, the API will return an error message.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `GET /v2/{{project_id}}/pools/{{pool_name}}/monitor`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --pool_name
    required    string    path    **Definition**: Resource pool ID. The value is obtained from the **metadata.name** field in the resource pool details.
    **Constraints**: N/A
    **Range*: The value can contain 36 to 63 characters. It must start with a lowercase letter and cannot end with a hyphen (-). Digits and hyphens (-) are allowed.
    **Default Value**: N/A
  --period
    optional    string    query    **Definition**: Time granularity for obtaining the monitored information of a resource pool, in seconds
    **Constraints**: N/A
    **Range**: The options are as follows:
    - **60**: The granularity is 1 minute, which is the default value.
    - **300**: The granularity is 5 minutes.
    - **900**: The granularity is 15 minutes.
    - **3600**: The granularity is 1 hour.
    **Default Value**: **60**
  --statistics
    optional    string    query    **Definition**: Statistical method of resource pool monitoring information at a specified time granularity
    **Constraints**: N/A
    **Range**: The options are as follows:
    - **maximum**: maximum value statistics (default setting)
    - **minimum**: minimum value statistics
    - **sum**: sum statistics
    - **average**: average value statistics
    - **sampleCount**: sampling statistics
    **Default Value**: **maximum**
  --time_range
    optional    string    query    **Definition**: Time range for obtaining the monitored information of a resource pool, in the format of **startTimeInMillis.endTimeInMillis.durationInMinutes**. Specifically, **startTimeInMillis** indicates start time (UTC) of the query, in milliseconds. If this parameter is set to **-1**, the server calculates the start time as follows: **endTimeInMillis** – **durationInMinutes** × 60 × 1000. **endTimeInMillis** indicates end time (UTC) of the query, in milliseconds. If this parameter is set to **-1**, the server calculates the end time as follows: **startTimeInMillis** + **durationInMinutes** × 60 × 1000. If the calculated end time is later than the current system time, the current system time is used. **durationInMinutes** indicates the query time span, in minutes. The value must be greater than **0**, and no greater than the result of "(**endTimeInMillis** – **startTimeInMillis**)/(60 × 1000) – 1". If both the start time and end time are set to **-1**, the system sets the end time to the current UTC time (in milliseconds) and calculates the start time as follows: **endTimeInMillis** – **durationInMinutes** × 60 × 1000. For example, **-1.-1.60** indicates the latest 60 minutes.
    **Constraints**: In a single request, the following condition must be met: **durationInMinutes** × 60/period ≤ 1,440
    **Range**: N/A
    **Default Value**: **-1.-1.60**
    
    Query time range. The default value is **-1.-1.60**. The format is **startTimeInMillis.endTimeInMillis.durationInMinutes**. Parameter description:
    - **startTimeInMillis**: Start time (UTC) of the query, in milliseconds. If this parameter is set to **-1**, the server calculates the start time as follows: **endTimeInMillis** – **durationInMinutes** × 60 × 1000.
    - **endTimeInMillis**: End time (UTC) of the query, in milliseconds. If this parameter is set to **-1**, the server calculates the end time as follows: **startTimeInMillis** + **durationInMinutes** × 60 × 1000. If the calculated end time is later than the current system time, the current system time is used.
    - **durationInMinutes**: time span, in minutes. The value must be greater than **0**, and no greater than the result of "(**endTimeInMillis** – **startTimeInMillis**)/(60 × 1000) – 1".
    If both the start time and end time are set to **-1**, the system sets the end time to the current UTC time (in milliseconds) and calculates the start time as follows: **endTimeInMillis** – **durationInMinutes** × 60 × 1000. For example, **-1.-1.60** indicates the latest 60 minutes. **Constraints**: In a single request, the following condition must be met: **durationInMinutes** × 60/period ≤ 1440
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ModelArts ShowPoolMonitor --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ModelArts ShowPoolMonitor --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "pool_name": "value",
    "project_id": "value"
  },
  "query": {
    "period": "value",
    "statistics": "value",
    "time_range": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ModelArts ShowPoolMonitor --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  metrics.[N].metric.dimensions.[N].name
    string    **Definition**: Metric dimension name.
    **Range**: metric name. Options:
    - **clusterId**: cluster ID
  metrics.[N].metric.dimensions.[N].value
    string    **Definition**: Metric dimension value.
    **Range**: N/A
  metrics.[N].metric.metricName
    string    **Definition**: Metric name.
    **Range**:
    - **cpuUsage**: CPU usage
    - **memUsedRate**: memory usage
    - **gpuUtil**: GPU usage
    - **gpuMemUsage**: used GPU memory
    - **npuUtil**: NPU usage
    - **npuMemUsage**: used NPU memory
    - **diskCapacity**: disk capacity
    - **diskAvailableCapacity**: available disk capacity
    - **diskUsedRate**: disk usage
  metrics.[N].metric.namespace
    string    **Definition**: Metric namespace.
    **Range**:
    - **PAAS.CONTAINER**: namespace of component, instance, process, and container metrics
    - **PAAS.NODE**: namespace of host, network, disk, and file system metrics
    - **PAAS.SLA**: namespace of SLA metrics
    - **PAAS.AGGR**: namespace of cluster metrics
    - **CUSTOMMETRICS**: default namespace of custom metrics
  metrics.[N].dataPoints.[N].timestamp
    integer    **Definition**: Metric data timestamp, in ms.
    **Range**: N/A
  metrics.[N].dataPoints.[N].unit
    string    **Definition**: Metric data unit.
    **Range**:
    - **Percent**: percentage
    - **Megabytes**: MB
  metrics.[N].dataPoints.[N].statistics.[N].statistic
    string    **Definition**: Statistical method of resource pool monitoring information at a specified time granularity.
    **Range**:
    - **maximum**: maximum value (default setting)
    - **minimum**: minimum value
    - **sum**: sum
    - **average**: average value
    - **sampleCount**: sampling statistics
  metrics.[N].dataPoints.[N].statistics.[N].value
    number    **Definition**: Metric value. The value **-1** indicates that no metric data is available.
    **Range**: N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "metrics": [
    {
      "dataPoints": [
        {
          "statistics": [
            {
              "statistic": "average",
              "value": 7.944
            }
          ],
          "timestamp": 1655193600000,
          "unit": "Percent"
        },
        {
          "statistics": [
            {
              "statistic": "average",
              "value": 7.88
            }
          ],
          "timestamp": 1655197200000,
          "unit": "Percent"
        }
      ],
      "metric": {
        "dimensions": [
          {
            "name": "clusterId",
            "value": "83df17f1-d74c-11ec-a070-0255ac1000c3"
          }
        ],
        "metricName": "cpuUsage",
        "namespace": "PAAS.AGGR"
      }
    },
    {
      "dataPoints": [
        {
          "statistics": [
            {
              "statistic": "average",
              "value": 13.83
            }
          ],
          "timestamp": 1655193600000,
          "unit": "Percent"
        },
        {
          "statistics": [
            {
              "statistic": "average",
              "value": 13.836
            }
          ],
          "timestamp": 1655197200000,
          "unit": "Percent"
        }
      ],
      "metric": {
        "dimensions": [
          {
            "name": "clusterId",
            "value": "83df17f1-d74c-11ec-a070-0255ac1000c3"
          }
        ],
        "metricName": "memUsedRate",
        "namespace": "PAAS.AGGR"
      }
    },
    {
      "dataPoints": [
        {
          "statistics": [
            {
              "statistic": "average",
              "value": -1
            }
          ],
          "timestamp": 1655193600000,
          "unit": "Percent"
        },
        {
          "statistics": [
            {
              "statistic": "average",
              "value": -1
            }
          ],
          "timestamp": 1655197200000,
          "unit": "Percent"
        }
      ],
      "metric": {
        "dimensions": [
          {
            "name": "clusterId",
            "value": "83df17f1-d74c-11ec-a070-0255ac1000c3"
          }
        ],
        "metricName": "gpuUtil",
        "namespace": "PAAS.AGGR"
      }
    },
    {
      "dataPoints": [
        {
          "statistics": [
            {
              "statistic": "average",
              "value": -1
            }
          ],
          "timestamp": 1655193600000,
          "unit": "Percent"
        },
        {
          "statistics": [
            {
              "statistic": "average",
              "value": -1
            }
          ],
          "timestamp": 1655197200000,
          "unit": "Percent"
        }
      ],
      "metric": {
        "dimensions": [
          {
            "name": "clusterId",
            "value": "83df17f1-d74c-11ec-a070-0255ac1000c3"
          }
        ],
        "metricName": "gpuMemUsage",
        "namespace": "PAAS.AGGR"
      }
    },
    {
      "dataPoints": [
        {
          "statistics": [
            {
              "statistic": "average",
              "value": -1
            }
          ],
          "timestamp": 1655193600000,
          "unit": ""
        },
        {
          "statistics": [
            {
              "statistic": "average",
              "value": -1
            }
          ],
          "timestamp": 1655197200000,
          "unit": ""
        }
      ],
      "metric": {
        "dimensions": [
          {
            "name": "clusterId",
            "value": "83df17f1-d74c-11ec-a070-0255ac1000c3"
          }
        ],
        "metricName": "npuUtil",
        "namespace": "PAAS.AGGR"
      }
    },
    {
      "dataPoints": [
        {
          "statistics": [
            {
              "statistic": "average",
              "value": -1
            }
          ],
          "timestamp": 1655193600000,
          "unit": ""
        },
        {
          "statistics": [
            {
              "statistic": "average",
              "value": -1
            }
          ],
          "timestamp": 1655197200000,
          "unit": ""
        }
      ],
      "metric": {
        "dimensions": [
          {
            "name": "clusterId",
            "value": "83df17f1-d74c-11ec-a070-0255ac1000c3"
          }
        ],
        "metricName": "npuMemUsage",
        "namespace": "PAAS.AGGR"
      }
    },
    {
      "dataPoints": [
        {
          "statistics": [
            {
              "statistic": "average",
              "value": 834383.4
            }
          ],
          "timestamp": 1655193600000,
          "unit": "Megabytes"
        },
        {
          "statistics": [
            {
              "statistic": "average",
              "value": 834379.2
            }
          ],
          "timestamp": 1655197200000,
          "unit": "Megabytes"
        }
      ],
      "metric": {
        "dimensions": [
          {
            "name": "clusterId",
            "value": "83df17f1-d74c-11ec-a070-0255ac1000c3"
          }
        ],
        "metricName": "diskAvailableCapacity",
        "namespace": "PAAS.AGGR"
      }
    },
    {
      "dataPoints": [
        {
          "statistics": [
            {
              "statistic": "average",
              "value": 1105920
            }
          ],
          "timestamp": 1655193600000,
          "unit": "Megabytes"
        },
        {
          "statistics": [
            {
              "statistic": "average",
              "value": 1105920
            }
          ],
          "timestamp": 1655197200000,
          "unit": "Megabytes"
        }
      ],
      "metric": {
        "dimensions": [
          {
            "name": "clusterId",
            "value": "83df17f1-d74c-11ec-a070-0255ac1000c3"
          }
        ],
        "metricName": "diskCapacity",
        "namespace": "PAAS.AGGR"
      }
    },
    {
      "dataPoints": [
        {
          "statistics": [
            {
              "statistic": "average",
              "value": 24.553
            }
          ],
          "timestamp": 1655193600000,
          "unit": "Percent"
        },
        {
          "statistics": [
            {
              "statistic": "average",
              "value": 24.553
            }
          ],
          "timestamp": 1655197200000,
          "unit": "Percent"
        }
      ],
      "metric": {
        "dimensions": [
          {
            "name": "clusterId",
            "value": "83df17f1-d74c-11ec-a070-0255ac1000c3"
          }
        ],
        "metricName": "diskUsedRate",
        "namespace": "PAAS.AGGR"
      }
    }
  ]
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "ModelArts.50015001",
  "error_msg": "pool not found"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
