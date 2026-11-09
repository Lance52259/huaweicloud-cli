# ShowSlowLogDetail

This API is used to query kernel slow query logs of a StarRocks instance.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/starrocks/slow-logs`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    **Definition**
    
    Request language type.
    
    **Constraints**
    
    N/A
    
    **Range**
    - en-us
    - zh-cn
    
    **Default Value**
    
    en-us
  --instance_id
    required    string    path    **Definition**
    
    Instance ID, which uniquely identifies an instance.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    The value contains 36 characters with a suffix of **in07**. Only letters and digits are allowed.
    
    **Default Value**
    
    N/A
  --end_time
    required    string    body    End time in the "yyyy-mm-ddThh:mm:ssZ" format.
    T indicates the beginning of a time. Z indicates the time zone offset. For example, if the time zone offset is one hour, +0100 is displayed.
  --limit
    required    integer    body    The number of query records.
  --node_id
    required    string    body    Broker ID.
  --start_time
    required    string    body    Start time in the "yyyy-mm-ddThh:mm:ssZ" format.
    T indicates the beginning of a time. Z indicates the time zone offset. For example, if the time zone offset is one hour, +0100 is displayed.
  --database
    optional    string    body    Indicates the database which the slow log belongs to.
  --line_num
    optional    string    body    Sequence number of the final log in the last query result. This parameter is not required for the first query, but is required for subsequent pagination queries.
  --operate_type
    optional    string    body    SQL statement type. If this parameter is left empty, all statement types are queried. You can also specify the following log type:
    - **INSERT**
    - **UPDATE**
    - **SELECT**
    - **DELETE**
    - **ALTER**
    - **DROP**
    - **CREATE**
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDB ShowSlowLogDetail --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB ShowSlowLogDetail --skeleton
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
hcloud GaussDB ShowSlowLogDetail --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  slow_log_list.[N].node_id
    string    **Definition**
    
    Node ID.
    
    
    **Range**
    
    The value contains 36 characters, starting with a UUID and ending with **no07**. Only letters and digits are allowed.
  slow_log_list.[N].count
    string    **Definition**
    
    Number of executions.
    
    
    **Range**
    
    N/A
  slow_log_list.[N].time
    string    **Definition**
    
    Execution time.
    
    
    **Range**
    
    N/A
  slow_log_list.[N].lock_time
    string    **Definition**
    
    Lock wait time.
    
    
    **Range**
    
    N/A
  slow_log_list.[N].rows_sent
    string    **Definition**
    
    Number of sent rows.
    
    
    **Range**
    
    N/A
  slow_log_list.[N].rows_examined
    string    **Definition**
    
    Number of scanned rows.
    
    
    **Range**
    
    N/A
  slow_log_list.[N].database
    string    **Definition**
    
    Database that slow query logs belong to.
    
    
    **Range**
    
    gaussdb-mysql
  slow_log_list.[N].users
    string    **Definition**
    
    Account name.
    
    
    **Range**
    
    N/A
  slow_log_list.[N].query_sample
    string    **Definition**
    
    Execution syntax.
    
    
    **Range**
    
    N/A
  slow_log_list.[N].type
    string    **Definition**
    
    Statements.
    
    
    **Range**
    - INSERT
    - UPDATE
    - SELECT
    - DELETE
    - ALTER
    - DROP
    - CREATE
  slow_log_list.[N].start_time
    string    **Definition**
    
    UTC time when a log is generated.
    
    
    **Range**
    
    N/A
  slow_log_list.[N].client_ip
    string    **Definition**
    
    IP address.
    
    
    **Range**
    
    N/A
  slow_log_list.[N].line_num
    string    **Definition**
    
    Sequence number of a log line.
    
    
    **Range**
    
    N/A
  slow_log_list.[N].slow_log_date
    integer    **Definition**
    
    Date of a slow query log.
    
    
    **Range**
    
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "slow_log_list": [
    {
      "client_ip": "192.*.*.1",
      "count": 1,
      "database": "gaussdb-mysql",
      "line_num": 1669344916000,
      "lock_time": "0.00003 s",
      "node_id": "cc07c60e94ec4575989840e648fb4f66no07",
      "query_sample": "INSERT INTO time_zone_name (Name, Time_zone_id) VALUES (N @time_zone_id);",
      "rows_examined": 0,
      "rows_sent": 0,
      "start_time": "2022-11-25T10:55:16.000",
      "time": "1.04899 s",
      "type": "INSERT",
      "users": "root"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
