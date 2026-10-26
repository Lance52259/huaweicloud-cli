# ListFullSqlSwitches

This API is used to query SQL Explorer status records.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/full-sql-switches`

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
  --limit
    required    integer    query    **Definition**:
    Number of records returned by a query.
    **Constraints**:
    N/A
    **Range**:
    1~1000
    **Default Value**:
    100
  --offset
    required    integer    query    **Definition**:
    Index offset.
    **Constraints**:
    N/A
    **Range**:
    0 ~ 2,147,483,647。
    **Default Value**:
    0: The query starts from the first data record.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforopenGauss ListFullSqlSwitches --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforopenGauss ListFullSqlSwitches --skeleton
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
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDBforopenGauss ListFullSqlSwitches --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_count
    integer    **Definition**:
    Total number of records.
    **Range**:
    N/A
  full_sql_switches.[N].is_open
    boolean    **Definition**:
    Whether SQL Explorer is enabled.
    **Range**:
    - true：enabled.
    - false：disabled.
  full_sql_switches.[N].begin_time
    string    **Definition**:
    Start time of the function status. The format is yyyy-mm-ddThh:mm:ssZ. T is the separator between the calendar and the hourly notation of time. Z indicates the time zone offset.
    **Range**:
    N/A
  full_sql_switches.[N].end_time
    string    **Definition**:
    End time of the function status. The format is yyyy-mm-ddThh:mm:ssZ. T is the separator between the calendar and the hourly notation of time. Z indicates the time zone offset.
    **Range**:
    If the value is null, the function status remains unchanged.
  full_sql_switches.[N].save_days
    integer    **Definition**:
    Maximum number of days for storing full SQL data collected.
    **Range**:
    [1,30]
  full_sql_switches.[N].storage_mode
    string    **Definition**:
    Storage type of full SQL data.
    **Range**:
    - LTS：Log Tank Service (LTS).
  full_sql_switches.[N].lts_config.log_group_name
    string    **Definition**:
    LTS log group name.
    **Range**:
    N/A
  full_sql_switches.[N].lts_config.log_group_id
    string    **Definition**:
    LTS log group ID.
    **Range**:
    N/A
  full_sql_switches.[N].lts_config.group_log_type
    string    **Definition**:
    LTS log stream type.
    **Range**:
    Generally, the value is asp_log, which is identified as a log group dedicated to intelligent O&M.
  full_sql_switches.[N].lts_config.group_ttl_in_days
    integer    **Definition**:
    Maximum number of days for storing data in an LTS log stream.
    **Range**:
    [1,30]
  full_sql_switches.[N].lts_config.log_stream_name
    string    **Definition**:
    LTS log stream name.
    **Range**:
    Generally, the value is STREAM_APS_FULL_SQL-<instance-ID>.
  full_sql_switches.[N].lts_config.log_stream_id
    string    **Definition**:
    LTS log stream ID.
    **Range**:
    N/A
  full_sql_switches.[N].lts_config.stream_log_type
    string    **Definition**:
    LTS log stream type.
    **Range**:
    Generally, the value is full_sql, which is identified as a log stream dedicated for SQL Explorer.
  full_sql_switches.[N].lts_config.stream_ttl_in_days
    integer    **Definition**:
    Maximum number of days for storing data in an LTS log stream.
    **Range**:
    [1,30]
  full_sql_switches.[N].lts_config.stream_structure_config_id
    string    **Definition**:
    ID of the structured configuration for the LTS log stream.
    **Range**:
    N/A
  full_sql_switches.[N].lts_config.stream_index_config_id
    string    **Definition**:
    ID of the index configuration for the LTS log stream.
    **Range**:
    N/A
  full_sql_switches.[N].sql_type_range.[N].category
    string    **Definition**:
    Category name of SQL statements.
    - Common SQL statements are classified into six categories. Each category corresponds to a fixed list of SQL statements, which are matched by prefix.
    - In other scenarios, you can use custom categories. You can set the prefixes for SQL statements to be collected as required.
    
    **Range**:
    - all: All SQL statements are collected, regardless of their types.
    - ddl: Only DDL statements are collected.
    - dml: Only DML statements are collected.
    - dcl: Only DCL statements are collected.
    - tcl: Only TCL statements are collected.
    - dql: Only DQL statements are collected.
    - custom: Custom statements are collected.
  full_sql_switches.[N].sql_type_range.[N].prefixes.[N]
    array<string>    **Definition**:
    Prefixes for matching collected SQL statements in the corresponding SQL statement category.
    This parameter value varies according to SQL statement categories. The mappings are as follows:
    - all：All SQL statements are collected, regardless of their types. This parameter value is as follows:
    [".*"]。
    - ddl：Only DDL statements are collected. This parameter value is as follows:
    ["create", "alter", "drop", "truncate", "reindex", "vacuum", "analyze", "declare", "move", "close"]。
    - dml：Only DML statements are collected. This parameter value is as follows:
    ["insert", "update", "delete", "merge", "show", "explain", "prepare", "lock", "copy", "execute", "deallocate"]。
    - dcl：Only DCL statements are collected. This parameter value is as follows:
    ["grant", "revoke", "reassign", "set"]。
    - tcl：Only TCL statements are collected. This parameter value is as follows:
    ["begin", "commit", "rollback", "start", "savepoint", "checkpoint", "release savepoint"]。
    - dql：Only DQL statements are collected. This parameter value is as follows:
    ["select"]。
    - custom： Custom statements are collected. This parameter value is as follows:
    List of custom SQL statement types when SQL Explorer is enabled.
    
    **Range**:
    N/A
  full_sql_switches.[N].sql_type_range.[N].is_preset
    boolean    **Definition**:
    Whether the SQL statement category is preset.
    **Range**:
    - true：The value of category is all, ddl, dml, dcl, tcl, or dql.
    - false：The value of category is custom.
  full_sql_switches.[N].is_exclude_sys_user
    boolean    **Definition**:
    Whether to exclude system users.
    **Range**:
    - true: System users are excluded.
    - false: System users are not excluded.
  allowed_sql_types.[N].category
    string    **Definition**:
    Category name of SQL statements.
    - Common SQL statements are classified into six categories. Each category corresponds to a fixed list of SQL statements, which are matched by prefix.
    - In other scenarios, you can use custom categories. You can set the prefixes for SQL statements to be collected as required.
    
    **Range**:
    - all: All SQL statements are collected.
    - ddl: Only DDL statements are collected.
    - dml: Only DML statements are collected.
    - dcl: Only DCL statements are collected.
    - tcl: Only TCL statements are collected.
    - dql: Only DQL statements are collected.
    - custom: Custom statements are collected.
  allowed_sql_types.[N].prefixes.[N]
    array<string>    **Definition**:
    Prefixes for matching collected SQL statements in the corresponding SQL statement category.This parameter value varies according to SQL statement categories. The mappings are as follows:
    - all: All SQL statements are collected. This parameter value is as follows:
      [".*"]
    - ddl: Only DDL statements are collected. This parameter value is as follows:
      ["create", "alter", "drop", "truncate", "reindex", "vacuum", "analyze", "declare", "move", "close"]
    - dml: Only DML statements are collected. This parameter value is as follows:
      ["insert", "update", "delete", "merge", "show", "explain", "prepare", "lock", "copy", "execute", "deallocate"]
    - dcl: Only DCL statements are collected. This parameter value is as follows:
      ["grant", "revoke", "reassign", "set"]
    - tcl: Only TCL statements are collected. This parameter value is as follows:
      ["begin", "commit", "rollback", "start", "savepoint", "checkpoint", "release savepoint"]
    - dql: Only DQL statements are collected. This parameter value is as follows:
      ["select"]
    custom: Custom statements are collected. This parameter value is as follows:
    List of custom SQL statement types when SQL Explorer is enabled.
    **Range**:
    N/A
  allowed_sql_types.[N].is_preset
    boolean    **Definition**:
    Whether the SQL statement category is preset.
    **Range**:
    - true: The value of category is all, ddl, dml, dcl, tcl, or dql.
    - false: The value of category is custom.
  allowed_sql_types.[N].is_open
    boolean    **Definition**:
    Whether to enable full SQL.
    **Range**:
    - true: Enabled.
    - false: Disabled.
  allowed_sql_types.[N].begin_time
    string    **Definition**:
    The start time of the switch status duration. The format is "yyyy-mm-ddThh:mm:ssZ". Here, T indicates the beginning of a certain time; Z represents the time zone offset.
    **Range**:
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "full_sql_switchs": [
    {
      "begin_time": "2022-05-09T16:01:10+0800",
      "end_time": "2022-05-08T16:01:10+0800",
      "is_exclude_sys_user": true,
      "is_open": true,
      "lts_config": [
        {
          "group_log_type": "aps_log",
          "group_ttl_in_days": 30,
          "log_group_id": "efef2094-2096-4544-97c3-c91573880cd9",
          "log_group_name": "GROUP_GAUSSDB_APS-9e4e46a450f348e3945872186622cbc2in14",
          "log_stream_id": "d8346087-b578-4c2d-9dd0-8a77f1c2c3ec",
          "log_stream_name": "STREAM_APS_FULL_SQL-9e4e46a450f348e3945872186622cbc2in14",
          "stream_index_config_id": "fc464367-6322-4461-bbad-6c535e597e4e",
          "stream_log_type": "full_sql",
          "stream_structure_config_id": "948b120ea75f49989c5e260b2dca037a_e1cfeba9-b947-4106-87f4-ea18857a036d_fc464367-6322-4461-bbad-6c535e597e4e",
          "stream_ttl_in_days": 30
        }
      ],
      "save_days": 7,
      "sql_type_range": [
        {
          "category": "dml",
          "is_preset": true,
          "prefixes": [
            "insert",
            "update",
            "delete",
            "merge"
          ]
        },
        {
          "category": "dql",
          "is_preset": true,
          "prefixes": [
            "select",
            "show"
          ]
        },
        {
          "category": "custom",
          "is_preset": false,
          "prefixes": [
            "explain"
          ]
        }
      ],
      "storage_mode": "LTS"
    },
    {
      "begin_time": "2022-05-05T16:01:10+0800",
      "end_time": "2022-05-04T16:01:10+0800",
      "is_exclude_sys_user": false,
      "is_open": false,
      "lts_config": null,
      "save_days": null,
      "sql_type_range": [],
      "storage_mode": null
    }
  ],
  "total_count": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
