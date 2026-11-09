# ListLatelyGroupStatisticsV2

This API is used to query the total number of times all APIs in an API group are called based on the API group ID. The query is based on 1 minute. If the time range is within one hour, the server returns the number of API calls made every minute.

> For security purposes, clear your operation records, including but not limited to records in the ~/.bash_history and /var/log/messages directories (if any), after running the curl command on the server to query information.

- Service: APIG (APIG)
- API Version: v2
- Request: `GET /v2/{{project_id}}/apigw/instances/{{instance_id}}/statistics/group/latest`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Gateway ID, which can be obtained from the gateway information on the APIG console.
  --group_id
    required    string    query    API group ID.
```

## Examples

```bash
hcloud APIG ListLatelyGroupStatisticsV2/v2 --cli-profile=profileName --project_id=value --instance_id=value --group_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  code
    string    Response code.
  end_time
    integer    Timestamp (UTC) of the end time.
  list.[N]
    array<string>    Statistic data.
  msg
    string    Response message.
  start_time
    integer    Timestamp (UTC) of the start time.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "code": "APIG.0000",
  "end_time": 1595578080,
  "list": [
    {
      "avg_latency": 4.14,
      "current_minute": 1595576640,
      "group_id": "d0fc4e40b7d1492cba802f667c7c7226",
      "input_throughput": 1071,
      "max_latency": 14,
      "output_throughput": 3790,
      "provider": "73d69ae0cfcf460190522d06b60f05ad",
      "register_time": "2020-07-24 15:44:56",
      "req_count": 7,
      "req_count2xx": 0,
      "req_count4xx": 6,
      "req_count5xx": 1,
      "req_count_error": 7,
      "req_time": "2020-07-24 15:44:00"
    },
    {
      "avg_latency": 3.67,
      "current_minute": 1595577900,
      "group_id": "d0fc4e40b7d1492cba802f667c7c7226",
      "input_throughput": 915,
      "max_latency": 6,
      "output_throughput": 2763,
      "provider": "73d69ae0cfcf460190522d06b60f05ad",
      "register_time": "2020-07-24 16:05:12",
      "req_count": 6,
      "req_count2xx": 3,
      "req_count4xx": 0,
      "req_count5xx": 3,
      "req_count_error": 3,
      "req_time": "2020-07-24 16:05:00"
    }
  ],
  "start_time": 1595574540
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "APIG.2012",
  "error_msg": "Invalid parameter value,parameterName:group_id. Please refer to the support documentation"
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
  "error_code": "APIG.3001",
  "error_msg": "API group d0fc4e40b7d1492cba802f667c7c7226 does not exist"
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
