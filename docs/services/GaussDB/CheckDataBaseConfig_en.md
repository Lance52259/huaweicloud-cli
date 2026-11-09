# CheckDataBaseConfig

This API is used to check database configurations for HTAP data synchronization.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/starrocks/databases/replication/database-config-check`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    required    string    header    Request language type. Default value: **en-us**.
    Value:
    - **en-us**
    - **zh-cn**
  --instance_id
    required    string    path    StarRocks instance ID, which is compliant with the UUID format.
  --db_configs.[N].param_name
    optional    string    body    Parameter name.
  --db_configs.[N].value
    optional    string    body    Parameter value.
  --source_database_name
    optional    string    body    Name of the TaurusDB database.
  --source_instance_id
    optional    string    body    TaurusDB instance ID.
  --source_node_id
    optional    string    body    TaurusDB read replica ID. If this parameter is left blank, the ID of the primary node is used.
  --table_repl_config.repl_scope
    optional    string    body    Table synchronization scope. **all**: full synchronization; **part**: partial synchronization.
  --table_repl_config.repl_type
    optional    string    body    Table synchronization type. **include_tables**: whitelist; **exclude_tables**: blacklist.
  --table_repl_config.tables.[N]
    optional    array<string>    body    Whitelisted or blacklisted tables.
  --target_database_name
    optional    string    body    Name of the destination database. The value can contain 3 to 128 characters. Only uppercase letters, lowercase letters, digits, and underscores (_) are allowed.
  --task_name
    optional    string    body    Synchronization task name. The value can contain 3 to 128 characters. Only uppercase letters, lowercase letters, digits, and underscores (_) are allowed.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDB CheckDataBaseConfig --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB CheckDataBaseConfig --skeleton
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
      "repl_scope": "all",
      "repl_type": "include_tables",
      "tables": [
        {}
      ]
    },
    "target_database_name": "string",
    "task_name": "string"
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
hcloud GaussDB CheckDataBaseConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  source_database_name
    string    Name of the TaurusDB database.
  source_db_config_check_results.[N].param_name
    string    Parameter name.
  source_db_config_check_results.[N].value
    string    Parameter value.
  source_db_config_check_results.[N].check_result
    string    Check results.
  target_database_name
    string    Name of the destination database.
  target_db_config_check_results.[N].param_name
    string    Parameter name.
  target_db_config_check_results.[N].value
    string    Parameter value.
  target_db_config_check_results.[N].check_result
    string    Check results.
  task_name
    string    Synchronization task name.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "source_database_name": "source_database_name",
  "source_db_config_check_results": [
    {
      "check_result": "success",
      "param_name": "enable_chunk_level_dump",
      "value": "false"
    },
    {
      "check_result": "success",
      "param_name": "snapshot_with_lock",
      "value": "true"
    }
  ],
  "target_database_name": "",
  "target_db_config_check_results": []
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DBS.200022",
  "error_msg": "Instance not found."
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
