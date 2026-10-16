# ExportSqlStatements

After SQL Explorer is enabled, you can export the SQL explorer data within a specified period at a time. The data can be obtained by page. Only paid instances are supported.

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/sql-statements`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type
  --instance_id
    required    string    path    Instance ID
  --datastore_type
    required    string    query    Database type. MySQL and GaussDB(for MySQL) are supported.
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

1. Run `hcloud DAS ExportSqlStatements --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS ExportSqlStatements --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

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

```bash
hcloud DAS ExportSqlStatements --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  statements.[N].sql
    string    SQL statement
  statements.[N].operate_type
    string    Operation type
  statements.[N].status
    string    Status
  statements.[N].error_no
    string    Error code
  statements.[N].database
    string    Database name
  statements.[N].client
    string    Client
  statements.[N].thread_id
    string    Thread ID
  statements.[N].user
    string    User
  statements.[N].execute_at
    integer    Execution start time, which is in the format of unix_timestamp. The unit is millisecond.
  statements.[N].query_time
    number    Execution duration, in milliseconds
  statements.[N].lock_time
    number    Lock wait time, in milliseconds
  statements.[N].rows_examined
    integer    Rows scanned
  statements.[N].rows_sent
    integer    Rows returned
  statements.[N].rows_affected
    integer    Rows updated
  next_marker
    string    Identifier required for the next page. **marker** is valid only within 3 minutes.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "next_marker": "DXF1ZXJ5QW5kRmV0Y2gBAAAAAAASG3cWcHVpdktBU1lTbjJMM2tmYXYxZ09nUQ==",
  "statements": [
    {
      "client": "100.79.3.154",
      "database": "",
      "error_no": "",
      "execute_at": 1612403000100,
      "lock_time": 0,
      "operate_type": "select",
      "query_time": 0,
      "rows_affected": 0,
      "rows_examined": 0,
      "rows_sent": 1,
      "sql": "SELECT 1",
      "status": "success",
      "thread_id": "11481954",
      "user": "root"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
