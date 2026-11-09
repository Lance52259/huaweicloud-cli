# ListStatisticsConsumerAppForSplitRomaApps

This API is used to query the metric statistics of different APIs requested by an application in the measurement period based on the transferred current time and query dimension type.


- Service: ROMA (ROMA)
- API Version: v2
- Request: `GET /v2/{{project_id}}/apic/instances/{{instance_id}}/statistics/apps/{{consumer_app_id}}/roma-apps`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --consumer_app_id
    required    string    path    Application ID.
  --instance_id
    required    string    path    Instance ID.
  --roma_app_ids
    required    string    query    Integration application ID of the string type. A maximum of five integration applications can be queried at a time. Use commas (,) to separate multiple integration application IDs.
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
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ROMA ListStatisticsConsumerAppForSplitRomaApps --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ROMA ListStatisticsConsumerAppForSplitRomaApps --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "consumer_app_id": "value",
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "cycle": "value",
    "duration": "value",
    "end_time": "value",
    "roma_app_ids": "value",
    "start_time": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ROMA ListStatisticsConsumerAppForSplitRomaApps --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  code
    string    Response code.
  end_time
    integer    End time (UTC).
  roma_apps.[N].list.[N]
    array<string>    List of KPIs in different periods in an integration application.
  roma_apps.[N].roma_app_id
    string    Integration application ID.
  roma_apps.[N].roma_app_name
    string    Integration application name.
  start_time
    integer    Timestamp (UTC) of the statistics start time.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "code": "APIG.0000",
  "end_time": 1599616511,
  "roma_apps": [
    {
      "list": [
        {
          "avg_backend_latency": 0,
          "avg_inner_latency": 0,
          "avg_latency": 0,
          "current_minute": 0,
          "input_throughput": 0,
          "max_backend_latency": 0,
          "max_inner_latency": 0,
          "max_latency": 0,
          "output_throughput": 0,
          "req_count": 0,
          "req_count2xx": 0,
          "req_count4xx": 0,
          "req_count5xx": 0,
          "req_count_error": 0
        }
      ],
      "roma_app_id": "1a7b421c-6103-4fcb-a0d7-3e322e863cb0",
      "roma_app_name": "ycs-product"
    }
  ],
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
