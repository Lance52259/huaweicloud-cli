# ListClickHouseDataBaseParameter

This API is used to query database parameter settings for data synchronization.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/clickhouse/replication/database-parameter`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type. Default value: **en-us**.
    Value:
    - **en-us**
    - **zh-cn**
  --instance_id
    required    string    path    ClickHouse instance ID, which is compliant with the UUID format.
```

## Examples

```bash
hcloud GaussDB ListClickHouseDataBaseParameter --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  db_parameters.[N].param_name
    string    Parameter name.
  db_parameters.[N].data_type
    string    Parameter type.
  db_parameters.[N].default_value
    string    Default parameter value.
  db_parameters.[N].value_range
    string    Parameter value range.
  db_parameters.[N].description
    string    Parameter description.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "db_parameters": [
    {
      "data_type": "String",
      "default_value": "QUERY_SNAPSHOT",
      "description": "Controls the default isolation level. This parameter is only suitable for the MaterializeMySQL engine. **read_uncommitted**: MVCC is not supported. **read_committed**: Transactional integrity in queries (including subqueries) is preserved. **query_snapshot**: Transactional integrity is preserved and duplicate and deleted rows are removed at the cost of data freshness.",
      "param_name": "default_isolation_level",
      "value_range": "READ_COMMITTED|READ_UNCOMMITTED|QUERY_RAW|QUERY_SNAPSHOT"
    },
    {
      "data_type": "String",
      "default_value": "true",
      "description": "Disables or enables snapshots. This parameter can only be set to **true** when **mvcc_isolation_level** is set to **query_snapshot**.",
      "param_name": "enable_snapshots",
      "value_range": "true|false"
    },
    {
      "data_type": "String",
      "default_value": "true",
      "description": "Enables or disables chunk-level parallel replication.",
      "param_name": "enable_chunk_level",
      "value_range": "true|false"
    },
    {
      "data_type": "Integer",
      "default_value": "1",
      "description": "Controls the maximum number of threads for full replication.",
      "param_name": "max_sync_threads",
      "value_range": "1-2"
    },
    {
      "data_type": "String",
      "default_value": "false",
      "description": "Controls whether numeric strings are treated as integers during block-level task generation during full synchronization.",
      "param_name": "treat_numeric_string_as_integer",
      "value_range": "true|false"
    },
    {
      "data_type": "Integer",
      "default_value": "86400",
      "description": "Controls the minimum duration for storing binlogs. If the duration for which binlogs are saved is less than the specified minimum threshold, the synchronization will fail. The value **0** indicates that there is no limit.",
      "param_name": "min_binlog_expire_logs_seconds",
      "value_range": "0-2592000"
    },
    {
      "data_type": "Integer",
      "default_value": "2000000",
      "description": "Controls the maximum number of rows of data that is allowed to be cached in memory (for a single table and for any cache data that cannot be queried). When the number of rows exceeds the value, the data is materialized.",
      "param_name": "max_rows_in_buffer",
      "value_range": "1-10000000"
    },
    {
      "data_type": "Integer",
      "default_value": "6000000",
      "description": "Controls the maximum number of rows of data that is allowed to be cached in memory (for databases and for any cache data that cannot be queried). When the number of rows exceeds the value, the data is materialized.",
      "param_name": "max_rows_in_buffers",
      "value_range": "1-10000000"
    },
    {
      "data_type": "Integer",
      "default_value": "200000000",
      "description": "Controls the maximum number of bytes of data that is allowed to be cached in memory (for a single table and for any cache data that cannot be queried). When the number of bytes exceeds the value, the data is materialized.",
      "param_name": "max_bytes_in_buffer",
      "value_range": "1-1000000000"
    },
    {
      "data_type": "Integer",
      "default_value": "600000000",
      "description": "Controls the maximum number of bytes of data that is allowed to be cached in memory (for databases and for any cache data that cannot be queried). When the number of bytes exceeds the value, the data is materialized.",
      "param_name": "max_bytes_in_buffers",
      "value_range": "1-1000000000"
    },
    {
      "data_type": "Integer",
      "default_value": "5000",
      "description": "Controls how long data is cached in the memory, in milliseconds.",
      "param_name": "max_flush_data_time",
      "value_range": "1-10000"
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DBS.280292",
  "error_msg": "Invalid database username."
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "DBS.280292",
  "error_msg": "Invalid database username."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
