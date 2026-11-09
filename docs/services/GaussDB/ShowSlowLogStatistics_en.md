# ShowSlowLogStatistics

This API is used to query slow query log statistics.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/slow-logs/statistics`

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
    required    string    path    Instance ID, which is compliant with the UUID format.
  --end_time
    required    string    body    End time. The format is yyyy-mm-ddThh:mm:ssZ.
    
    **T** is the separator between the calendar and the hourly notation of time. **Z** indicates the time zone offset. For example, in the Beijing time zone, the time zone offset is shown as **+0800**. Only slow query logs generated within the past month can be queried.
  --node_id
    required    string    body    Node ID.
  --start_time
    required    string    body    Start time. The format is yyyy-mm-ddThh:mm:ssZ.
    
    **T** is the separator between the calendar and the hourly notation of time. **Z** indicates the time zone offset. For example, in the Beijing time zone, the time zone offset is shown as **+0800**.
  --database
    optional    string    body    Database name. It cannot contain special characters such as < > &.
  --limit
    optional    integer    body    Number of records (query results) on each page. Its value range is from 1 to 100. The parameter value is **10** by default if it is not specified.
  --offset
    optional    integer    body    Index offset. The default value is **0**, indicating that the query starts from the first piece of data.
  --order
    optional    string    body    Sorting order. The default value is **desc**.
    Value:
    - **desc**
    - **asc**
  --sort
    optional    string    body    Sorting field.
    - If this parameter is set to **executeTime**, slow query logs are sorted by average execution duration in descending order.
    - If this parameter is left empty or set to other values, slow query logs are sorted by executions in descending order.
  --type
    optional    string    body    Statement. If this parameter is left empty, all statements are queried.
    
    Value:
    - **INSERT**
    - **UPDATE**
    - **SELECT**
    - **DELETE**
    - **CREATE**
    - **ALL**
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDB ShowSlowLogStatistics --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB ShowSlowLogStatistics --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "database": "string",
    "end_time": "string",
    "limit": 0,
    "node_id": "string",
    "offset": 0,
    "order": "string",
    "sort": "string",
    "start_time": "string",
    "type": "string"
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
hcloud GaussDB ShowSlowLogStatistics --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  slow_log_list.[N].client_ip
    string    IP address.
  slow_log_list.[N].count
    string    Number of executions.
  slow_log_list.[N].database
    string    Database that slow query logs belong to.
  slow_log_list.[N].lock_time
    string    Average lock wait time.
  slow_log_list.[N].node_id
    string    Node ID.
  slow_log_list.[N].query_sample
    string    Execution syntax.
  slow_log_list.[N].rows_examined
    integer    Average number of scanned rows.
  slow_log_list.[N].rows_sent
    integer    Average number of rows contained in a result.
  slow_log_list.[N].time
    string    Average execution duration.
  slow_log_list.[N].type
    string    Statement type.
  slow_log_list.[N].users
    string    Accounts.
  total_count
    integer    Total number of records.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "slow_log_list": [
    {
      "client_ip": "localhost",
      "count": "1 (100.00%)",
      "database": "",
      "lock_time": "0.00000 s",
      "node_id": "4006312b96c541749d735c20e86dd169no07",
      "query_sample": "select sleep(N);",
      "rows_examined": 1,
      "rows_sent": 1,
      "time": "11.00014 s",
      "type": "SELECT",
      "users": "root"
    }
  ],
  "total_count": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
