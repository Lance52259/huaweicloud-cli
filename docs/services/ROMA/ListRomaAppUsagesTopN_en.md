# ListRomaAppUsagesTopN

This API is used to query the top N metrics of all integration applications within a measurement period. The master account permission is required.


- Service: ROMA (ROMA)
- API Version: v2
- Request: `GET /v2/{{project_id}}/apic/instances/{{instance_id}}/statistics/roma-app-usages`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --cycle
    optional    string    query    Measurement period.
     * minute: minute
     * hour: hour
     * day: day
  --duration
    optional    string    query    Statistics duration format: Integer + Unit (m or h). m: minute; h: hour. The combination of hour and minute is supported. For example, 1h or 2h45m.
     * If start_time and end_time are given, [start_time, end_time] is queried.
     * If start_time does not exist, end_time and duration exist and are valid, the query range is [end_time - duration, end_time].
     * If neither start_time nor end_time exists, duration exists and is valid, and end_time is set to now, the query range is [end_time - duration, end_time].
     * If start_time, end_time, nor duration exists, the error message "missing time range parameters" is displayed.
  --end_time
    optional    string    query    End time, for example, 2020-06-18 23:00:00.
  --start_time
    optional    string    query    Start time, for example, 2020-06-18 10:00:01.
  --top_roma_app_num
    optional    integer    query    The top integration applications.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ROMA ListRomaAppUsagesTopN --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ROMA ListRomaAppUsagesTopN --skeleton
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
    "cycle": "value",
    "duration": "value",
    "end_time": "value",
    "start_time": "value",
    "top_roma_app_num": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ROMA ListRomaAppUsagesTopN --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  app_avg_backend_latency.[N].app_id
    string    Application ID.
  app_avg_backend_latency.[N].app_name
    string    Application name.
  app_avg_backend_latency.[N].avg_backend_latency
    number    Average backend latency.
  app_avg_latency.[N].app_id
    string    Application ID.
  app_avg_latency.[N].app_name
    string    Application name.
  app_avg_latency.[N].avg_latency
    number    Average latency.
  app_input_throughput.[N].app_id
    string    Application ID.
  app_input_throughput.[N].app_name
    string    Application name.
  app_input_throughput.[N].input_throughput
    integer    Total uplink throughput.
  app_output_throughput.[N].app_id
    string    Application ID.
  app_output_throughput.[N].app_name
    string    Application name.
  app_output_throughput.[N].output_throughput
    integer    Total downlink throughput.
  app_req_count.[N].app_id
    string    Application ID.
  app_req_count.[N].app_name
    string    Application name.
  app_req_count.[N].req_count
    integer    Total number of requests.
  app_req_count_error.[N].app_id
    string    Application ID.
  app_req_count_error.[N].app_name
    string    Application name.
  app_req_count_error.[N].req_count_error
    integer    Number of request errors.
  code
    string    Response code.
  end_time
    integer    End time (UTC).
  start_time
    integer    Timestamp (UTC) of the statistics start time.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "app_avg_backend_latency": [
    {
      "app_id": "1a7b421c-6103-4fcb-a0d7-3e322e863cb0",
      "app_name": "ycs-product",
      "avg_backend_latency": 0
    }
  ],
  "app_avg_latency": [
    {
      "app_id": "1a7b421c-6103-4fcb-a0d7-3e322e863cb0",
      "app_name": "ycs-product",
      "avg_latency": 0
    }
  ],
  "app_input_throughput": [
    {
      "app_id": "1a7b421c-6103-4fcb-a0d7-3e322e863cb0",
      "app_name": "ycs-product",
      "input_throughput": 2990
    }
  ],
  "app_output_throughput": [
    {
      "app_id": "1a7b421c-6103-4fcb-a0d7-3e322e863cb0",
      "app_name": "ycs-product",
      "output_throughput": 1695
    }
  ],
  "app_req_count": [
    {
      "app_id": "1a7b421c-6103-4fcb-a0d7-3e322e863cb0",
      "app_name": "ycs-product",
      "req_count": 5
    }
  ],
  "app_req_count_error": [
    {
      "app_id": "1a7b421c-6103-4fcb-a0d7-3e322e863cb0",
      "app_name": "ycs-product",
      "req_count": 5
    }
  ],
  "code": "APIG.0000",
  "end_time": 1599616511,
  "start_time": 1599508511
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "APIG.2012",
  "error_msg": "Invalid parameter value,parameterName:api_id. Please refer to the support documentation"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "APIG.1002",
  "error_msg": "Incorrect token or token resolution failed"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "APIG.1005",
  "error_msg": "No permissions to request this method"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "APIG.3002",
  "error_msg": "API 39bce6d25a3f470e8cf7b2c97174f7d9 does not exist"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "APIG.9999",
  "error_msg": "System error"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
