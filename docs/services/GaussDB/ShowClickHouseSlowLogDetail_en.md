# ShowClickHouseSlowLogDetail

This API is used to query slow query logs of the kernel.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/clickhouse/slow-logs`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type. Default value: **en-us**.
    Value:
    - **en-us**
    - **zh-cn**
  --instance_id
    required    string    path    ClickHouse instance ID, which is compliant with the UUID format.
  --end_time
    required    string    body    Start time. The format is yyyy-mm-ddThh:mm:ssZ.
    
    **T** is the separator between the calendar and the hourly notation of time. **Z** indicates the time zone offset. For example, if the time zone offset is one hour, "+0100" is displayed.
  --limit
    required    integer    body    Number of records to be queried.
  --node_id
    required    string    body    Instance node ID.
  --start_time
    required    string    body    Start time. The format is yyyy-mm-ddThh:mm:ssZ.
    
    **T** is the separator between the calendar and the hourly notation of time. **Z** indicates the time zone offset. For example, if the time zone offset is one hour, "+0100" is displayed.
  --database
    optional    string    body    Database name.
  --line_num
    optional    string    body    Sequence number of the final log in the last query result. This parameter is not required for the first query, but is required for subsequent pagination queries.
  --operate_type
    optional    string    body    Operation type of slow query logs.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDB ShowClickHouseSlowLogDetail --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB ShowClickHouseSlowLogDetail --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "database": "string",
    "end_time": "string",
    "limit": 0,
    "line_num": "string",
    "node_id": "string",
    "operate_type": "string",
    "start_time": "string"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDB ShowClickHouseSlowLogDetail --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  slow_log_list.[N].node_id
    string    ID of a ClickHouse instance node.
  slow_log_list.[N].time
    string    Execution time of a database statement.
  slow_log_list.[N].lock_time
    string    Lock wait time of a database statement.
  slow_log_list.[N].rows_sent
    integer    Number of rows in each database statement execution result.
  slow_log_list.[N].rows_examined
    integer    Number of rows scanned by a database statement.
  slow_log_list.[N].database
    string    Database name.
  slow_log_list.[N].users
    string    Account for executing statements.
  slow_log_list.[N].query_sample
    string    Database execution statements.
  slow_log_list.[N].type
    string    Database statement type.
  slow_log_list.[N].client_ip
    string    IP address.
  slow_log_list.[N].start_time
    string    Time when a database statement was executed.
  slow_log_list.[N].line_num
    string    Sequence number of the final log in the last query result. This parameter is not required for the first query, but is required for subsequent pagination queries.
  slow_log_list.[N].count
    string    Number of slow query logs.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "slow_log_list": [
    {
      "client_ip": "10.1.1.60",
      "database": "user_center",
      "line_num": "1669344916000",
      "node_id": "941d21130b3c4899ad1a752a0945befdno07",
      "query_sample": "sleep (N);",
      "rows_examined": "50",
      "rows_sent": "10",
      "start_time": "2023-08-28T08:22:13.591394+08:00",
      "time": "0.000143s",
      "type": "1700755200000",
      "users": "admin"
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DBS.280292",
  "error_msg": "Invalid database username."
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "DBS.280292",
  "error_msg": "Invalid database username."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
