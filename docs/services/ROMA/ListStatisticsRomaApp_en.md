# ListStatisticsRomaApp

This API is used to query the metrics of all or a specific application request within a measurement period.


- Service: ROMA (ROMA)
- API Version: v2
- Request: `GET /v2/{{project_id}}/apic/instances/{{instance_id}}/statistics/roma-app`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --consumer_app_id
    optional    string    query    Application ID.
     This parameter is mandatory when mode is set to APP.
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
  --mode
    optional    string    query    Query mode.
     * ALL: query in all applications under an instance. The master account permission is required.
     * APP: query in a specified integration application
     * INSTANCE (default value): query in an instance
    
     Note: When mode is set to APP or ALL, the interface response does not contain the cycle, api_id, group_id, roma_app_id, provider, register_time, and status fields. When cycle is set to Hour or Day, the interface response does not contain the req_time field.
  --roma_app_id
    optional    string    query    Integration application ID. This parameter is mandatory when mode is set to INSTANCE.
  --start_time
    optional    string    query    Start time, for example, 2020-06-18 10:00:01.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ROMA ListStatisticsRomaApp --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ROMA ListStatisticsRomaApp --skeleton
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
    "consumer_app_id": "value",
    "cycle": "value",
    "duration": "value",
    "end_time": "value",
    "mode": "value",
    "roma_app_id": "value",
    "start_time": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ROMA ListStatisticsRomaApp --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  code
    string    Response code.
  end_time
    integer    End time (UTC).
  list.[N]
    array<string>    List of KPIs in different periods in the integration application dimension.
  start_time
    integer    Timestamp (UTC) of the statistics start time.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "code": "APIG.0000",
  "end_time": 1599616186,
  "list": [
    {
      "avg_backend_latency": 0,
      "avg_inner_latency": 0,
      "avg_latency": 0,
      "current_minute": 1599552000,
      "input_throughput": 2990,
      "max_backend_latency": 0,
      "max_inner_latency": 0,
      "max_latency": 0,
      "output_throughput": 1695,
      "req_count": 5,
      "req_count2xx": 0,
      "req_count4xx": 0,
      "req_count5xx": 5,
      "req_count_error": 5,
      "req_time": ""
    }
  ],
  "start_time": 1599112186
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
