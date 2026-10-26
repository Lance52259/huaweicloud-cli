# ExportSlowQueryLogs

After Slow Query Log is enabled, you can export the slow query logs within a specified period at a time. The data can be obtained by page. Free instance only supports viewing data within the last hour.

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/slow-query-logs`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type
  --instance_id
    required    string    path    Instance ID
  --datastore_type
    required    string    query    Database type MySQL, GaussDB(for MySQL), and PostgreSQL are supported.
  --end_at
    required    integer    query    End time, which is in the format of unix_timestamp. The unit is millisecond.
  --limit
    required    integer    query    Number of records on each page. The maximum value is **2000**.
  --start_at
    required    integer    query    Start time, which is in the format of unix_timestamp. The unit is millisecond.
  --marker
    optional    string    query    Specified identifier. When the first page is obtained, no value needs to be assigned. When the next page is obtained, the return value of the query result on the previous page is used.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DAS ExportSlowQueryLogs --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS ExportSlowQueryLogs --skeleton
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
    "datastore_type": "value",
    "end_at": 1,
    "limit": 1,
    "marker": "value",
    "start_at": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DAS ExportSlowQueryLogs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  slow_logs.[N].sql
    string    SQL statement
  slow_logs.[N].sql_template_id
    string    SQL template ID
  slow_logs.[N].database
    string    Database name
  slow_logs.[N].client
    string    Client
  slow_logs.[N].user
    string    User
  slow_logs.[N].execute_at
    integer    Execution start time, which is in the format of unix_timestamp. The unit is millisecond.
  slow_logs.[N].query_time
    number    Execution duration, in seconds
  slow_logs.[N].lock_time
    number    Lock wait time, in seconds
  slow_logs.[N].rows_examined
    integer    Scanned rows
  slow_logs.[N].rows_sent
    integer    Returned rows
  next_marker
    string    Identifier required for the next page. **marker** is valid only within 3 minutes.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "next_marker": "DXF1ZXJ5QW5kRmV0Y2gBAAAAAAAJr48WZERxYkx5Q2VRQS1LSXRrRWt0VEN1QQ==",
  "slow_logs": [
    {
      "client": "[100.79.0.248]",
      "database": "123",
      "execute_at": 1612343898000,
      "lock_time": 0,
      "query_time": 10.000158309936523,
      "rows_examined": 0,
      "rows_sent": 1,
      "sql": "SELECT sleep(10)\nLIMIT 0, 50;",
      "sql_template_id": "AAD913807ECE9C66",
      "user": "root[root]"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
