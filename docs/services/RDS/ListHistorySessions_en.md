# ListHistorySessions

Query history sessions.

- Service: RDS (RDS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/history-session`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language. The default value is en-us.
  --instance_id
    required    string    path    Instance ID
  --end_time
    required    integer    query    **Parameter Explanation**:
    
    End time in the UTC timestamp format
    
    **Value Range**:
    
    Not applicable.
    
    **Default Value**:
    
    Not applicable.
  --start_time
    required    integer    query    **Parameter Explanation**:
    
    Start time in the UTC timestamp format
    
    **Value Range**:
    
    Not applicable.
    
    **Default Value**:
    
    Not applicable.
  --database_name
    optional    string    query    Database name
  --limit
    optional    integer    query    **Description**:
    
    Number of records to query. Default is 100, cannot be negative, minimum value is 1, maximum value is 1000.
    
    **Limitations**:
    None.
    **Range**:
    minimum value is 1, maximum value is 1000.
    
    **Default Value**:
    
    100
  --offset
    optional    integer    query    **Description**:
    
    Index position, offset. Start querying from the data after offset records, default is 0 (offset 0 means start from the first record), must be a number, cannot be negative.
    
    **Limitations**:
    
    The value must be a non-negative number.
    
    **Range**:
    
    Integer greater than or equal to 0
    
    **Default Value**:
    
    0
  --pid
    optional    string    query    process ID
  --user_name
    optional    string    query    Username
```

## Examples

1. Run `hcloud RDS ListHistorySessions --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS ListHistorySessions --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "database_name": "value",
    "end_time": 1,
    "limit": 1,
    "offset": 1,
    "pid": "value",
    "start_time": 1,
    "user_name": "value"
  }
}
```

```bash
hcloud RDS ListHistorySessions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "sessions": [
    {
      "app_name": "",
      "backend_user_oid": 16392,
      "blocked_process_id": "",
      "client_port": -1,
      "cpu_usage": 0,
      "database_name": "postgres",
      "database_oid": 5,
      "disk_read_rate": 0,
      "disk_write_rate": 0,
      "io_wait_status": 0,
      "memory_usage": 0.5593106,
      "process_status": "sleeping",
      "process_type": "client backend",
      "query_id": "134890507541751252",
      "query_start_time": "2025-12-02 18:03:24",
      "sample_time": "2025-12-02 18:03:27",
      "session_id": 16152,
      "session_start_time": "2025-12-01 15:57:34",
      "session_status": "idle",
      "sql_statement": "select failed_count from pg_stat_archiver;",
      "state_change_time": "2025-12-02 18:03:24",
      "user_name": "rdsMetric",
      "wait_event_name": "ClientRead",
      "wait_event_type": "Client"
    }
  ],
  "total_count": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
