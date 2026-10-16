# ListSqlStatistics

Query SQL statistics list

- Service: RDS (RDS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/sql-statistics`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    instanceId
  --limit
    optional    integer    query    Query record number. The default value is 1000. The value cannot be negative. The minimum value is 1 and the maximum value is 1000.
  --offset
    optional    integer    query    Index position, offset. Start querying after offsetting offset records from the first record. The default is 0 (offsetting 0 records means querying from the first record). It must be a number and cannot be negative.
```

## Examples

```bash
hcloud RDS ListSqlStatistics --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  list
    array    Data List
  list.calls
    integer    Number of calls
  list.canUse
    boolean    Can SQL rate limiting be implemented
  list.database
    string    Database name
  list.query
    string    Text form of SQL statements.
  list.query_id
    string    The internal hash code calculated from the SQL syntax parse tree.
  list.rows
    integer    Number of scanned lines
  list.user_name
    string    User name
  reset_view_last_time
    integer    Latest reset time
  total_count
    integer    Total number
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "list": [
    {
      "calls": 0,
      "canUse": true,
      "database": "string",
      "query": "string",
      "query_id": "string",
      "rows": 0,
      "user_name": "string"
    }
  ],
  "reset_view_last_time": 0,
  "total_count": 0
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
