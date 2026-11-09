# UpdateDataProgress

This API is used to update the data processing rules for a specified task.

- Service: DRS (DRS)
- API Version: v5
- Request: `PUT /v5/{{project_id}}/jobs/{{job_id}}/data-processing-rules`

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
  --data_process_info.[N].add_columns.[N].column_name
    optional    string    body    Column name.
  --data_process_info.[N].add_columns.[N].column_type
    optional    string    body    Column type.
    Values: **default_value**, **create_time**, **update_time**, **expression**, and **server_database_table**
  --data_process_info.[N].add_columns.[N].column_value
    optional    string    body    Column value.
  --data_process_info.[N].add_columns.[N].data_type
    optional    string    body    Data type of a column.
    Values: **int**, **long**, **varchar(256)**, **varchar(191)**, **datetime**, and **timestamp**
  --data_process_info.[N].db_object.object_info.{*}.all
    optional    boolean    body    Whether to migrate or synchronize the entire database. Notes:1. If data filtering, column filtering, and column mapping are required for schemas, tables, and columns in the database, set this parameter to **false**. Otherwise, set this parameter to **true**.2. If additional columns are required for tables in the database, set this parameter to **true** and enter additional column information in **columns** of table-level objects.3. If the table columns in the database are used as association columns in advanced settings for data filtering, set this parameter to **true**, enter the association column information in **columns**, and enter the configuration criteria in advanced settings for data filtering in **config_conditions**.
  --data_process_info.[N].db_object.object_info.{*}.is_synchronized
    optional    boolean    body    Whether data has been synchronized.
  --data_process_info.[N].db_object.object_info.{*}.name
    optional    string    body    Name of the database in the destination database (database name mapping).
  --data_process_info.[N].db_object.object_info.{*}.schemas.{*}.all
    optional    boolean    body    Whether to migrate or synchronize the entire schema. Notes:1. If data filtering, column filtering, and column mapping are required for tables and columns in the schema, set this parameter to **false**. Otherwise, set this parameter to **true**.2. If additional columns are required for tables in the schema, set this parameter to **true** and enter additional column information in **columns** of table-level objects.3. If the table columns in the schema are used as association columns in advanced settings for data filtering, set this parameter to **true**, enter the association column information in **columns**, and enter the configuration criteria in advanced settings for data filtering in **config_conditions**.
  --data_process_info.[N].db_object.object_info.{*}.schemas.{*}.name
    optional    string    body    Name of the schema in the destination database (schema name mapping).
  --data_process_info.[N].db_object.object_info.{*}.schemas.{*}.sync_type
    optional    string    body    Type of the schema in real-time synchronization. The value can be one of the following:- config: This parameter is mandatory only when the schema is used as an association schema in advanced settings for data filtering. In this case, the schema and its tables will not be synchronized to the destination database. The **name** and **all** parameters do not take effect. Enter the associated objects in **tables**. (Note: To synchronize the schema-level object, set **sync_type** to **config** for the lower-level object.)
  --data_process_info.[N].db_object.object_info.{*}.schemas.{*}.tables.{*}.all
    optional    boolean    body    Whether to migrate or synchronize the entire table. Notes:1. If column filtering and column mapping are not required for the table, set this parameter to **true**. Otherwise, set this parameter to **false**.2. If additional columns are required for the table, set this parameter to **true** and enter additional column information in **columns**.3. If the table columns are used as association columns in advanced settings for data filtering, set this parameter to **true**, enter the association column information in **columns**, and enter the configuration criteria in advanced settings for data filtering in **config_conditions**.
  --data_process_info.[N].db_object.object_info.{*}.schemas.{*}.tables.{*}.columns.{*}.additional
    optional    boolean    body    Whether the column is an additional column. If the column is an additional column, the value of name must be the same as the column name in the table-level object, and this parameter cannot be used together with **filtered**.
  --data_process_info.[N].db_object.object_info.{*}.schemas.{*}.tables.{*}.columns.{*}.filtered
    optional    boolean    body    Whether the column is filtered out. This parameter cannot be used together with **additional**. The value can be:
    - true: indicates that the column will be synchronized.
    - false: indicates that the column is filtered out and will not synchronized.
  --data_process_info.[N].db_object.object_info.{*}.schemas.{*}.tables.{*}.columns.{*}.index_for_data_filtering
    optional    string    body    Whether the column is an index column required for optimizing the query. The index is added to the cached data. It does not affect the source table. If the column is an index column in advanced settings for data filtering, this parameter is mandatory. Otherwise, leave this parameter blank.
  --data_process_info.[N].db_object.object_info.{*}.schemas.{*}.tables.{*}.columns.{*}.name
    optional    string    body    Name of the column in the destination database (column name mapping). If the column is an additional column, the value must be the same as the column name in the table-level object.
  --data_process_info.[N].db_object.object_info.{*}.schemas.{*}.tables.{*}.columns.{*}.operation_type
    optional    string    body    Operation type. The new column is filled with a specific operation type. The value can be one of the following:- **Default**: "operation_type":"ADDITIONALCOLUMN,default_value"- **create_time**: "operation_type":"ADDITIONALCOLUMN,create_time"- **update_time**: "operation_type":"ADDITIONALCOLUMN,update_time"- **Expression**: "operation_type":"ADDITIONALCOLUMN,expression"- **serverName@database@table**: "operation_type":"ADDITIONALCOLUMN,server_database_table"
  --data_process_info.[N].db_object.object_info.{*}.schemas.{*}.tables.{*}.columns.{*}.primary_key_for_column_filtering
    optional    string    body    Whether the column is a primary key column in column mapping. If the column is a primary key column, set this parameter to PRI. Otherwise, leave this parameter blank.
  --data_process_info.[N].db_object.object_info.{*}.schemas.{*}.tables.{*}.columns.{*}.primary_key_for_data_filtering
    optional    string    body    Whether the column is a primary key column in advanced settings for data filtering. If the column is a primary key column, set this parameter to the column name. Otherwise, leave this parameter blank.
  --data_process_info.[N].db_object.object_info.{*}.schemas.{*}.tables.{*}.columns.{*}.sync_type
    optional    string    body    Type of the column in real-time synchronization. The value can be one of the following:- config: This parameter is mandatory only when the column is used as an association column in advanced settings for data filtering. If the column is a primary key column or index column required for optimizing the query, **primary_key_for_data_filtering** or **index_for_data_filtering** is mandatory. (Note: Whether to synchronize the column to the destination database depends on the **filtered** parameter, which is different from the database, schema, and table-level synchronization.)
  --data_process_info.[N].db_object.object_info.{*}.schemas.{*}.tables.{*}.columns.{*}.type
    optional    string    body    Data type of the column.
    Column filtering: Enter the data type of the source column.
    Additional column adding: Enter the data type of the new column. The values and constraints vary depending on the operation type. The value can be:
    - **Default**: The value can be int, long, varchar(256), datetime, or timestamp.
    - **create_time**: The value can be long, datetime, or timestamp.
    - **update_time**: The value can be long, datetime, or timestamp.
    - **Expression**: The value can be varchar (256), and the column value must be concat(__current_database, '@',
    __current_table).
    - **serverName@database@table**: The value can be varchar(256).
  --data_process_info.[N].db_object.object_info.{*}.schemas.{*}.tables.{*}.columns.{*}.value
    optional    string    body    Value of the additional column. Constraints:
    - This parameter is mandatory only when operation type is set to **Default** or **serverName@database@table**.
    - When operation type is set to **Expression**, this parameter has a fixed value of concat(__current_database, '@',
    __current_table).
  --data_process_info.[N].db_object.object_info.{*}.schemas.{*}.tables.{*}.config_conditions.[N]
    optional    array<string>    body    Configuration criteria in advanced settings for data filtering of the table. This parameter is mandatory when the table is used as an association table for query. The processing rule value is a SQL statement. The value contains a maximum of 512 characters.
  --data_process_info.[N].db_object.object_info.{*}.schemas.{*}.tables.{*}.db_alias_name
    optional    string    body    Mapping of database names at the table level in the one-to-many scenario.
  --data_process_info.[N].db_object.object_info.{*}.schemas.{*}.tables.{*}.filter_conditions.[N]
    optional    array<string>    body    Filtering criteria for the table data. The processing rule value is a SQL statement. The value contains a maximum of 512 characters.
  --data_process_info.[N].db_object.object_info.{*}.schemas.{*}.tables.{*}.filtered
    optional    boolean    body    Whether to filter data in the table.
  --data_process_info.[N].db_object.object_info.{*}.schemas.{*}.tables.{*}.is_synchronized
    optional    boolean    body    Whether synchronization has been performed.
  --data_process_info.[N].db_object.object_info.{*}.schemas.{*}.tables.{*}.name
    optional    string    body    Name of the table in the destination database (table name mapping).
  --data_process_info.[N].db_object.object_info.{*}.schemas.{*}.tables.{*}.schema_alias_name
    optional    string    body    Mapping of schema names at the table level in the one-to-many scenario.
  --data_process_info.[N].db_object.object_info.{*}.schemas.{*}.tables.{*}.sync_type
    optional    string    body    Type of the table in real-time synchronization. The value can be one of the following:- config: This parameter is mandatory only when the table is used as an association table in advanced settings for data filtering. In this case, the table and its columns will not be synchronized to the destination database. The **name**, **all**, **filtered**, and **filter_conditions** parameters do not take effect. Enter the associated objects in **columns** and the configuration criteria in advanced settings for data filtering in **config_conditions**. (Note: To synchronize the table-level object, set **sync_type** to **config** for the lower-level object.)
  --data_process_info.[N].db_object.object_info.{*}.schemas.{*}.tables.{*}.type
    optional    string    body    Object type. The value can be:
    - table: indicates a table.
    - view: indicates a view.
    - procedure: indicates a stored procedure.
  --data_process_info.[N].db_object.object_info.{*}.sync_type
    optional    string    body    Type of the database in real-time synchronization. The value can be one of the following:- config: This parameter is mandatory only when the database is used as an association database in advanced settings for data filtering. In this case, the database and its schemas and tables will not be synchronized to the destination database. The **name** and **all** parameters do not take effect. Enter the associated objects in **schemas** and **tables**. (Note: To synchronize the database-level object, set **sync_type** to **config** for the lower-level object.)
  --data_process_info.[N].db_object.object_info.{*}.tables.{*}.all
    optional    boolean    body    Whether to migrate or synchronize the entire table. Notes:1. If column filtering and column mapping are not required for the table, set this parameter to **true**. Otherwise, set this parameter to **false**.2. If additional columns are required for the table, set this parameter to **true** and enter additional column information in **columns**.3. If the table columns are used as association columns in advanced settings for data filtering, set this parameter to **true**, enter the association column information in **columns**, and enter the configuration criteria in advanced settings for data filtering in **config_conditions**.
  --data_process_info.[N].db_object.object_info.{*}.tables.{*}.columns.{*}.additional
    optional    boolean    body    Whether the column is an additional column. If the column is an additional column, the value of name must be the same as the column name in the table-level object, and this parameter cannot be used together with **filtered**.
  --data_process_info.[N].db_object.object_info.{*}.tables.{*}.columns.{*}.filtered
    optional    boolean    body    Whether the column is filtered out. This parameter cannot be used together with **additional**. The value can be:
    - true: indicates that the column will be synchronized.
    - false: indicates that the column is filtered out and will not synchronized.
  --data_process_info.[N].db_object.object_info.{*}.tables.{*}.columns.{*}.index_for_data_filtering
    optional    string    body    Whether the column is an index column required for optimizing the query. The index is added to the cached data. It does not affect the source table. If the column is an index column in advanced settings for data filtering, this parameter is mandatory. Otherwise, leave this parameter blank.
  --data_process_info.[N].db_object.object_info.{*}.tables.{*}.columns.{*}.name
    optional    string    body    Name of the column in the destination database (column name mapping). If the column is an additional column, the value must be the same as the column name in the table-level object.
  --data_process_info.[N].db_object.object_info.{*}.tables.{*}.columns.{*}.operation_type
    optional    string    body    Operation type. The new column is filled with a specific operation type. The value can be one of the following:- **Default**: "operation_type":"ADDITIONALCOLUMN,default_value"- **create_time**: "operation_type":"ADDITIONALCOLUMN,create_time"- **update_time**: "operation_type":"ADDITIONALCOLUMN,update_time"- **Expression**: "operation_type":"ADDITIONALCOLUMN,expression"- **serverName@database@table**: "operation_type":"ADDITIONALCOLUMN,server_database_table"
  --data_process_info.[N].db_object.object_info.{*}.tables.{*}.columns.{*}.primary_key_for_column_filtering
    optional    string    body    Whether the column is a primary key column in column mapping. If the column is a primary key column, set this parameter to PRI. Otherwise, leave this parameter blank.
  --data_process_info.[N].db_object.object_info.{*}.tables.{*}.columns.{*}.primary_key_for_data_filtering
    optional    string    body    Whether the column is a primary key column in advanced settings for data filtering. If the column is a primary key column, set this parameter to the column name. Otherwise, leave this parameter blank.
  --data_process_info.[N].db_object.object_info.{*}.tables.{*}.columns.{*}.sync_type
    optional    string    body    Type of the column in real-time synchronization. The value can be one of the following:- config: This parameter is mandatory only when the column is used as an association column in advanced settings for data filtering. If the column is a primary key column or index column required for optimizing the query, **primary_key_for_data_filtering** or **index_for_data_filtering** is mandatory. (Note: Whether to synchronize the column to the destination database depends on the **filtered** parameter, which is different from the database, schema, and table-level synchronization.)
  --data_process_info.[N].db_object.object_info.{*}.tables.{*}.columns.{*}.type
    optional    string    body    Data type of the column.
    Column filtering: Enter the data type of the source column.
    Additional column adding: Enter the data type of the new column. The values and constraints vary depending on the operation type. The value can be:
    - **Default**: The value can be int, long, varchar(256), datetime, or timestamp.
    - **create_time**: The value can be long, datetime, or timestamp.
    - **update_time**: The value can be long, datetime, or timestamp.
    - **Expression**: The value can be varchar (256), and the column value must be concat(__current_database, '@',
    __current_table).
    - **serverName@database@table**: The value can be varchar(256).
  --data_process_info.[N].db_object.object_info.{*}.tables.{*}.columns.{*}.value
    optional    string    body    Value of the additional column. Constraints:
    - This parameter is mandatory only when operation type is set to **Default** or **serverName@database@table**.
    - When operation type is set to **Expression**, this parameter has a fixed value of concat(__current_database, '@',
    __current_table).
  --data_process_info.[N].db_object.object_info.{*}.tables.{*}.config_conditions.[N]
    optional    array<string>    body    Configuration criteria in advanced settings for data filtering of the table. This parameter is mandatory when the table is used as an association table for query. The processing rule value is a SQL statement. The value contains a maximum of 512 characters.
  --data_process_info.[N].db_object.object_info.{*}.tables.{*}.db_alias_name
    optional    string    body    Mapping of database names at the table level in the one-to-many scenario.
  --data_process_info.[N].db_object.object_info.{*}.tables.{*}.filter_conditions.[N]
    optional    array<string>    body    Filtering criteria for the table data. The processing rule value is a SQL statement. The value contains a maximum of 512 characters.
  --data_process_info.[N].db_object.object_info.{*}.tables.{*}.filtered
    optional    boolean    body    Whether to filter data in the table.
  --data_process_info.[N].db_object.object_info.{*}.tables.{*}.is_synchronized
    optional    boolean    body    Whether synchronization has been performed.
  --data_process_info.[N].db_object.object_info.{*}.tables.{*}.name
    optional    string    body    Name of the table in the destination database (table name mapping).
  --data_process_info.[N].db_object.object_info.{*}.tables.{*}.schema_alias_name
    optional    string    body    Mapping of schema names at the table level in the one-to-many scenario.
  --data_process_info.[N].db_object.object_info.{*}.tables.{*}.sync_type
    optional    string    body    Type of the table in real-time synchronization. The value can be one of the following:- config: This parameter is mandatory only when the table is used as an association table in advanced settings for data filtering. In this case, the table and its columns will not be synchronized to the destination database. The **name**, **all**, **filtered**, and **filter_conditions** parameters do not take effect. Enter the associated objects in **columns** and the configuration criteria in advanced settings for data filtering in **config_conditions**. (Note: To synchronize the table-level object, set **sync_type** to **config** for the lower-level object.)
  --data_process_info.[N].db_object.object_info.{*}.tables.{*}.type
    optional    string    body    Object type. The value can be:
    - table: indicates a table.
    - view: indicates a view.
    - procedure: indicates a stored procedure.
  --data_process_info.[N].db_object.object_info.{*}.total_table_num
    optional    integer    body    Number of tables in the database. If the number of tables exceeds the threshold, this parameter is not displayed.
  --data_process_info.[N].db_object.object_scope
    optional    string    body    Migration or synchronization object scope. The value can be:
    - all: Migrate or synchronize all objects.
    - database: database-level migration or synchronization.
    - table: table-level migration or synchronization.
  --data_process_info.[N].db_object.target_root_db.db_encoding
    optional    string    body    Encoding format. The default value is UTF-8.
  --data_process_info.[N].db_object.target_root_db.db_name
    optional    string    body    Database name.
  --data_process_info.[N].db_object_column_info.column_infos.[N].column_mapped_name
    optional    string    body    Mapped column name.
  --data_process_info.[N].db_object_column_info.column_infos.[N].column_name
    optional    string    body    Column name.
  --data_process_info.[N].db_object_column_info.column_infos.[N].column_type
    optional    string    body    Column type.
  --data_process_info.[N].db_object_column_info.column_infos.[N].is_filtered
    optional    boolean    body    Whether the column is filtered.
  --data_process_info.[N].db_object_column_info.column_infos.[N].is_partition_key
    optional    boolean    body    Whether the column is a partition column.
  --data_process_info.[N].db_object_column_info.column_infos.[N].primary_key_or_unique_index
    optional    string    body    Primary key or unique index.
  --data_process_info.[N].db_object_column_info.db_name
    optional    string    body    Database name.
  --data_process_info.[N].db_object_column_info.schema_name
    optional    string    body    Schema name.
  --data_process_info.[N].db_object_column_info.table_name
    optional    string    body    Table name.
  --data_process_info.[N].db_object_column_info.total_count
    optional    integer    body    Total number of database column records, which is irrelevant to pagination and is used only as a return body parameter.
  --data_process_info.[N].db_or_table_rename_rule.prefix_name
    optional    string    body    Prefix name.
    When **type** is set to **prefixAndSuffix**, this parameter is mandatory, and only a prefix is added to the database table name. If **suffix_name** is also specified, both a prefix and a suffix are added to the database table name.
  --data_process_info.[N].db_or_table_rename_rule.suffix_name
    optional    string    body    Suffix name.
    When **type** is set to **prefixAndSuffix**, this parameter is mandatory, and only a suffix is added to the database table name. If **prefix_name** is also specified, both a prefix and a suffix are added to the database table name.
  --data_process_info.[N].db_or_table_rename_rule.type
    optional    string    body    Database table mapping type.
    **prefixAndSuffix**: prefix, suffix, or prefix and suffix.
  --data_process_info.[N].ddl_operation.{*}
    optional    string    body    DDL
    operations to be migrated or synchronized in an incremental task. If this parameter is set to **table**,
    DDL operations including CREATE TABLE, ALTER TABLE, DROP TABLE, and RENAME TABLE can be migrated or synchronized.
    If this parameter is left blank, DDL operations cannot be migrated or synchronized.
  --data_process_info.[N].dml_operation
    optional    string    body    DML operations to be migrated or synchronized.
    The value can be:
    **i**: INSERT.
    **u**: UPDATE.
    **d**: DELETE.
    If this parameter is left blank, DML operations cannot be migrated or synchronized in an incremental task.
  --data_process_info.[N].filter_conditions.[N].filtering_type
    optional    string    body    Filter condition type.
    
    contentConditionalFilter: simple condition-based filtering.
    configConditionalFilter: association table filtering.
  --data_process_info.[N].filter_conditions.[N].value
    optional    string    body    Filter condition.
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
  --data_process_info.[N].is_batch_process
    optional    boolean    body    The value is **true** for database-level and batch table-level data processing and **false** for single-table data processing.
  --data_process_info.[N].is_synchronized
    optional    boolean    body    Whether the rule has been synchronized to the destination database.
  --data_process_info.[N].process_rule_level
    optional    string    body    Scope level for data processing rules.
    - **table**: indicates the data filtering during table-level synchronization.
    - **combinations**: indicates a combination set. Operations on multiple tables are performed.
    
    This parameter is mandatory when data filtering rules are verified.
    This parameter is mandatory when data processing rules (such as data filtering and column processing rules) need to be updated.
  --data_process_info.[N].source
    optional    string    body    Comparison source.
    - **job** indicates the data filtering during synchronization.
    - **compare** indicates the data filtering during comparison.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DRS UpdateDataProgress/v5 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DRS UpdateDataProgress/v5 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "data_process_info": [
      {
        "add_columns": [
          {
            "column_name": "string",
            "column_type": "string",
            "column_value": "string",
            "data_type": "string"
          }
        ],
        "db_object": {
          "object_info": {
            "{*}": {
              "all": true,
              "is_synchronized": true,
              "name": "string",
              "schemas": {
                "{*}": {
                  "all": true,
                  "name": "string",
                  "sync_type": "string",
                  "tables": {
                    "{*}": {
                      "all": true,
                      "columns": {
                        "{*}": {
                          "additional": true,
                          "filtered": true,
                          "index_for_data_filtering": "string",
                          "name": "string",
                          "operation_type": "string",
                          "primary_key_for_column_filtering": "string",
                          "primary_key_for_data_filtering": "string",
                          "sync_type": "string",
                          "type": "string",
                          "value": "string"
                        }
                      },
                      "config_conditions": [
                        {}
                      ],
                      "db_alias_name": "string",
                      "filter_conditions": [
                        {}
                      ],
                      "filtered": true,
                      "is_synchronized": true,
                      "name": "string",
                      "schema_alias_name": "string",
                      "sync_type": "string",
                      "type": "table"
                    }
                  }
                }
              },
              "sync_type": "config",
              "tables": {
                "{*}": {
                  "all": true,
                  "columns": {
                    "{*}": {
                      "additional": true,
                      "filtered": true,
                      "index_for_data_filtering": "string",
                      "name": "string",
                      "operation_type": "string",
                      "primary_key_for_column_filtering": "string",
                      "primary_key_for_data_filtering": "string",
                      "sync_type": "string",
                      "type": "string",
                      "value": "string"
                    }
                  },
                  "config_conditions": [
                    {}
                  ],
                  "db_alias_name": "string",
                  "filter_conditions": [
                    {}
                  ],
                  "filtered": true,
                  "is_synchronized": true,
                  "name": "string",
                  "schema_alias_name": "string",
                  "sync_type": "string",
                  "type": "table"
                }
              },
              "total_table_num": 0
            }
          },
          "object_scope": "all",
          "target_root_db": {
            "db_encoding": "utf8",
            "db_name": "ttt"
          }
        },
        "db_object_column_info": {
          "column_infos": [
            {
              "column_mapped_name": "string",
              "column_name": "string",
              "column_type": "string",
              "is_filtered": true,
              "is_partition_key": true,
              "primary_key_or_unique_index": "string"
            }
          ],
          "db_name": "string",
          "schema_name": "string",
          "table_name": "string",
          "total_count": 0
        },
        "db_or_table_rename_rule": {
          "prefix_name": "string",
          "suffix_name": "string",
          "type": "prefixAndSuffix"
        },
        "ddl_operation": {
          "{*}": "value"
        },
        "dml_operation": "string",
        "filter_conditions": [
          {
            "filtering_type": "contentConditionalFilter",
            "value": "string"
          }
        ],
        "is_batch_process": true,
        "is_synchronized": true,
        "process_rule_level": "table",
        "source": "job"
      }
    ]
  },
  "path": {
    "job_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DRS UpdateDataProgress/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 202) fields:

```text
  id
    string    Query result ID.
  status
    string    Query status.
    pending: being processed.
    failed: failed.
    success: successful.
  job_id
    string    Task ID.
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "id": "0eacda0b-9422-4535-8b62-537d1833638b",
  "status": "pending"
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
