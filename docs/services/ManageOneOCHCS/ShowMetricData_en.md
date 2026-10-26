# ShowMetricData

Query monitoring data of a specific indicator within a specified period by a specific dimension.

call the sample for curl:
```
curl -v -H "Content-Type:application/json" -X GET "https://ip:port/v1.0/{projectId}/metric-data"
```


- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `GET /V1.0/{{project_id}}/metric-data`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --dim.0
    required    string    query    Indicates the indicator dimension. The value format is instance_id,{instance_id value}. For example, to query the monitoring data of an ECS indicator, the value of this parameter is instance_id,i-12345. Currently, only one indicator dimension is supported.
  --filter
    required    string    query    Indicates the data aggregation manner. The value can be max, min, average, sum, or variance.
  --from
    required    integer    query    Indicates the start time for querying data. The value is a UNIX timestamp in ms.
  --metric_name
    required    string    query    Indicates the indicator name.
  --namespace
    required    string    query    Indicates the namespace, for example, SYS.ECS.
  --period
    required    integer    query    Indicates the interval for querying monitoring data. Value 1 indicates that monitoring data is queried in real time. Value 300 indicates that monitoring data is queried every 5 minutes. Value 1200 indicates that monitoring data is queried every 20 minutes. Value 3600 indicates that monitoring data is queried every 1 hour. Value 14400 indicates that monitoring data is queried every 4 hours. Value 86400 indicates that monitoring data is queried every 1 day.
  --to
    required    integer    query    Indicates the end time for querying data. The value is a UNIX timestamp in ms. The start time must be earlier than the end time.
  --dim.1
    optional    string    query    Indicates the indicator dimension. The value format is instance_id,{instance_id value}. For example, to query the monitoring data of an ECS indicator, the value of this parameter is instance_id,i-12345. Currently, only one indicator dimension is supported.
  --dim.2
    optional    string    query    Indicates the indicator dimension. The value format is instance_id,{instance_id value}. For example, to query the monitoring data of an ECS indicator, the value of this parameter is instance_id,i-12345. Currently, only one indicator dimension is supported.
  --sequenceType
    optional    string    query    sequence type
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneOCHCS ShowMetricData --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneOCHCS ShowMetricData --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "dim.0": "value",
    "dim.1": "value",
    "dim.2": "value",
    "filter": "value",
    "from": 1,
    "metric_name": "value",
    "namespace": "value",
    "period": 1,
    "sequenceType": "value",
    "to": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneOCHCS ShowMetricData --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "datapoints": [
    {
      "average": 0,
      "timestamp": 1450231200000,
      "unit": "%"
    }
  ],
  "metric_name": "cpu_util"
}
```

## Common Error Codes

No built-in error code data for this service.
