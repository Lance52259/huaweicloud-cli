# ShowBatchMetricData

Batch query monitoring data of a specific indicator within a specified period by a specific dimension.

call the sample for curl:
```
curl -v -H "Content-Type:application/json" -X POST "https://ip:port/v1.0/{projectId}/batch-query-metric-data"
```


- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `POST /V1.0/{{project_id}}/batch-query-metric-data`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --filter
    required    string    body    Indicates the data aggregation manner. The value can be max, min, average, sum, or variance.
  --from
    required    integer    body    Indicates the start time for querying data. The value is a UNIX timestamp in ms.
  --metrics.[N].dimensions.[N].name
    required    string    body    Indicates the alarm dimension name. The value can contain 0 to 256 characters. Only digits, uppercase letters, lowercase letters, underscores (_), hyphens (-), and Chinese characters are allowed.
  --metrics.[N].dimensions.[N].value
    required    string    body    Indicates the alarm dimension description. The value can contain 0 to 256 characters. Only digits, uppercase letters, lowercase letters, underscores (_), hyphens (-), and Chinese characters are allowed.
  --metrics.[N].metric_name
    required    string    body    Indicates the indicator name. The value must start with a letter, and can contain 1 to 64 characters. Only digits, uppercase letters, lowercase letters, and underscores (_) are allowed.
  --metrics.[N].namespace
    required    string    body    Indicates the indicator namespace. The value must start with a letter, and can contain 3 to 32 characters. Only digits, uppercase letters, lowercase letters, and underscores (_) are allowed.
  --period
    required    integer    body    Indicates the interval for querying monitoring data. Value 1 indicates that monitoring data is queried in real time. Value 300 indicates that monitoring data is queried every 5 minutes. Value 1200 indicates that monitoring data is queried every 20 minutes. Value 3600 indicates that monitoring data is queried every 1 hour. Value 14400 indicates that monitoring data is queried every 4 hours. Value 86400 indicates that monitoring data is queried every 1 day.
  --to
    required    integer    body    Indicates the end time for querying data. The value is a UNIX timestamp in ms. The start time must be earlier than the end time.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneOCHCS ShowBatchMetricData --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneOCHCS ShowBatchMetricData --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "filter": "value",
    "from": 1,
    "metrics": [
      {
        "dimensions": [
          {
            "name": "value",
            "value": "value"
          }
        ],
        "metric_name": "value",
        "namespace": "value"
      }
    ],
    "period": 1,
    "to": 1
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneOCHCS ShowBatchMetricData --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "metrics": [
    {
      "datapoints": [
        {
          "average": 0,
          "timestamp": 1484401920000
        },
        {
          "average": 1,
          "timestamp": 1484407920000
        }
      ],
      "dimensions": [
        {
          "name": "instance_id",
          "value": "33328f02-3814-422e-b688-bfdba93d4050"
        }
      ],
      "metric_name": "cpu_util",
      "namespace": "MINE.APP",
      "unit": "request/s"
    },
    {
      "datapoints": [
        {
          "average": 2.3,
          "timestamp": 1484401920000
        },
        {
          "average": 1.2,
          "timestamp": 1484407920000
        }
      ],
      "dimensions": [
        {
          "name": "instance_id",
          "value": "33328f02-3814-422e-b688-bfdba93d4051"
        }
      ],
      "metric_name": "cpu_util",
      "namespace": "MINE.APP",
      "unit": "request/s"
    }
  ]
}
```

## Common Error Codes

No built-in error code data for this service.
