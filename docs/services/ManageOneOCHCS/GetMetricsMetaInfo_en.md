# GetMetricsMetaInfo

Query indicators corresponding to a namespace.

call the sample for curl:
```
curl -v -H "Content-Type:application/json" -X GET "https://ip:port/v1.0/{projectId}/metrics-console"
```
**Interface SLA:**

|SLA|Definition|
|-----|-----|
|Request success rate| ≥ 99.9%|
|Availability|Tier 1|
|Data consistency|Eventual consistency can be achieved. The duration of inconsistency is less than 1 minute.|
|Throughput|30 times/minute|
|TP50 request latency|3000 ms|
|TP99.9 request latency|8000 ms|


- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `GET /V1.0/{{project_id}}/metrics-console`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --dim.0
    required    string    query    Indicates the indicator dimension. This parameter needs to be set when the CES interface is called.
  --namespace
    required    string    query    Indicates the namespace, for example, SYS.ECS.
  --dim.1
    optional    string    query    Indicates the indicator dimension. The value format is instance_id,{instance_id value}. For example, to query the monitoring data of an ECS indicator, the value of this parameter is instance_id,i-12345. Currently, only one indicator dimension is supported.
  --dim.2
    optional    string    query    Indicates the indicator dimension. The value format is instance_id,{instance_id value}. For example, to query the monitoring data of an ECS indicator, the value of this parameter is instance_id,i-12345. Currently, only one indicator dimension is supported.
  --limit
    optional    string    query    Indicates the number of data records on each page. This parameter needs to be set when the CES interface is called.
  --order
    optional    string    query    Indicates the query sequence. Indicators are sorted by name. The options are asc (in ascending order) and desc (in descending order).
  --start
    optional    string    query    Indicates the start number of pagination query. This parameter needs to be set when the CES interface is called.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneOCHCS GetMetricsMetaInfo --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneOCHCS GetMetricsMetaInfo --skeleton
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
    "limit": "value",
    "namespace": "value",
    "order": "value",
    "start": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneOCHCS GetMetricsMetaInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "metrics": [
    {
      "dimensions": [
        {
          "name": "instance_id",
          "value": "9886ce95-a319-468d-9e0d-2a3aae4937da"
        }
      ],
      "metric_name": "cpu_util",
      "name_en_us": "CPU Usage",
      "name_zh_cn": "CPU usage",
      "namespace": "SYS.ECS",
      "unit": "%"
    },
    {
      "dimensions": [
        {
          "name": "instance_id",
          "value": "9886ce95-a319-468d-9e0d-2a3aae4937da"
        }
      ],
      "metric_name": "mem_util",
      "name_en_us": "Memory Usage",
      "name_zh_cn": "Memory usage",
      "namespace": "SYS.ECS",
      "unit": "%"
    }
  ]
}
```

## Common Error Codes

No built-in error code data for this service.
