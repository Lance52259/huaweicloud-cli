# ShowDataProgress

This API is used to query data processing rules, including database table mapping information, column information, data filtering information, additional column information, DDL information, and DML information.

- Service: DRS (DRS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/jobs/{{job_id}}/data-processing-rules`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type.
  --job_id
    required    string    path    Task ID.
  --limit
    optional    integer    query    Maximum number of records that can be returned.
  --offset
    optional    integer    query    Offset. The records after this offset will be queried.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DRS ShowDataProgress/v5 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DRS ShowDataProgress/v5 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "job_id": "value",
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
hcloud DRS ShowDataProgress/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data_process_info.[N].filter_conditions.[N].value
    string    Filter condition.
    If **filtering_type** is set to **configConditionalFilter**, **value** is set to **config** by default. 
    If **filtering_type** is set to **contentConditionalFilter**, **value** is set to the filtering condition by default.
    
    Notes:
    Each table has only one verification rule.
    Up to 500 tables can be filtered at a time.
    Standard SQL statements can be used to filter records. Each expression cannot contain packages, functions, variables, or constants specific to a database engine. Enter the part following WHERE in the SQL statement (excluding WHERE and semicolons), for example, sid > 3 and sname like "G %". A maximum of 512 characters are allowed.
    In SQL statements for setting filter criteria, keywords must be enclosed in backquotes, and the value of datatime (including date and time) must be enclosed in single quotation marks, for example, `update` > '2022-07-13 00:00:00' and age >10.
    Filter criteria cannot be configured for large objects, such as CLOB, BLOB, and BYTEA.
    Filtering rules cannot be set for objects whose database names and table names contain newline characters.
    You are not advised to set filter criteria for fields of approximate numeric types, such as FLOAT, DECIMAL, and DOUBLE.
    Do not use fields containing special characters as a filter condition.
    You are not advised to use non-idempotent expressions or functions as data processing conditions, such as SYSTIMESTAMP and SYSDATE, because the returned result may be different each time the function is called.
  data_process_info.[N].filter_conditions.[N].filtering_type
    string    Filter condition type.
    
    contentConditionalFilter: simple condition-based filtering.
    configConditionalFilter: association table filtering.
  data_process_info.[N].is_batch_process
    boolean    The value is **true** for database-level and batch table-level data processing and **false** for single-table data processing.
  data_process_info.[N].add_columns.[N].column_type
    string    Column type.
    Values: **default_value**, **create_time**, **update_time**, **expression**, and **server_database_table**
  data_process_info.[N].add_columns.[N].column_name
    string    Column name.
  data_process_info.[N].add_columns.[N].column_value
    string    Column value.
  data_process_info.[N].add_columns.[N].data_type
    string    Data type of a column.
    Values: **int**, **long**, **varchar(256)**, **varchar(191)**, **datetime**, and **timestamp**
  data_process_info.[N].ddl_operation.{*}
    string    DDL
    operations to be migrated or synchronized in an incremental task. If this parameter is set to **table**,
    DDL operations including CREATE TABLE, ALTER TABLE, DROP TABLE, and RENAME TABLE can be migrated or synchronized.
    If this parameter is left blank, DDL operations cannot be migrated or synchronized.
  data_process_info.[N].dml_operation
    string    DML operations to be migrated or synchronized.
    The value can be:
    **i**: INSERT.
    **u**: UPDATE.
    **d**: DELETE.
    If this parameter is left blank, DML operations cannot be migrated or synchronized in an incremental task.
  data_process_info.[N].db_object_column_info.db_name
    string    Database name.
  data_process_info.[N].db_object_column_info.schema_name
    string    Schema name.
  data_process_info.[N].db_object_column_info.table_name
    string    Table name.
  data_process_info.[N].db_object_column_info.column_infos.[N].column_name
    string    Column name.
  data_process_info.[N].db_object_column_info.column_infos.[N].column_type
    string    Column type.
  data_process_info.[N].db_object_column_info.column_infos.[N].primary_key_or_unique_index
    string    Primary key or unique index.
  data_process_info.[N].db_object_column_info.column_infos.[N].column_mapped_name
    string    Mapped column name.
  data_process_info.[N].db_object_column_info.column_infos.[N].is_filtered
    boolean    Whether the column is filtered.
  data_process_info.[N].db_object_column_info.column_infos.[N].is_partition_key
    boolean    Whether the column is a partition column.
  data_process_info.[N].db_object_column_info.total_count
    integer    Total number of database column records, which is irrelevant to pagination and is used only as a return body parameter.
  data_process_info.[N].db_or_table_rename_rule.prefix_name
    string    Prefix name.
    When **type** is set to **prefixAndSuffix**, this parameter is mandatory, and only a prefix is added to the database table name. If **suffix_name** is also specified, both a prefix and a suffix are added to the database table name.
  data_process_info.[N].db_or_table_rename_rule.suffix_name
    string    Suffix name.
    When **type** is set to **prefixAndSuffix**, this parameter is mandatory, and only a suffix is added to the database table name. If **prefix_name** is also specified, both a prefix and a suffix are added to the database table name.
  data_process_info.[N].db_or_table_rename_rule.type
    string    Database table mapping type.
    **prefixAndSuffix**: prefix, suffix, or prefix and suffix.
  data_process_info.[N].db_object.object_scope
    string    Migration or synchronization object scope. The value can be:
    - all: Migrate or synchronize all objects.
    - database: database-level migration or synchronization.
    - table: table-level migration or synchronization.
  data_process_info.[N].db_object.target_root_db.db_name
    string    Database name.
  data_process_info.[N].db_object.target_root_db.db_encoding
    string    Encoding format. The default value is UTF-8.
  data_process_info.[N].db_object.object_info.{*}.sync_type
    string    Type of the database in real-time synchronization. The value can be one of the following:- config: This parameter is mandatory only when the database is used as an association database in advanced settings for data filtering. In this case, the database and its schemas and tables will not be synchronized to the destination database. The **name** and **all** parameters do not take effect. Enter the associated objects in **schemas** and **tables**. (Note: To synchronize the database-level object, set **sync_type** to **config** for the lower-level object.)
  data_process_info.[N].db_object.object_info.{*}.name
    string    Name of the database in the destination database (database name mapping).
  data_process_info.[N].db_object.object_info.{*}.all
    boolean    Whether to migrate or synchronize the entire database. Notes:1. If data filtering, column filtering, and column mapping are required for schemas, tables, and columns in the database, set this parameter to **false**. Otherwise, set this parameter to **true**.2. If additional columns are required for tables in the database, set this parameter to **true** and enter additional column information in **columns** of table-level objects.3. If the table columns in the database are used as association columns in advanced settings for data filtering, set this parameter to **true**, enter the association column information in **columns**, and enter the configuration criteria in advanced settings for data filtering in **config_conditions**.
  data_process_info.[N].db_object.object_info.{*}.schemas.{*}.sync_type
    string    Type of the schema in real-time synchronization. The value can be one of the following:- config: This parameter is mandatory only when the schema is used as an association schema in advanced settings for data filtering. In this case, the schema and its tables will not be synchronized to the destination database. The **name** and **all** parameters do not take effect. Enter the associated objects in **tables**. (Note: To synchronize the schema-level object, set **sync_type** to **config** for the lower-level object.)
  data_process_info.[N].db_object.object_info.{*}.schemas.{*}.name
    string    Name of the schema in the destination database (schema name mapping).
  data_process_info.[N].db_object.object_info.{*}.schemas.{*}.all
    boolean    Whether to migrate or synchronize the entire schema. Notes:1. If data filtering, column filtering, and column mapping are required for tables and columns in the schema, set this parameter to **false**. Otherwise, set this parameter to **true**.2. If additional columns are required for tables in the schema, set this parameter to **true** and enter additional column information in **columns** of table-level objects.3. If the table columns in the schema are used as association columns in advanced settings for data filtering, set this parameter to **true**, enter the association column information in **columns**, and enter the configuration criteria in advanced settings for data filtering in **config_conditions**.
  data_process_info.[N].db_object.object_info.{*}.schemas.{*}.tables.{*}.sync_type
    string    Type of the table in real-time synchronization. The value can be one of the following:- config: This parameter is mandatory only when the table is used as an association table in advanced settings for data filtering. In this case, the table and its columns will not be synchronized to the destination database. The **name**, **all**, **filtered**, and **filter_conditions** parameters do not take effect. Enter the associated objects in **columns** and the configuration criteria in advanced settings for data filtering in **config_conditions**. (Note: To synchronize the table-level object, set **sync_type** to **config** for the lower-level object.)
  data_process_info.[N].db_object.object_info.{*}.schemas.{*}.tables.{*}.type
    string    Object type. The value can be:
    - table: indicates a table.
    - view: indicates a view.
    - procedure: indicates a stored procedure.
  data_process_info.[N].db_object.object_info.{*}.schemas.{*}.tables.{*}.name
    string    Name of the table in the destination database (table name mapping).
  data_process_info.[N].db_object.object_info.{*}.schemas.{*}.tables.{*}.all
    boolean    Whether to migrate or synchronize the entire table. Notes:1. If column filtering and column mapping are not required for the table, set this parameter to **true**. Otherwise, set this parameter to **false**.2. If additional columns are required for the table, set this parameter to **true** and enter additional column information in **columns**.3. If the table columns are used as association columns in advanced settings for data filtering, set this parameter to **true**, enter the association column information in **columns**, and enter the configuration criteria in advanced settings for data filtering in **config_conditions**.
  data_process_info.[N].db_object.object_info.{*}.schemas.{*}.tables.{*}.db_alias_name
    string    Mapping of database names at the table level in the one-to-many scenario.
  data_process_info.[N].db_object.object_info.{*}.schemas.{*}.tables.{*}.schema_alias_name
    string    Mapping of schema names at the table level in the one-to-many scenario.
  data_process_info.[N].db_object.object_info.{*}.schemas.{*}.tables.{*}.filtered
    boolean    Whether to filter data in the table.
  data_process_info.[N].db_object.object_info.{*}.schemas.{*}.tables.{*}.filter_conditions.[N]
    array<string>    Filtering criteria for the table data. The processing rule value is a SQL statement. The value contains a maximum of 512 characters.
  data_process_info.[N].db_object.object_info.{*}.schemas.{*}.tables.{*}.config_conditions.[N]
    array<string>    Configuration criteria in advanced settings for data filtering of the table. This parameter is mandatory when the table is used as an association table for query. The processing rule value is a SQL statement. The value contains a maximum of 512 characters.
  data_process_info.[N].db_object.object_info.{*}.schemas.{*}.tables.{*}.is_synchronized
    boolean    Whether synchronization has been performed.
  data_process_info.[N].db_object.object_info.{*}.schemas.{*}.tables.{*}.columns.{*}.sync_type
    string    Type of the column in real-time synchronization. The value can be one of the following:- config: This parameter is mandatory only when the column is used as an association column in advanced settings for data filtering. If the column is a primary key column or index column required for optimizing the query, **primary_key_for_data_filtering** or **index_for_data_filtering** is mandatory. (Note: Whether to synchronize the column to the destination database depends on the **filtered** parameter, which is different from the database, schema, and table-level synchronization.)
  data_process_info.[N].db_object.object_info.{*}.schemas.{*}.tables.{*}.columns.{*}.primary_key_for_data_filtering
    string    Whether the column is a primary key column in advanced settings for data filtering. If the column is a primary key column, set this parameter to the column name. Otherwise, leave this parameter blank.
  data_process_info.[N].db_object.object_info.{*}.schemas.{*}.tables.{*}.columns.{*}.index_for_data_filtering
    string    Whether the column is an index column required for optimizing the query. The index is added to the cached data. It does not affect the source table. If the column is an index column in advanced settings for data filtering, this parameter is mandatory. Otherwise, leave this parameter blank.
  data_process_info.[N].db_object.object_info.{*}.schemas.{*}.tables.{*}.columns.{*}.name
    string    Name of the column in the destination database (column name mapping). If the column is an additional column, the value must be the same as the column name in the table-level object.
  data_process_info.[N].db_object.object_info.{*}.schemas.{*}.tables.{*}.columns.{*}.type
    string    Data type of the column.
    Column filtering: Enter the data type of the source column.
    Additional column adding: Enter the data type of the new column. The values and constraints vary depending on the operation type. The value can be:
    - **Default**: The value can be int, long, varchar(256), datetime, or timestamp.
    - **create_time**: The value can be long, datetime, or timestamp.
    - **update_time**: The value can be long, datetime, or timestamp.
    - **Expression**: The value can be varchar (256), and the column value must be concat(__current_database, '@',
    __current_table).
    - **serverName@database@table**: The value can be varchar(256).
  data_process_info.[N].db_object.object_info.{*}.schemas.{*}.tables.{*}.columns.{*}.primary_key_for_column_filtering
    string    Whether the column is a primary key column in column mapping. If the column is a primary key column, set this parameter to PRI. Otherwise, leave this parameter blank.
  data_process_info.[N].db_object.object_info.{*}.schemas.{*}.tables.{*}.columns.{*}.filtered
    boolean    Whether the column is filtered out. This parameter cannot be used together with **additional**. The value can be:
    - true: indicates that the column will be synchronized.
    - false: indicates that the column is filtered out and will not synchronized.
  data_process_info.[N].db_object.object_info.{*}.schemas.{*}.tables.{*}.columns.{*}.additional
    boolean    Whether the column is an additional column. If the column is an additional column, the value of name must be the same as the column name in the table-level object, and this parameter cannot be used together with **filtered**.
  data_process_info.[N].db_object.object_info.{*}.schemas.{*}.tables.{*}.columns.{*}.operation_type
    string    Operation type. The new column is filled with a specific operation type. The value can be one of the following:- **Default**: "operation_type":"ADDITIONALCOLUMN,default_value"- **create_time**: "operation_type":"ADDITIONALCOLUMN,create_time"- **update_time**: "operation_type":"ADDITIONALCOLUMN,update_time"- **Expression**: "operation_type":"ADDITIONALCOLUMN,expression"- **serverName@database@table**: "operation_type":"ADDITIONALCOLUMN,server_database_table"
  data_process_info.[N].db_object.object_info.{*}.schemas.{*}.tables.{*}.columns.{*}.value
    string    Value of the additional column. Constraints:
    - This parameter is mandatory only when operation type is set to **Default** or **serverName@database@table**.
    - When operation type is set to **Expression**, this parameter has a fixed value of concat(__current_database, '@',
    __current_table).
  data_process_info.[N].db_object.object_info.{*}.tables.{*}.sync_type
    string    Type of the table in real-time synchronization. The value can be one of the following:- config: This parameter is mandatory only when the table is used as an association table in advanced settings for data filtering. In this case, the table and its columns will not be synchronized to the destination database. The **name**, **all**, **filtered**, and **filter_conditions** parameters do not take effect. Enter the associated objects in **columns** and the configuration criteria in advanced settings for data filtering in **config_conditions**. (Note: To synchronize the table-level object, set **sync_type** to **config** for the lower-level object.)
  data_process_info.[N].db_object.object_info.{*}.tables.{*}.type
    string    Object type. The value can be:
    - table: indicates a table.
    - view: indicates a view.
    - procedure: indicates a stored procedure.
  data_process_info.[N].db_object.object_info.{*}.tables.{*}.name
    string    Name of the table in the destination database (table name mapping).
  data_process_info.[N].db_object.object_info.{*}.tables.{*}.all
    boolean    Whether to migrate or synchronize the entire table. Notes:1. If column filtering and column mapping are not required for the table, set this parameter to **true**. Otherwise, set this parameter to **false**.2. If additional columns are required for the table, set this parameter to **true** and enter additional column information in **columns**.3. If the table columns are used as association columns in advanced settings for data filtering, set this parameter to **true**, enter the association column information in **columns**, and enter the configuration criteria in advanced settings for data filtering in **config_conditions**.
  data_process_info.[N].db_object.object_info.{*}.tables.{*}.db_alias_name
    string    Mapping of database names at the table level in the one-to-many scenario.
  data_process_info.[N].db_object.object_info.{*}.tables.{*}.schema_alias_name
    string    Mapping of schema names at the table level in the one-to-many scenario.
  data_process_info.[N].db_object.object_info.{*}.tables.{*}.filtered
    boolean    Whether to filter data in the table.
  data_process_info.[N].db_object.object_info.{*}.tables.{*}.filter_conditions.[N]
    array<string>    Filtering criteria for the table data. The processing rule value is a SQL statement. The value contains a maximum of 512 characters.
  data_process_info.[N].db_object.object_info.{*}.tables.{*}.config_conditions.[N]
    array<string>    Configuration criteria in advanced settings for data filtering of the table. This parameter is mandatory when the table is used as an association table for query. The processing rule value is a SQL statement. The value contains a maximum of 512 characters.
  data_process_info.[N].db_object.object_info.{*}.tables.{*}.is_synchronized
    boolean    Whether synchronization has been performed.
  data_process_info.[N].db_object.object_info.{*}.tables.{*}.columns.{*}.sync_type
    string    Type of the column in real-time synchronization. The value can be one of the following:- config: This parameter is mandatory only when the column is used as an association column in advanced settings for data filtering. If the column is a primary key column or index column required for optimizing the query, **primary_key_for_data_filtering** or **index_for_data_filtering** is mandatory. (Note: Whether to synchronize the column to the destination database depends on the **filtered** parameter, which is different from the database, schema, and table-level synchronization.)
  data_process_info.[N].db_object.object_info.{*}.tables.{*}.columns.{*}.primary_key_for_data_filtering
    string    Whether the column is a primary key column in advanced settings for data filtering. If the column is a primary key column, set this parameter to the column name. Otherwise, leave this parameter blank.
  data_process_info.[N].db_object.object_info.{*}.tables.{*}.columns.{*}.index_for_data_filtering
    string    Whether the column is an index column required for optimizing the query. The index is added to the cached data. It does not affect the source table. If the column is an index column in advanced settings for data filtering, this parameter is mandatory. Otherwise, leave this parameter blank.
  data_process_info.[N].db_object.object_info.{*}.tables.{*}.columns.{*}.name
    string    Name of the column in the destination database (column name mapping). If the column is an additional column, the value must be the same as the column name in the table-level object.
  data_process_info.[N].db_object.object_info.{*}.tables.{*}.columns.{*}.type
    string    Data type of the column.
    Column filtering: Enter the data type of the source column.
    Additional column adding: Enter the data type of the new column. The values and constraints vary depending on the operation type. The value can be:
    - **Default**: The value can be int, long, varchar(256), datetime, or timestamp.
    - **create_time**: The value can be long, datetime, or timestamp.
    - **update_time**: The value can be long, datetime, or timestamp.
    - **Expression**: The value can be varchar (256), and the column value must be concat(__current_database, '@',
    __current_table).
    - **serverName@database@table**: The value can be varchar(256).
  data_process_info.[N].db_object.object_info.{*}.tables.{*}.columns.{*}.primary_key_for_column_filtering
    string    Whether the column is a primary key column in column mapping. If the column is a primary key column, set this parameter to PRI. Otherwise, leave this parameter blank.
  data_process_info.[N].db_object.object_info.{*}.tables.{*}.columns.{*}.filtered
    boolean    Whether the column is filtered out. This parameter cannot be used together with **additional**. The value can be:
    - true: indicates that the column will be synchronized.
    - false: indicates that the column is filtered out and will not synchronized.
  data_process_info.[N].db_object.object_info.{*}.tables.{*}.columns.{*}.additional
    boolean    Whether the column is an additional column. If the column is an additional column, the value of name must be the same as the column name in the table-level object, and this parameter cannot be used together with **filtered**.
  data_process_info.[N].db_object.object_info.{*}.tables.{*}.columns.{*}.operation_type
    string    Operation type. The new column is filled with a specific operation type. The value can be one of the following:- **Default**: "operation_type":"ADDITIONALCOLUMN,default_value"- **create_time**: "operation_type":"ADDITIONALCOLUMN,create_time"- **update_time**: "operation_type":"ADDITIONALCOLUMN,update_time"- **Expression**: "operation_type":"ADDITIONALCOLUMN,expression"- **serverName@database@table**: "operation_type":"ADDITIONALCOLUMN,server_database_table"
  data_process_info.[N].db_object.object_info.{*}.tables.{*}.columns.{*}.value
    string    Value of the additional column. Constraints:
    - This parameter is mandatory only when operation type is set to **Default** or **serverName@database@table**.
    - When operation type is set to **Expression**, this parameter has a fixed value of concat(__current_database, '@',
    __current_table).
  data_process_info.[N].db_object.object_info.{*}.total_table_num
    integer    Number of tables in the database. If the number of tables exceeds the threshold, this parameter is not displayed.
  data_process_info.[N].db_object.object_info.{*}.is_synchronized
    boolean    Whether data has been synchronized.
  data_process_info.[N].is_synchronized
    boolean    Whether the rule has been synchronized to the destination database.
  data_process_info.[N].source
    string    Comparison source.
    - **job** indicates the data filtering during synchronization.
    - **compare** indicates the data filtering during comparison.
  data_process_info.[N].process_rule_level
    string    Scope level for data processing rules.
    - **table**: indicates the data filtering during table-level synchronization.
    - **combinations**: indicates a combination set. Operations on multiple tables are performed.
    
    This parameter is mandatory when data filtering rules are verified.
    This parameter is mandatory when data processing rules (such as data filtering and column processing rules) need to be updated.
  count
    integer    Total number of data processing rules.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 1,
  "data_process_info": [
    {
      "add_colums": [
        {
          "column_name": "id",
          "column_type": "ADDITIONALCOLUMN,create_time",
          "column_value": "__create_timestamp",
          "data_type": "long"
        }
      ],
      "db_object": {
        "object_info": {
          "dyh4": {
            "all": false,
            "name": "dyh4",
            "tables": {
              "test1_table1": {
                "all": true,
                "name": "test1_table1",
                "type": "table"
              },
              "test1_table10": {
                "all": true,
                "name": "test1_table10",
                "type": "table"
              },
              "test1_table11": {
                "all": true,
                "name": "test1_table11",
                "type": "table"
              }
            },
            "type": "database"
          }
        },
        "object_scope": "table"
      },
      "db_object_column_info": [
        {
          "column_infos": [
            {
              "column_mapped_name": null,
              "column_name": "ID",
              "column_type": "NUMBER",
              "is_filtered": false,
              "is_partition_key": true,
              "primary_key_or_unique_index": "P"
            },
            {
              "column_mapped_name": "t1",
              "column_name": "C1",
              "column_type": "VARCHAR2",
              "is_filtered": false,
              "is_partition_key": false,
              "primary_key_or_unique_index": null
            },
            {
              "column_mapped_name": null,
              "column_name": "C2",
              "column_type": "VARCHAR2",
              "is_filtered": true,
              "is_partition_key": false,
              "primary_key_or_unique_index": null
            },
            {
              "column_mapped_name": null,
              "column_name": "C1",
              "column_type": "VARCHAR2",
              "is_filtered": false,
              "is_partition_key": false,
              "primary_key_or_unique_index": null
            }
          ],
          "db_name": "testDb",
          "schema_name": "testSchema",
          "table_name": "testTable"
        }
      ],
      "db_or_table_rename_rule": {
        "prefix_name": "test"
      },
      "ddl_operation": {
        "table": "ct,at"
      },
      "dml_operation": "i,u",
      "filter_conditions": [
        {
          "value": "id\u003e1"
        }
      ],
      "is_batch_process": false
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DRS.10000010",
  "error_msg": "Job does not exist, please check job ID."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
