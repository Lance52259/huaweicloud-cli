# ShowKeyTrend

Query the change curve of a specified key over a selected time period for a GeminiDB Redis instance, supporting adaptive time granularity aggregation. The traffic dimension returns both inbound and outbound traffic trends. Only GeminiDB Redis engine is supported.

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/big-key-hot-key/key-trend`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language
  --instance_id
    required    string    path    Instance ID
  --end_at
    required    integer    query    End time (millisecond timestamp)
  --key
    required    string    query    Key name (URL encoding required)
  --start_at
    required    integer    query    Start time (millisecond timestamp)
  --stat_type
    optional    string    query    Statistics dimension. size/storage/qps/traffic, default size
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DAS ShowKeyTrend --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS ShowKeyTrend --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "end_at": 1,
    "key": "value",
    "start_at": 1,
    "stat_type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DAS ShowKeyTrend --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  success
    boolean    Whether the request is successful
  error_code
    string    Error code, empty when request succeeds
  error_msg
    string    Error description, empty when request succeeds
  data.name
    string    Key name
  data.stat_type
    string    Statistics dimension. size/storage/qps/traffic
  data.interval
    integer    Time granularity (milliseconds)
  data.trend_list.[N].timestamp
    integer    Time point (millisecond timestamp)
  data.trend_list.[N].size
    integer    Key size (returned for size/storage dimension)
  data.trend_list.[N].qps
    integer    QPS value (returned for qps dimension)
  data.trend_list.[N].traffic_in
    integer    Inbound traffic (returned for traffic dimension, bytes/sec)
  data.trend_list.[N].traffic_out
    integer    Outbound traffic (returned for traffic dimension, bytes/sec)
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "interval": 60000,
    "name": "user:info:list",
    "stat_type": "size",
    "trend_list": [
      {
        "size": 16384,
        "timestamp": 1726284772135
      },
      {
        "size": 16400,
        "timestamp": 1726284832135
      }
    ]
  },
  "error_code": null,
  "error_msg": null,
  "success": true
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
