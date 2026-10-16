# ListStarRocksDataReplicationConfigByDataBase

This API is used to query StarRocks data synchronization configurations by destination database.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/starrocks/databases/replication/configuration/{{database}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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
  --database
    required    string    path    **Definition**
    
    Name of the destination database.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    The value can contain 3 to 128 characters. Only uppercase letters, lowercase letters, digits, and underscores (_) are allowed.
    
    **Default Value**
    
    N/A
  --instance_id
    required    string    path    **Definition**
    
    StarRocks instance ID, which is compliant with the UUID format.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    The value contains 36 characters with a suffix of **in17**. Only letters and digits are allowed.
    
    **Default Value**
    
    N/A
```

## Examples

```bash
hcloud GaussDB ListStarRocksDataReplicationConfigByDataBase --cli-profile=profileName --project_id=value --X-Language=value --database=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  source_instance_id
    string    TaurusDB instance ID.
  source_node_id
    string    TaurusDB node ID.
  database_info.database_name
    string    Database name.
  database_info.db_config_check_results.[N].param_name
    string    Parameter name.
  database_info.db_config_check_results.[N].value
    string    Parameter value.
  database_info.db_config_check_results.[N].check_result
    string    Check results.
  table_infos.[N].table_name
    string    Table name.
  table_infos.[N].table_config
    string    Table configuration item.
  table_infos.[N].check_result
    string    Check results.
  table_repl_config.repl_type
    string    Table synchronization type. **include_tables**: whitelist; **exclude_tables**: blacklist.
  table_repl_config.repl_scope
    string    Table synchronization scope. **all**: full synchronization; **part**: partial synchronization.
  table_repl_config.tables.[N]
    array<string>    Whitelisted or blacklisted tables.
  new_table_repl_config.repl_type
    string    Table synchronization type. **include_tables**: whitelist; **exclude_tables**: blacklist.
  new_table_repl_config.repl_scope
    string    Table synchronization scope. **all**: full synchronization; **part**: partial synchronization.
  new_table_repl_config.tables.[N]
    array<string>    Whitelisted or blacklisted tables.
  target_database_name
    string    Name of the destination database.
  is_tables_change
    boolean    Whether there is any change to the synchronization scope (tables to be synchronized).
  last_error_of_alter_table
    string    Exception about the latest ALTER TABLE operation.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "database_info": {
    "database_name": "database_name",
    "db_config_check_results": [
      {
        "check_result": "success",
        "param_name": "default_isolation_level",
        "value": "QUERY_SNAPSHOT"
      },
      {
        "check_result": "failed",
        "param_name": "enable_snapshots",
        "value": "true"
      }
    ]
  },
  "is_tables_change": false,
  "last_error_of_alter_table": "",
  "new_table_repl_config": {},
  "source_instance_id": "source_instance_id",
  "source_node_id": "source_node_id",
  "table_infos": [],
  "table_repl_config": {
    "repl_scope": "all",
    "repl_type": "exclude_tables",
    "tables": []
  },
  "target_database_name": "target_database_name"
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
