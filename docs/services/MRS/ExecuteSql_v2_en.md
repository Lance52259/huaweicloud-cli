# ExecuteSql

This API is used to submit and execute a SQL statement in an MRS cluster.

- Service: MRS (MRS)
- API Version: v2
- Request: `POST /v2/{{project_id}}/clusters/{{cluster_id}}/sql-execution`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Cluster ID. For details on how to obtain the cluster ID, see [Obtaining the Cluster ID](https://support.huaweicloud.com/en-us/api-mrs/mrs_02_0091.html).
  --sql_content
    required    string    body    SQL statement to be executed.
    
    Note:
    Currently, only a single SQL statement can be executed at a time, and the statement cannot contain a semicolon (;).
  --sql_type
    required    string    body    SQL type. Currently, only the SQL of the presto type is supported.
    
    Note:
    - The SQL of the presto type can be submitted and executed only in clusters containing the Presto component.
    - Currently, only MRS 2.0.6.1 of MRS 2.0.6, MRS 2.1.0.7 of MRS 2.1.0, and clusters of MRS 3.1.2 and later versions support this function.
  --archive_path
    optional    string    body    Directory for storing the dumped SQL execution results.
    
    Note:
    Only the SELECT statement dumps query results. Currently, the query results can be dumped only to OBS.
  --database
    optional    string    body    Database where the SQL statement to be executed resides. The default value is **default**.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud MRS ExecuteSql/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud MRS ExecuteSql/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "archive_path": "string",
    "database": "string",
    "sql_content": "string",
    "sql_type": "string"
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud MRS ExecuteSql/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  content.[N].[N]
    array<string>    The Result of SQL statement execution
  id
    string    SQL statement execution ID. The ID is generated only when the SELECT, SHOW, and DESC statements are executed. For other operations, the ID is empty.
  message
    string    Error information.
  result_location
    string    Archive path of the final result of the SQL query statement.。
    NOTE:
    Only the select statement dumps the SQL execution result to result_location.
  statement
    string    Executed SQL statement.
  status
    string    SQL execution status.
    - QUEUED
    - WAITING_FOR_RESOURCES
    - PLANNING
    - STARTING
    - RUNNING
    - FINISHING
    - FINISHED
    - FAILED
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "content": [
    [
      "t1",
      null
    ],
    [
      null,
      "t2"
    ],
    [
      null,
      "t3"
    ]
  ],
  "id": "20190909_011820_00151_xxxxx",
  "result_location": " obs://my_bucket/uuid_date/xxxx.csv",
  "statement": "show tables",
  "status": "FINISHED"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "MRS.0011",
  "message": "Failed to submit the SQL statement to the Executor. The cluster ID is xxxx."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
