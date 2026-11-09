# ListSeries

This API is used to query the time series objects that can be monitored in the system. You can specify a namespace, name, dimension, and resource ID (format: resType_resId). You can also specify the start position and the maximum number of returned records for a pagination query.

- Service: AOM (AOM)
- API Version: v2
- Request: `POST /v2/{{project_id}}/series`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    string    query    Maximum number of returned records. Value range: 1–1000. Default value: 1000.
  --offset
    optional    string    query    Start position of a pagination query. The value is a non-negative integer.
  --series.[N].namespace
    required    string    body    Namespace of time series objects.
    Value range: PAAS.CONTAINER, PAAS.NODE, PAAS.SLA, PAAS.AGGR, or CUSTOMMETRICS.
    PAAS.CONTAINER: namespace of application time series objects.
    PAAS.NODE: namespace of node time series objects.
    PAAS.SLA: namespace of SLA time series objects.
    PAAS.AGGR: namespace of cluster time series objects.
    CUSTOMMETRICS: namespace of custom time series objects.
  --series.[N].dimensions.[N].name
    optional    string    body    Dimension name.
  --series.[N].dimensions.[N].value
    optional    string    body    Dimension value.
  --series.[N].metric_name
    optional    string    body    Time series name. Length: 1 to 255 characters.
    Values:
    cpuUsage: CPU usage.
    cpuCoreUsed: used CPU cores.
    Custom time series names.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud AOM ListSeries/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AOM ListSeries/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "series": [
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
    ]
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": "value",
    "offset": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud AOM ListSeries/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  series.[N].namespace
    string    Namespace.
  series.[N].dimensions.[N].name
    string    Dimension name.
  series.[N].dimensions.[N].value
    string    Dimension value.
  series.[N].metric_name
    string    Time series name.
  series.[N].unit
    string    Time series unit.
  series.[N].dimension_value_hash
    string    Time series hash value.
  meta_data.count
    integer    Number of returned records.
  meta_data.offset
    integer    Start of the next page, which is used for pagination. null: No more data.
  meta_data.total
    integer    Total number of records.
  meta_data.nextToken
    integer    Offset.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "meta_data": {
    "count": 1,
    "nextToken": 0,
    "offset": null,
    "total": 1
  },
  "series": [
    {
      "dimension_value_hash": null,
      "dimensions": [
        {
          "name": "appName",
          "value": "appValue"
        }
      ],
      "metric_name": "cpuUsage",
      "namespace": "PAAS.CONTAINER",
      "unit": "Percent"
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "AOM.04007101",
  "error_msg": "Invalid namespace",
  "error_type": "BAD_REQUEST",
  "trace_id": ""
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
