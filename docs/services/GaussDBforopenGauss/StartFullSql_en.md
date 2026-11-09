# StartFullSql

This API is used to enable SQL Explorer. After SQL Explorer is enabled, the Agent on GaussDB instances starts full and continuous SQL statement data collection and periodically stores them in batches in the corresponding log streams of Log Tank Service (LTS).

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/full-sqls/start`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    **Definition**:
    Language.
    **Constraints**:
    N/A
    **Range**:
    - zh-cn 
    - en-us
    
    **Default Value**:
    en-us
  --instance_id
    required    string    path    **Definition**:
    Instance ID, this parameter is the unique identifier for the instance created by the user.
    **Constraints**:
    N/A
    **Range**:
    Can only consist of English letters and numbers, with a length of 36 characters.
    **Default Value**:
    N/A
  --lts_config.log_group_name
    required    string    body    **Definition**:
    LTS log group name.
    **Constraints**:
    The value must match the regular expression ^GROUP_GAUSSDB_APS-[a-zA-Z0-9-_]{32}in(14|20)$.
    **Range**:
    Generally, the value is GROUP_GAUSSDB_APS-<instance-ID>.
    **Default Value**:
    N/A
  --lts_config.log_stream_name
    required    string    body    **Definition**:
    LTS log stream name.
    **Constraints**:
    The value must match the regular expression ^STREAM_APS_FULL_SQL-[a-zA-Z0-9-_]{32}in(14|20)$.
    **Range**:
    Generally, the value is STREAM_APS_FULL_SQL-<instance-ID>.
    **Default Value**:
    N/A
  --save_days
    required    integer    body    **Definition**:
    Maximum number of days for storing full SQL data collected.
    **Constraints**:
    N/A
    **Range**:
    [1, 30]
    **Default Value**:
    N/A
  --storage_mode
    required    string    body    **Definition**:
    Storage type.
    **Constraints**:
    In Huawei Cloud scenarios, only LTS can be used.
    **Range**:
    - LTS：Log Tank Service (LTS).
    
    **Default Value**:
    N/A
  --is_exclude_sys_user
    optional    boolean    body    **Definition**:
    Whether to exclude system users.
    **Constraints**:
    N/A
    **Range**:
    - true：System users are excluded.
    - false：System users are not excluded.
    
    **Default Value**:
    false
  --sql_type_range.[N].category
    optional    string    body    **Definition**:
    Category name of SQL statements.
    **Constraints**:
    - Common SQL statements are classified into six categories. Each category corresponds to a fixed list of SQL statements, which are matched by prefix.
    - In other scenarios, you can use custom categories. You can set the prefixes for SQL statements to be collected as required.
    
    **Range**:
    - all：All SQL statements are collected, regardless of their types.
    - ddl：Only DDL statements are collected, including the following SQL statements:
      CREATE, ALTER, DROP, TRUNCATE, REINDEX, VACUUM, ANALYZE, DECLARE, MOVE, and CLOSE
    - dml：Only DML statements are collected, including the following SQL statements:
      INSERT, UPDATE, DELETE, MERGE, SHOW, EXPLAIN, PREPARE, LOCK, COPY, EXECUTE, and DEALLOCATE
    - dcl：Only DCL statements are collected, including the following SQL statements:
      GRANT, REVOKE, REASSIGN, and SET
    - tcl：Only TCL statements are collected, including the following SQL statements:
      BEGIN, COMMIT, ROLLBACK, START, SAVEPOINT, CHECKPOINT, and RELEASE SAVEPOINT
    - dql：Only DQL statements are collected, including the following SQL statement:
      SELECT
    - custom：Custom statements are collected. Enter the prefixes of the SQL statements to be collected in the prefixes field.
    
    **Default Value**:
    N/A
  --sql_type_range.[N].prefixes.[N]
    optional    array<string>    body    **Definition**:
    Prefixes of SQL statements to be collected for the custom category. The default value is []. During the collection, prefixes are used to match SQL text.
    **Constraints**:
    - This parameter is mandatory and cannot be left empty if category is set to custom.
    - This parameter can be ignored if category is set to another value.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforopenGauss StartFullSql --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforopenGauss StartFullSql --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "is_exclude_sys_user": false,
    "lts_config": {
      "log_group_name": "GROUP_GAUSSDB_APS-9e4e46a450f348e3945872186622cbc2in14",
      "log_stream_name": "STREAM_APS_FULL_SQL-9e4e46a450f348e3945872186622cbc2in14"
    },
    "save_days": 7,
    "sql_type_range": [
      {
        "category": "custom",
        "prefixes": [
          {}
        ]
      }
    ],
    "storage_mode": "LTS"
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
hcloud GaussDBforopenGauss StartFullSql --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 202) fields:

```text
  job_id
    string    **Definition**:
    Job ID.
    **Constraints**:
    N/A
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "job_id": "d3eef567-4be6-424c-860f-75684457bf72"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
