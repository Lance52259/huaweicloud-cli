# ListLtsSlowlogDetails

This API is used to obtain the slow query log details list of a specified DB instance.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `POST /v3.1/{{project_id}}/instances/{{instance_id}}/slow-logs`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language.
  --instance_id
    required    string    path    Instance ID.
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

Run `hcloud GaussDB ListLtsSlowlogDetails --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB ListLtsSlowlogDetails --skeleton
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
hcloud GaussDB ListLtsSlowlogDetails --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  slow_log_list.[N].node_id
    string    Broker ID.
  slow_log_list.[N].count
    string    Number of executions.
  slow_log_list.[N].time
    string    Execution time.
  slow_log_list.[N].lock_time
    string    Lock wait time.
  slow_log_list.[N].rows_sent
    string    Indicates the number of sent rows.
  slow_log_list.[N].rows_examined
    string    Indicates the number of scanned rows.
  slow_log_list.[N].database
    string    Indicates the database which the slow log belongs to.
  slow_log_list.[N].users
    string    Accounts.
  slow_log_list.[N].query_sample
    string    Indicates the execution syntax.
  slow_log_list.[N].type
    string    Statement type
  slow_log_list.[N].start_time
    string    Indicates the time in the UTC format.
  slow_log_list.[N].client_ip
    string    Indicates the IP address.
  slow_log_list.[N].line_num
    string    Sequence number of a log line.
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
