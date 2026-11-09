# ModifyDataSync

This API is used to modify StarRocks data synchronization configurations.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/instances/{{instance_id}}/starrocks/databases/replication`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    required    string    header    **Definition**
    
    Request language type.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    - en-us
    - zh-cn
    
    **Default Value**
    
    en-us
  --instance_id
    required    string    path    **Definition**
    
    StarRocks instance ID, which is compliant with the UUID format.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    The value contains 36 characters with a suffix of **in17**. Only letters and digits are allowed.
    
    **Default Value**
    
    N/A
  --database_repl_scope
    optional    string    body    **Definition**
    
    Database synchronization scope.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    - **all**: all databases
    - **part**: some databases
    
    **Default Value**
    
    part
  --db_configs.[N].param_name
    optional    string    body    Parameter name.
  --db_configs.[N].value
    optional    string    body    Parameter value.
  --is_instance_level_sync
    optional    string    body    **Definition**
    
    Whether instance-level synchronization is supported.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    - **true**: yes
    - **false**: no
    
    **Default Value**
    
    false
  --is_support_reg_exp
    optional    string    body    **Definition**
    
    Whether wildcards are supported.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    - **true**: Wildcards are supported.
    - **false**: Wildcards are not supported.
    
    **Default Value**
    
    false
  --source_database_name
    optional    string    body    **Definition**
    
    Name of the TaurusDB database.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    The value can contain 3 to 1,024 characters. Only uppercase letters, lowercase letters, digits, and underscores (_) are allowed.
    
    **Default Value**
    
    N/A
  --source_instance_id
    optional    string    body    **Definition**
    
    TaurusDB instance ID.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    The value contains 36 characters with a suffix of **in07**. Only letters and digits are allowed.
    
    **Default Value**
    
    N/A
  --source_node_id
    optional    string    body    **Definition**
    
    TaurusDB read replica ID.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    The value contains 36 characters with a suffix of **no07**. Only letters and digits are allowed.
    
    **Default Value**
    
    N/A
  --table_repl_config.repl_scope
    optional    string    body    Table synchronization scope. **all**: full synchronization; **part**: partial synchronization.
  --table_repl_config.repl_type
    optional    string    body    Table synchronization type. **include_tables**: whitelist; **exclude_tables**: blacklist.
  --table_repl_config.tables.[N]
    optional    array<string>    body    Whitelisted or blacklisted tables.
  --tables_configs.[N].table_config
    optional    string    body    Table configuration value.
  --tables_configs.[N].table_name
    optional    string    body    Table name.
  --target_database_name
    optional    string    body    **Definition**
    
    Name of the destination database.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    The value can contain 3 to 128 characters. Only uppercase letters, lowercase letters, digits, and underscores (_) are allowed.
    
    **Default Value**
    
    N/A
  --task_name
    optional    string    body    **Definition**
    
    Name of the data synchronization task.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    The value can contain 3 to 128 characters. Only uppercase letters, lowercase letters, digits, and underscores (_) are allowed.
    
    **Default Value**
    
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDB ModifyDataSync --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB ModifyDataSync --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "database_repl_scope": "string",
    "db_configs": [
      {
        "param_name": "string",
        "value": "string"
      }
    ],
    "is_instance_level_sync": "string",
    "is_support_reg_exp": "string",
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
    "tables_configs": [
      {
        "table_config": "string",
        "table_name": "string"
      }
    ],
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
hcloud GaussDB ModifyDataSync --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  source_database_name
    string    **Definition**
    
    Name of the TaurusDB database.
    
    **Range**
    
    The value can contain 3 to 1,024 characters. Only uppercase letters, lowercase letters, digits, and underscores (_) are allowed.
  target_database_name
    string    **Definition**
    
    Name of the destination database.
    
    **Range**
    
    The value can contain 3 to 1,024 characters. Only uppercase letters, lowercase letters, digits, and underscores (_) are allowed.
  source_db_config_check_results.[N].param_name
    string    Parameter name.
  source_db_config_check_results.[N].value
    string    Parameter value.
  source_db_config_check_results.[N].check_result
    string    Check results.
  tbl_config_check_results.[N].table_name
    string    Table name.
  tbl_config_check_results.[N].table_config
    string    Table configuration item.
  tbl_config_check_results.[N].check_result
    string    Check results.
  task_name
    string    **Definition**
    
    Synchronization task name.
    
    **Range**
    
    The value can contain 3 to 128 characters. Only uppercase letters, lowercase letters, digits, and underscores (_) are allowed.
  job_id
    string    **Definition**
    
    ID of the workflow for modifying synchronization configurations.
    
    **Range**
    
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "job_id",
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
  "target_database_name": "target_database_name",
  "task_name": "task",
  "tbl_config_check_results": [
    {
      "check_result": "success",
      "table_config": "order by id",
      "table_name": "table"
    }
  ]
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
