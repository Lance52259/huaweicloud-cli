# ListLockBlockingDetail

Query the lock blocking details list.
Only SQL Server DB instances are supported.

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/lock-blocking/get-lock-blocking-detail-list`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language
  --instance_id
    required    string    path    Instance ID
  --end_time
    required    integer    query    End time in Unix timestamp format, in milliseconds
  --start_time
    required    integer    query    Start time in Unix timestamp format, in milliseconds
  --cur_page
    optional    integer    query    Current page number (defaults to 1 for initial query)
  --db_name
    optional    string    query    database name
  --per_page
    optional    integer    query    size of items per page
```

## Examples

1. Run `hcloud DAS ListLockBlockingDetail --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS ListLockBlockingDetail --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "cur_page": 1,
    "db_name": "value",
    "end_time": 1,
    "per_page": 1,
    "start_time": 1
  }
}
```

```bash
hcloud DAS ListLockBlockingDetail --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total number
  detail_list.[N].id
    string    ID
  detail_list.[N].unique_id
    string    Unique ID
  detail_list.[N].spid
    integer    Session ID
  detail_list.[N].blocked_by_spid
    integer    Blocked session ID
  detail_list.[N].collect_time
    integer    Collect time
  detail_list.[N].start_time
    integer    SQL start time
  detail_list.[N].elapsed_time
    integer    Elapsed time, in milliseconds
  detail_list.[N].cpu
    integer    CPU time, in milliseconds
  detail_list.[N].wait_time
    integer    Wait time, in milliseconds
  detail_list.[N].wait_type
    string    Wait type
  detail_list.[N].sql
    string    SQL
  detail_list.[N].query_hash
    string    Query Hash
  detail_list.[N].db_name
    string    database name
  detail_list.[N].host_name
    string    Client host name
  detail_list.[N].client_app_name
    string    Client app name
  detail_list.[N].login_id
    string    Login user ID
  detail_list.[N].cmd
    string    SQL command type
  detail_list.[N].physical_io
    integer    Physical I/O consumed by SQL
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "detail_list": [
    {
      "blocked_by_spid": 58,
      "client_app_name": "Microsoft JDBC Driver for SQL Server",
      "cmd": "UPDATE",
      "collect_time": 1766996151250,
      "cpu": 0,
      "db_name": "Test",
      "elapsed_time": 49877,
      "host_name": "dbs_das_service1",
      "id": 264024882,
      "login_id": "rdsuser",
      "physical_io": 0,
      "query_hash": "B2F2A4FDFAC92151",
      "spid": 60,
      "sql": "UPDATE [dbo].[test_deadlock1] set [name] = @1  WHERE [id]=@2",
      "start_time": 1766996101373,
      "unique_id": "2EF62E406F964DB5B5A9460287553B37",
      "wait_time": 49876,
      "wait_type": "LCK_M_X"
    }
  ],
  "total": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
