# ListStarRocksDbParameters

This API is used to query database parameter settings for StarRocks data synchronization.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/starrocks/databases/replication/database-parameters`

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
  --add_task_scenario
    optional    string    query    **Definition**
    
    Whether database parameters can be modified when a subtask is added.
    
    **Constraints**
    
    This parameter is optional.
    
    **Range**
    
    N/A
    
    **Default Value**
    
    N/A
  --main_task_name
    optional    string    query    **Definition**
    
    Name of the main task corresponding to the new subtask.
    
    **Constraints**
    
    This parameter is optional.
    
    **Range**
    
    N/A
    
    **Default Value**
    
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDB ListStarRocksDbParameters --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB ListStarRocksDbParameters --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "add_task_scenario": "value",
    "main_task_name": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDB ListStarRocksDbParameters --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
  db_parameters.[N].is_modifiable
    string    **Definition**
    
    Whether database parameters can be modified when a subtask is added.
    
    **Range**
    
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "db_parameters": [
    {
      "data_type": "String",
      "default_value": "false",
      "description": "Whether to enable shard replication.",
      "param_name": "enable_chunk_level_dump",
      "value_range": "true|false"
    },
    {
      "data_type": "String",
      "default_value": "true",
      "description": "Whether a lock is added when a full snapshot is obtained. The default value is **true**.",
      "param_name": "snapshot_with_lock",
      "value_range": "true|false"
    },
    {
      "data_type": "Integer",
      "default_value": "5000",
      "description": "Timeout interval for batch commit. Data is committed when the timeout interval is reached or the buffer is full.",
      "param_name": "sync_commit_interval_ms",
      "value_range": "1000-60000"
    },
    {
      "data_type": "Integer",
      "default_value": "500000",
      "description": "Maximum number of rows allowed for each commit.",
      "param_name": "max_sync_commit_rows",
      "value_range": "500000-2000000"
    },
    {
      "data_type": "Integer",
      "default_value": "268435456",
      "description": "Maximum number of bytes allowed for each commit.",
      "param_name": "max_sync_commit_bytes",
      "value_range": "10485760-1610612736"
    },
    {
      "data_type": "Integer",
      "default_value": "1",
      "description": "Maximum threads allowed for full synchronization.",
      "param_name": "max_full_sync_task_threads_num",
      "value_range": "1-2"
    },
    {
      "data_type": "Integer",
      "default_value": "0",
      "description": "Maximum number of rows per shard.",
      "param_name": "max_rows_per_chunk",
      "value_range": "0-1000000"
    },
    {
      "data_type": "Integer",
      "default_value": "268435456",
      "description": "Maximum number of bytes per shard.",
      "param_name": "max_bytes_per_chunk",
      "value_range": "33554432-1073741824"
    },
    {
      "data_type": "Integer",
      "default_value": "86400",
      "description": "Binlog retention period, which must be no greater than that of MySQL. The value **0** indicates that the retention period is not limited.",
      "param_name": "binlog_expire_logs_seconds",
      "value_range": "0-604800"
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
