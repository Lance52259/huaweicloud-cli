# ListClickHouseDataBaseReplicationConfig

This API is used to query data synchronization configurations.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/clickhouse/replication/config`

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
  --database_name
    required    string    query    Database name.
```

## Examples

```bash
hcloud GaussDB ListClickHouseDataBaseReplicationConfig --cli-profile=profileName --project_id=value --instance_id=value --database_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  source_instance_id
    string    Source instance ID.
  source_node_id
    string    Node ID of the source instance.
  database_info.database_name
    string    Source database name.
  database_info.db_config_check_results.[N].param_name
    string    Name of the database synchronization configuration parameter.
  database_info.db_config_check_results.[N].value
    string    Value of the database synchronization configuration parameter.
  database_info.db_config_check_results.[N].check_result
    string    Check results.
    Value:
    - **success**
    - **fail**
  table_infos.[N].table_name
    string    Table name.
  table_infos.[N].table_config
    string    Table configuration item.
    
    The following column operations are allowed: PARTITION BY, COLUMNS, ORDER BY, SAMPLE BY, PRIMARY KEY, and TTL.
  table_infos.[N].check_result
    string    Check results.
  table_repl_config.repl_type
    string    Table synchronization type.
    Value:
    - **white_list**: whitelist. The table range cannot be empty.
    - **black_list**: blacklist. If the table range is empty, all tables are selected.
  table_repl_config.tables.[N]
    array<string>    Whitelisted or blacklisted tables.
  is_tables_change
    boolean    Whether there is any change to the synchronization scope (tables to be synchronized).
  new_table_repl_config.repl_type
    string    Table synchronization type.
    Value:
    - **white_list**: whitelist. The table range cannot be empty.
    - **black_list**: blacklist. If the table range is empty, all tables are selected.
  new_table_repl_config.tables.[N]
    array<string>    Whitelisted or blacklisted tables.
  last_error_of_alter_table
    string    Exception about the latest ALTER TABLE operation.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "database_info": {
    "database_name": "blackwhite_0018_61474479",
    "db_config_check_results": [
      {
        "check_result": "success",
        "param_name": "default_isolation_level",
        "value": "QUERY_SNAPSHOT"
      },
      {
        "check_result": "success",
        "param_name": "enable_snapshots",
        "value": "true"
      },
      {
        "check_result": "success",
        "param_name": "enable_chunk_level",
        "value": "true"
      },
      {
        "check_result": "success",
        "param_name": "max_sync_threads",
        "value": "1"
      },
      {
        "check_result": "success",
        "param_name": "treat_numeric_string_as_integer",
        "value": "false"
      },
      {
        "check_result": "success",
        "param_name": "min_binlog_expire_logs_seconds",
        "value": "86400"
      },
      {
        "check_result": "success",
        "param_name": "max_rows_in_buffer",
        "value": "2000000"
      },
      {
        "check_result": "success",
        "param_name": "max_rows_in_buffers",
        "value": "6000000"
      },
      {
        "check_result": "success",
        "param_name": "max_bytes_in_buffer",
        "value": "200000000"
      },
      {
        "check_result": "success",
        "param_name": "max_bytes_in_buffers",
        "value": "600000000"
      },
      {
        "check_result": "success",
        "param_name": "max_flush_data_time",
        "value": "5000"
      }
    ]
  },
  "is_tables_change": false,
  "last_error_of_alter_table": null,
  "new_table_repl_config": {
    "repl_type": null,
    "tables": null
  },
  "source_instance_id": "77aa4096cb824a61b93dab5ca00ecc8fin07",
  "source_node_id": "57bfeacf6e8d4eb685ea907372374b35no07",
  "table_infos": [],
  "table_repl_config": {
    "repl_type": "black_list",
    "tables": []
  }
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
