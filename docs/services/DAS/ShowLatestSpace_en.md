# ShowLatestSpace

get latest space

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/space/get-latest-space`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID
  --engine_type
    required    string    query    database engine type
  --node_id
    optional    string    query    Node ID
```

## Examples

```bash
hcloud DAS ShowLatestSpace --cli-profile=profileName --project_id=value --instance_id=value --engine_type=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  update_time
    integer    Update time
  buy_storage_bytes
    integer    MySQL purchased space
  used_storage_bytes
    integer    MySQL used space
  last_storage_bytes
    integer    MySQL remaining space
  buy_storage_percent
    number    MySQL used space ratio
  data_usage_bytes
    integer    Data space
  data_usage_percent
    number    data space ratio
  binlog_usage_bytes
    integer    binlogSpace
  binlog_usage_percent
    number    binlog space ratio
  relay_log_usage_bytes
    integer    relayLogSpace
  relay_log_usage_percent
    number    relayLog space ratio
  audit_log_usage_bytes
    integer    auditLogSpace
  audit_log_usage_percent
    number    auditLog space ratio
  slow_log_usage_bytes
    integer    slowLogSpace
  slow_log_usage_percent
    number    slowLog space ratio
  temp_usage_bytes
    integer    Temporary space
  temp_usage_percent
    number    temporary space ratio
  undo_log_usage_bytes
    integer    undoLogSpace
  undo_log_usage_percent
    number    undoLog space ratio
  other_usage_bytes
    integer    other space
  other_usage_percent
    number    other space ratio
  too_many_files
    boolean    whether too many files
  page_usage_bytes
    number    TaurusDB data space
  total_space
    integer    SQLServer total space
  total_usage
    integer    SQLServer used space
  avail_size
    integer    SQLServer available space
  data
    number    SQLServer data space
  log
    number    SQLServer log space
  runtime
    number    SQLServer runtime
  slow_log
    number    SQLServer slow_log space
  audit_log
    number    SQLServer audit_log space
  tempdb
    number    SQLServer tempdb space
  msdb
    number    SQLServer msdb space
  used_size_bytes
    integer    DDS disk usage
  total_size_bytes
    integer    DDS total disk
  avg_daily_growth_bytes
    number    DDS daily average growth in the past week
  estimated_available_days
    integer    DDS estimated available days
  data_size_bytes
    integer    DDS data space
  oplog_size_bytes
    integer    DDS oplog space
  other_size_bytes
    integer    DDS other space
  wal_size
    number    PostgreSQL wallog space
  data_size
    number    PostgreSQL data space
  pgaudit_log_size
    number    PostgreSQL auditlog space
  pgsql_tmp_size
    number    PostgreSQL temporary space
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
