# CreateMetricData

Receive performance data reported by a service or a third-party component.

  |SLA Item|Definition|
  |-----|-----|
  |Request Success Rate|≥99%|
  |Availability|Tier1|
  |Data Consistency|Eventually consistent, inconsistent duration <30 s|
  |Throughput|2000 times/second|
  |TP50 Request Delay|200 ms|
  |TP99.9 Request Delay|1000 ms|


- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `POST /V1.0/{{project_id}}/metric-data`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --[N].collect_time
    optional    integer    body    Indicates the time when performance data is reported.
  --[N].metric.dimensions.[N].name
    optional    string    body    Indicates the dimension name.
  --[N].metric.dimensions.[N].value
    optional    string    body    Indicates the dimension value.
  --[N].metric.metric_name
    optional    string    body    Indicates the monitoring indicator name.
  --[N].metric.namespace
    optional    string    body    Indicates the resource type name, for example, SYS.ECS or SYS.EVS.
  --[N].ttl
    optional    integer    body    Indicates the validity period of performance data.
  --[N].type
    optional    string    body    Indicates the performance data type.
  --[N].unit
    optional    string    body    Indicates the unit of performance data.
  --[N].value
    optional    number    body    Indicates the performance data value.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneOCHCS CreateMetricData --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneOCHCS CreateMetricData --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "collect_time": 1,
    "metric": {
      "dimensions": [
        {
          "name": "value",
          "value": "value"
        }
      ],
      "metric_name": "value",
      "namespace": "value"
    },
    "ttl": 1,
    "type": "value",
    "unit": "value",
    "value": 1
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneOCHCS CreateMetricData --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

No built-in error code data for this service.
