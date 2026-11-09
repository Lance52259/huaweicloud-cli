# CheckClickHouseDataBaseConfig

This API is used to check database configurations for data synchronization.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/clickhouse/replication/database-check`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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
  --db_configs.[N].param_name
    required    string    body    Name of the database synchronization configuration parameter. You can query it through the API for querying database parameter settings for ClickHouse data synchronization.
  --db_configs.[N].value
    required    string    body    Value of the database synchronization configuration parameter.
  --source_database_name
    required    string    body    Source database name.
  --source_instance_id
    required    string    body    Source instance ID, which is compliant with the UUID format.
  --table_repl_config.repl_type
    required    string    body    Table synchronization type.
    Value:
    - **white_list**: whitelist. The table range cannot be empty.
    - **black_list**: blacklist. If the table range is empty, all tables are selected.
  --table_repl_config.tables.[N]
    required    array<string>    body    Whitelisted or blacklisted tables.
  --source_node_id
    optional    string    body    Source node ID. TaurusDB read replica ID. If this parameter is left blank, the ID of the primary node is used.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDB CheckClickHouseDataBaseConfig --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB CheckClickHouseDataBaseConfig --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "db_configs": [
      {
        "param_name": "string",
        "value": "string"
      }
    ],
    "source_database_name": "string",
    "source_instance_id": "string",
    "source_node_id": "string",
    "table_repl_config": {
      "repl_type": "string",
      "tables": [
        {}
      ]
    }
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
hcloud GaussDB CheckClickHouseDataBaseConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  database_name
    string    Source database name.
  db_config_check_results.[N].param_name
    string    Name of the database synchronization configuration parameter.
  db_config_check_results.[N].value
    string    Value of the database synchronization configuration parameter.
  db_config_check_results.[N].check_result
    string    Check results.
    Value:
    - **success**
    - **fail**
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "database_name": "blackwhite_0017_22525694",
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
