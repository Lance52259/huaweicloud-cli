# AddMetricData

This API is used to add one or more monitoring data records to a server.

- Service: AOM (AOM)
- API Version: v2
- Request: `POST /v1/{{project_id}}/ams/report/metricdata`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --[N].collect_time
    optional    integer    body    Data collection time (UNIX timestamp, in ms), which ranges from the last 24 hours to the next 0.5 hour. The following requirement needs to be met:
    Current UTC time – Data collection time ≤ 24 hours, or Data collection time – Current UTC time ≤ 30 minutes
    If the data reporting time is earlier than 08:00 of the current day, only the data generated after 08:00 of the current day is displayed on the metric monitoring page.
  --[N].metric.dimensions.[N].name
    optional    string    body    Dimension name.
  --[N].metric.dimensions.[N].value
    optional    string    body    Dimension value.
  --[N].metric.namespace
    optional    string    body    Metric namespace. It cannot contain colons (:). It must be in the format of "service.item". The value must contain 3 to 32 characters starting with a letter. Only letters, digits, and underscores (_) are allowed. In addition, "service" cannot be "PAAS".
  --[N].values.[N].metric_name
    optional    string    body    Metric name. Length: 1 to 255 characters.
  --[N].values.[N].type
    optional    string    body    Data type. Values: int and float.
  --[N].values.[N].unit
    optional    string    body    Data unit. Length: up to 32 characters.
  --[N].values.[N].value
    optional    number    body    Metric value, which must be of a valid numeric type.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud AOM AddMetricData/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AOM AddMetricData/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "collect_time": 0,
    "metric": {
      "dimensions": [
        {
          "name": "string",
          "value": "string"
        }
      ],
      "namespace": "string"
    },
    "values": [
      {
        "metric_name": "string",
        "type": "int",
        "unit": "string",
        "value": 0
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud AOM AddMetricData/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  errorCode
    string    Response code.
  errorMessage
    string    Response message.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "errorCode": "SVCSTG_AMS_2000000",
  "errorMessage": "success"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
