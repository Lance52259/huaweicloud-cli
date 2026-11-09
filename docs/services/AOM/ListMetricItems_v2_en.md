# ListMetricItems

This API is used to query the metrics that can be monitored in the system. You can query specific metrics by specifying a namespace, metric name, dimension, and resource ID (format: resType_resId). You can also specify the start position and the maximum number of returned records for a pagination query.

- Service: AOM (AOM)
- API Version: v2
- Request: `POST /v1/{{project_id}}/ams/metrics`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    string    query    Maximum number of returned records. Value range: 1–1000. Default value: 1000.
  --start
    optional    string    query    Start position of a pagination query. The value is a non-negative integer.
  --type
    optional    string    query    Metric query mode.
  --inventoryId
    optional    string    body    Resource ID, which must be in the format of resType_resId. Enumerated values of resType: host, application, instance, container, process, network, storage, and volume.When type (a URI parameter) is inventory, this parameter instead of metricItems is used for associated metric queries.
  --metricItems.[N].dimensions.[N].name
    optional    string    body    Dimension name.
  --metricItems.[N].dimensions.[N].value
    optional    string    body    Dimension value.
  --metricItems.[N].metricName
    optional    string    body    Metric name. Length: 1 to 255 characters.
    Value range: cpuUsage, cpuCoreUsed, and other basic metrics provided by AOM.
    cpuUsage: CPU usage.
    cpuCoreUsed: used CPU cores.
    Custom metrics.
  --metricItems.[N].namespace
    optional    string    body    Metric namespace.
    Values:
    PAAS.CONTAINER: namespace of component, instance, process, and container metrics.
    PAAS.NODE: namespace of host, network, disk, and file system metrics.
    PAAS.SLA: namespace of SLA metrics.
    PAAS.AGGR: namespace of cluster metrics.
    CUSTOMMETRICS: default namespace of custom metrics.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud AOM ListMetricItems/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AOM ListMetricItems/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "inventoryId": "string",
    "metricItems": [
      {
        "dimensions": [
          {
            "name": "string",
            "value": "string"
          }
        ],
        "metricName": "string",
        "namespace": "PAAS.CONTAINER"
      }
    ]
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": "value",
    "start": "value",
    "type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud AOM ListMetricItems/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  metaData.count
    integer    Number of returned records.
  metaData.offset
    integer    Start of the next page, which is used for pagination. null: No more data.
  metaData.total
    integer    Total number of records.
  metaData.nextToken
    integer    Offset.
  metrics.[N].dimensions.[N].name
    string    Dimension name.
  metrics.[N].dimensions.[N].value
    string    Dimension value.
  metrics.[N].dimensionvaluehash
    string    Metric hash value.
  metrics.[N].metricName
    string    Metric name.
  metrics.[N].namespace
    string    Namespace.
  metrics.[N].unit
    string    Metric unit.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "errorCode": "SVCSTG_AMS_2000000",
  "errorMessage": "success",
  "metaData": {
    "count": 1,
    "nextToken": null,
    "offset": 1,
    "total": 1
  },
  "metrics": [
    {
      "dimensions": [
        {
          "name": "appName",
          "value": "aomApp"
        }
      ],
      "metricName": "aom_process_cpu_usage",
      "namespace": "PAAS.CONTAINER",
      "unit": "Percent"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
