# ShowStreamMetrics

This API is used to query the monitoring data of a specified stream.

- Service: DIS (DIS)
- API Version: v2
- Request: `GET /v2/{{project_id}}/streams/{{stream_name}}/metrics`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --stream_name
    required    string    path    Stream name
  --end_time
    required    integer    query    Monitoring end time, which is a 10-digit timestamp
  --start_time
    required    integer    query    Monitoring start time, which is a 10-digit timestamp
  --label
    optional    string    query    Stream monitoring metric (Either **label** or **label_list** must be specified. If both **label_list** and **label** exist, **label_list** is used.)
    
    - **total_put_bytes_per_stream**: total input traffic (byte)
    - **total_get_bytes_per_stream**: total output traffic (byte)
    - **total_put_records_per_stream**: total input records
    - **total_get_records_per_stream**: total output records
    - **total_put_req_latency**: average processing time (milliseconds) of upload requests
    - **total_get_req_latency**: average processing time (milliseconds) of download requests
    - **total_put_req_suc_per_stream**: number of successful upload requests
    - **total_get_req_suc_per_stream**: number of successful download requests
    - **traffic_controll_put**: number of rejected upload requests due to flow control
    - **traffic_controll_get**: number of rejected download requests due to flow control
  --label_list
    optional    string    query    List of labels separated by commas (,) to query multiple labels in batches. (Either **label** or **label_list** must be specified. If both **label_list** and **label** exist, **label_list** is used.)
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DIS ShowStreamMetrics --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DIS ShowStreamMetrics --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value",
    "stream_name": "value"
  },
  "query": {
    "end_time": 1,
    "label": "value",
    "label_list": "value",
    "start_time": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DIS ShowStreamMetrics --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  metrics.dataPoints.[N].timestamp
    integer    Timestamp
  metrics.dataPoints.[N].value
    integer    Monitoring value corresponding to the timestamp
  metrics.label
    string    Monitoring metric
  metrics_list.[N].dataPoints.[N].timestamp
    integer    Timestamp
  metrics_list.[N].dataPoints.[N].value
    integer    Monitoring value corresponding to the timestamp
  metrics_list.[N].label
    string    Monitoring metric
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
