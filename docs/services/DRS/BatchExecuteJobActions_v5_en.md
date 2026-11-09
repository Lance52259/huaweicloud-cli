# BatchExecuteJobActions

This API is used to batch perform operations on tasks with specified IDs.

- Service: DRS (DRS)
- API Version: v5
- Request: `POST /v5/{{project_id}}/jobs/action`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type.
  --jobs.[N].action_name
    required    string    body    Name of an operation. Values:
    - network: Test the connection to the source or destination database.
    - precheck: Perform a precheck.
    - start: Start a task.
    - stop: Pause a task.
    - restart: Restart a task.
    - reset: Reset a task. The API for performing a pre-check must be called first and the pre-check success rate must be 100%.
    - terminate: Stop the task.
    - skip_precheck: Skip the precheck.
    - create_compare: Create a comparison task.
    - cancel_compare: Cancel a comparison task.
    - column_limit: Filter fields.
    - reload_parameters: Reload task parameters.
    - bind_eip: Bind an EIP.
    - unbind_eip: Unbind an EIP.
    - set_writable: Disable read-only for the destination database.
    - cloud_connection: Test the connectivity of the workload replay from other cloud.
    - set_readonly: Set read-only for the destination database of a DR task.
    - diagnosis: Perform quick diagnosis.
    - start_repair: Start data repair.
    - stop_repair: Stop data repair.
  --jobs.[N].action_params.compare_task_param.compare_task_id
    optional    string    body    This parameter is mandatory for canceling a comparison task.
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].add_columns.[N].column_name
    optional    string    body    Column name.
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].add_columns.[N].column_type
    optional    string    body    Column type.
    Values: **default_value**, **create_time**, **update_time**, **expression**, and **server_database_table**
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].add_columns.[N].column_value
    optional    string    body    Column value.
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].add_columns.[N].data_type
    optional    string    body    Data type of a column.
    Values: **int**, **long**, **varchar(256)**, **varchar(191)**, **datetime**, and **timestamp**
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].db_object.object_info.{*}.all
    optional    boolean    body    Whether to migrate or synchronize the entire database. Notes:1. If data filtering, column filtering, and column mapping are required for schemas, tables, and columns in the database, set this parameter to **false**. Otherwise, set this parameter to **true**.2. If additional columns are required for tables in the database, set this parameter to **true** and enter additional column information in **columns** of table-level objects.3. If the table columns in the database are used as association columns in advanced settings for data filtering, set this parameter to **true**, enter the association column information in **columns**, and enter the configuration criteria in advanced settings for data filtering in **config_conditions**.
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].db_object.object_info.{*}.is_synchronized
    optional    boolean    body    Whether data has been synchronized.
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].db_object.object_info.{*}.name
    optional    string    body    Name of the database in the destination database (database name mapping).
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].db_object.object_info.{*}.schemas.{*}.all
    optional    boolean    body    Whether to migrate or synchronize the entire schema. Notes:1. If data filtering, column filtering, and column mapping are required for tables and columns in the schema, set this parameter to **false**. Otherwise, set this parameter to **true**.2. If additional columns are required for tables in the schema, set this parameter to **true** and enter additional column information in **columns** of table-level objects.3. If the table columns in the schema are used as association columns in advanced settings for data filtering, set this parameter to **true**, enter the association column information in **columns**, and enter the configuration criteria in advanced settings for data filtering in **config_conditions**.
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].db_object.object_info.{*}.schemas.{*}.name
    optional    string    body    Name of the schema in the destination database (schema name mapping).
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].db_object.object_info.{*}.schemas.{*}.sync_type
    optional    string    body    Type of the schema in real-time synchronization. The value can be one of the following:- config: This parameter is mandatory only when the schema is used as an association schema in advanced settings for data filtering. In this case, the schema and its tables will not be synchronized to the destination database. The **name** and **all** parameters do not take effect. Enter the associated objects in **tables**. (Note: To synchronize the schema-level object, set **sync_type** to **config** for the lower-level object.)
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].db_object.object_info.{*}.schemas.{*}.tables.{*}.all
    optional    boolean    body    Whether to migrate or synchronize the entire table. Notes:1. If column filtering and column mapping are not required for the table, set this parameter to **true**. Otherwise, set this parameter to **false**.2. If additional columns are required for the table, set this parameter to **true** and enter additional column information in **columns**.3. If the table columns are used as association columns in advanced settings for data filtering, set this parameter to **true**, enter the association column information in **columns**, and enter the configuration criteria in advanced settings for data filtering in **config_conditions**.
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].db_object.object_info.{*}.schemas.{*}.tables.{*}.columns.{*}.additional
    optional    boolean    body    Whether the column is an additional column. If the column is an additional column, the value of name must be the same as the column name in the table-level object, and this parameter cannot be used together with **filtered**.
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].db_object.object_info.{*}.schemas.{*}.tables.{*}.columns.{*}.filtered
    optional    boolean    body    Whether the column is filtered out. This parameter cannot be used together with **additional**. The value can be:
    - true: indicates that the column will be synchronized.
    - false: indicates that the column is filtered out and will not synchronized.
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].db_object.object_info.{*}.schemas.{*}.tables.{*}.columns.{*}.index_for_data_filtering
    optional    string    body    Whether the column is an index column required for optimizing the query. The index is added to the cached data. It does not affect the source table. If the column is an index column in advanced settings for data filtering, this parameter is mandatory. Otherwise, leave this parameter blank.
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].db_object.object_info.{*}.schemas.{*}.tables.{*}.columns.{*}.name
    optional    string    body    Name of the column in the destination database (column name mapping). If the column is an additional column, the value must be the same as the column name in the table-level object.
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].db_object.object_info.{*}.schemas.{*}.tables.{*}.columns.{*}.operation_type
    optional    string    body    Operation type. The new column is filled with a specific operation type. The value can be one of the following:- **Default**: "operation_type":"ADDITIONALCOLUMN,default_value"- **create_time**: "operation_type":"ADDITIONALCOLUMN,create_time"- **update_time**: "operation_type":"ADDITIONALCOLUMN,update_time"- **Expression**: "operation_type":"ADDITIONALCOLUMN,expression"- **serverName@database@table**: "operation_type":"ADDITIONALCOLUMN,server_database_table"
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].db_object.object_info.{*}.schemas.{*}.tables.{*}.columns.{*}.primary_key_for_column_filtering
    optional    string    body    Whether the column is a primary key column in column mapping. If the column is a primary key column, set this parameter to PRI. Otherwise, leave this parameter blank.
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].db_object.object_info.{*}.schemas.{*}.tables.{*}.columns.{*}.primary_key_for_data_filtering
    optional    string    body    Whether the column is a primary key column in advanced settings for data filtering. If the column is a primary key column, set this parameter to the column name. Otherwise, leave this parameter blank.
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].db_object.object_info.{*}.schemas.{*}.tables.{*}.columns.{*}.sync_type
    optional    string    body    Type of the column in real-time synchronization. The value can be one of the following:- config: This parameter is mandatory only when the column is used as an association column in advanced settings for data filtering. If the column is a primary key column or index column required for optimizing the query, **primary_key_for_data_filtering** or **index_for_data_filtering** is mandatory. (Note: Whether to synchronize the column to the destination database depends on the **filtered** parameter, which is different from the database, schema, and table-level synchronization.)
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].db_object.object_info.{*}.schemas.{*}.tables.{*}.columns.{*}.type
    optional    string    body    Data type of the column.
    Column filtering: Enter the data type of the source column.
    Additional column adding: Enter the data type of the new column. The values and constraints vary depending on the operation type. The value can be:
    - **Default**: The value can be int, long, varchar(256), datetime, or timestamp.
    - **create_time**: The value can be long, datetime, or timestamp.
    - **update_time**: The value can be long, datetime, or timestamp.
    - **Expression**: The value can be varchar (256), and the column value must be concat(__current_database, '@',
    __current_table).
    - **serverName@database@table**: The value can be varchar(256).
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].db_object.object_info.{*}.schemas.{*}.tables.{*}.columns.{*}.value
    optional    string    body    Value of the additional column. Constraints:
    - This parameter is mandatory only when operation type is set to **Default** or **serverName@database@table**.
    - When operation type is set to **Expression**, this parameter has a fixed value of concat(__current_database, '@',
    __current_table).
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].db_object.object_info.{*}.schemas.{*}.tables.{*}.config_conditions.[N]
    optional    array<string>    body    Configuration criteria in advanced settings for data filtering of the table. This parameter is mandatory when the table is used as an association table for query. The processing rule value is a SQL statement. The value contains a maximum of 512 characters.
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].db_object.object_info.{*}.schemas.{*}.tables.{*}.db_alias_name
    optional    string    body    Mapping of database names at the table level in the one-to-many scenario.
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].db_object.object_info.{*}.schemas.{*}.tables.{*}.filter_conditions.[N]
    optional    array<string>    body    Filtering criteria for the table data. The processing rule value is a SQL statement. The value contains a maximum of 512 characters.
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].db_object.object_info.{*}.schemas.{*}.tables.{*}.filtered
    optional    boolean    body    Whether to filter data in the table.
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].db_object.object_info.{*}.schemas.{*}.tables.{*}.is_synchronized
    optional    boolean    body    Whether synchronization has been performed.
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].db_object.object_info.{*}.schemas.{*}.tables.{*}.name
    optional    string    body    Name of the table in the destination database (table name mapping).
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].db_object.object_info.{*}.schemas.{*}.tables.{*}.schema_alias_name
    optional    string    body    Mapping of schema names at the table level in the one-to-many scenario.
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].db_object.object_info.{*}.schemas.{*}.tables.{*}.sync_type
    optional    string    body    Type of the table in real-time synchronization. The value can be one of the following:- config: This parameter is mandatory only when the table is used as an association table in advanced settings for data filtering. In this case, the table and its columns will not be synchronized to the destination database. The **name**, **all**, **filtered**, and **filter_conditions** parameters do not take effect. Enter the associated objects in **columns** and the configuration criteria in advanced settings for data filtering in **config_conditions**. (Note: To synchronize the table-level object, set **sync_type** to **config** for the lower-level object.)
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].db_object.object_info.{*}.schemas.{*}.tables.{*}.type
    optional    string    body    Object type. The value can be:
    - table: indicates a table.
    - view: indicates a view.
    - procedure: indicates a stored procedure.
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].db_object.object_info.{*}.sync_type
    optional    string    body    Type of the database in real-time synchronization. The value can be one of the following:- config: This parameter is mandatory only when the database is used as an association database in advanced settings for data filtering. In this case, the database and its schemas and tables will not be synchronized to the destination database. The **name** and **all** parameters do not take effect. Enter the associated objects in **schemas** and **tables**. (Note: To synchronize the database-level object, set **sync_type** to **config** for the lower-level object.)
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].db_object.object_info.{*}.tables.{*}.all
    optional    boolean    body    Whether to migrate or synchronize the entire table. Notes:1. If column filtering and column mapping are not required for the table, set this parameter to **true**. Otherwise, set this parameter to **false**.2. If additional columns are required for the table, set this parameter to **true** and enter additional column information in **columns**.3. If the table columns are used as association columns in advanced settings for data filtering, set this parameter to **true**, enter the association column information in **columns**, and enter the configuration criteria in advanced settings for data filtering in **config_conditions**.
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].db_object.object_info.{*}.tables.{*}.columns.{*}.additional
    optional    boolean    body    Whether the column is an additional column. If the column is an additional column, the value of name must be the same as the column name in the table-level object, and this parameter cannot be used together with **filtered**.
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].db_object.object_info.{*}.tables.{*}.columns.{*}.filtered
    optional    boolean    body    Whether the column is filtered out. This parameter cannot be used together with **additional**. The value can be:
    - true: indicates that the column will be synchronized.
    - false: indicates that the column is filtered out and will not synchronized.
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].db_object.object_info.{*}.tables.{*}.columns.{*}.index_for_data_filtering
    optional    string    body    Whether the column is an index column required for optimizing the query. The index is added to the cached data. It does not affect the source table. If the column is an index column in advanced settings for data filtering, this parameter is mandatory. Otherwise, leave this parameter blank.
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].db_object.object_info.{*}.tables.{*}.columns.{*}.name
    optional    string    body    Name of the column in the destination database (column name mapping). If the column is an additional column, the value must be the same as the column name in the table-level object.
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].db_object.object_info.{*}.tables.{*}.columns.{*}.operation_type
    optional    string    body    Operation type. The new column is filled with a specific operation type. The value can be one of the following:- **Default**: "operation_type":"ADDITIONALCOLUMN,default_value"- **create_time**: "operation_type":"ADDITIONALCOLUMN,create_time"- **update_time**: "operation_type":"ADDITIONALCOLUMN,update_time"- **Expression**: "operation_type":"ADDITIONALCOLUMN,expression"- **serverName@database@table**: "operation_type":"ADDITIONALCOLUMN,server_database_table"
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].db_object.object_info.{*}.tables.{*}.columns.{*}.primary_key_for_column_filtering
    optional    string    body    Whether the column is a primary key column in column mapping. If the column is a primary key column, set this parameter to PRI. Otherwise, leave this parameter blank.
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].db_object.object_info.{*}.tables.{*}.columns.{*}.primary_key_for_data_filtering
    optional    string    body    Whether the column is a primary key column in advanced settings for data filtering. If the column is a primary key column, set this parameter to the column name. Otherwise, leave this parameter blank.
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].db_object.object_info.{*}.tables.{*}.columns.{*}.sync_type
    optional    string    body    Type of the column in real-time synchronization. The value can be one of the following:- config: This parameter is mandatory only when the column is used as an association column in advanced settings for data filtering. If the column is a primary key column or index column required for optimizing the query, **primary_key_for_data_filtering** or **index_for_data_filtering** is mandatory. (Note: Whether to synchronize the column to the destination database depends on the **filtered** parameter, which is different from the database, schema, and table-level synchronization.)
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].db_object.object_info.{*}.tables.{*}.columns.{*}.type
    optional    string    body    Data type of the column.
    Column filtering: Enter the data type of the source column.
    Additional column adding: Enter the data type of the new column. The values and constraints vary depending on the operation type. The value can be:
    - **Default**: The value can be int, long, varchar(256), datetime, or timestamp.
    - **create_time**: The value can be long, datetime, or timestamp.
    - **update_time**: The value can be long, datetime, or timestamp.
    - **Expression**: The value can be varchar (256), and the column value must be concat(__current_database, '@',
    __current_table).
    - **serverName@database@table**: The value can be varchar(256).
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].db_object.object_info.{*}.tables.{*}.columns.{*}.value
    optional    string    body    Value of the additional column. Constraints:
    - This parameter is mandatory only when operation type is set to **Default** or **serverName@database@table**.
    - When operation type is set to **Expression**, this parameter has a fixed value of concat(__current_database, '@',
    __current_table).
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].db_object.object_info.{*}.tables.{*}.config_conditions.[N]
    optional    array<string>    body    Configuration criteria in advanced settings for data filtering of the table. This parameter is mandatory when the table is used as an association table for query. The processing rule value is a SQL statement. The value contains a maximum of 512 characters.
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].db_object.object_info.{*}.tables.{*}.db_alias_name
    optional    string    body    Mapping of database names at the table level in the one-to-many scenario.
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].db_object.object_info.{*}.tables.{*}.filter_conditions.[N]
    optional    array<string>    body    Filtering criteria for the table data. The processing rule value is a SQL statement. The value contains a maximum of 512 characters.
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].db_object.object_info.{*}.tables.{*}.filtered
    optional    boolean    body    Whether to filter data in the table.
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].db_object.object_info.{*}.tables.{*}.is_synchronized
    optional    boolean    body    Whether synchronization has been performed.
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].db_object.object_info.{*}.tables.{*}.name
    optional    string    body    Name of the table in the destination database (table name mapping).
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].db_object.object_info.{*}.tables.{*}.schema_alias_name
    optional    string    body    Mapping of schema names at the table level in the one-to-many scenario.
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].db_object.object_info.{*}.tables.{*}.sync_type
    optional    string    body    Type of the table in real-time synchronization. The value can be one of the following:- config: This parameter is mandatory only when the table is used as an association table in advanced settings for data filtering. In this case, the table and its columns will not be synchronized to the destination database. The **name**, **all**, **filtered**, and **filter_conditions** parameters do not take effect. Enter the associated objects in **columns** and the configuration criteria in advanced settings for data filtering in **config_conditions**. (Note: To synchronize the table-level object, set **sync_type** to **config** for the lower-level object.)
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].db_object.object_info.{*}.tables.{*}.type
    optional    string    body    Object type. The value can be:
    - table: indicates a table.
    - view: indicates a view.
    - procedure: indicates a stored procedure.
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].db_object.object_info.{*}.total_table_num
    optional    integer    body    Number of tables in the database. If the number of tables exceeds the threshold, this parameter is not displayed.
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].db_object.object_scope
    optional    string    body    Migration or synchronization object scope. The value can be:
    - all: Migrate or synchronize all objects.
    - database: database-level migration or synchronization.
    - table: table-level migration or synchronization.
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].db_object.target_root_db.db_encoding
    optional    string    body    Encoding format. The default value is UTF-8.
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].db_object.target_root_db.db_name
    optional    string    body    Database name.
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].db_object_column_info.column_infos.[N].column_mapped_name
    optional    string    body    Mapped column name.
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].db_object_column_info.column_infos.[N].column_name
    optional    string    body    Column name.
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].db_object_column_info.column_infos.[N].column_type
    optional    string    body    Column type.
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].db_object_column_info.column_infos.[N].is_filtered
    optional    boolean    body    Whether the column is filtered.
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].db_object_column_info.column_infos.[N].is_partition_key
    optional    boolean    body    Whether the column is a partition column.
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].db_object_column_info.column_infos.[N].primary_key_or_unique_index
    optional    string    body    Primary key or unique index.
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].db_object_column_info.db_name
    optional    string    body    Database name.
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].db_object_column_info.schema_name
    optional    string    body    Schema name.
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].db_object_column_info.table_name
    optional    string    body    Table name.
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].db_object_column_info.total_count
    optional    integer    body    Total number of database column records, which is irrelevant to pagination and is used only as a return body parameter.
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].db_or_table_rename_rule.prefix_name
    optional    string    body    Prefix name.
    When **type** is set to **prefixAndSuffix**, this parameter is mandatory, and only a prefix is added to the database table name. If **suffix_name** is also specified, both a prefix and a suffix are added to the database table name.
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].db_or_table_rename_rule.suffix_name
    optional    string    body    Suffix name.
    When **type** is set to **prefixAndSuffix**, this parameter is mandatory, and only a suffix is added to the database table name. If **prefix_name** is also specified, both a prefix and a suffix are added to the database table name.
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].db_or_table_rename_rule.type
    optional    string    body    Database table mapping type.
    **prefixAndSuffix**: prefix, suffix, or prefix and suffix.
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].ddl_operation.{*}
    optional    string    body    DDL
    operations to be migrated or synchronized in an incremental task. If this parameter is set to **table**,
    DDL operations including CREATE TABLE, ALTER TABLE, DROP TABLE, and RENAME TABLE can be migrated or synchronized.
    If this parameter is left blank, DDL operations cannot be migrated or synchronized.
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].dml_operation
    optional    string    body    DML operations to be migrated or synchronized.
    The value can be:
    **i**: INSERT.
    **u**: UPDATE.
    **d**: DELETE.
    If this parameter is left blank, DML operations cannot be migrated or synchronized in an incremental task.
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].filter_conditions.[N].filtering_type
    optional    string    body    Filter condition type.
    
    contentConditionalFilter: simple condition-based filtering.
    configConditionalFilter: association table filtering.
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].filter_conditions.[N].value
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
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].is_batch_process
    optional    boolean    body    The value is **true** for database-level and batch table-level data processing and **false** for single-table data processing.
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].is_synchronized
    optional    boolean    body    Whether the rule has been synchronized to the destination database.
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].process_rule_level
    optional    string    body    Scope level for data processing rules.
    - **table**: indicates the data filtering during table-level synchronization.
    - **combinations**: indicates a combination set. Operations on multiple tables are performed.
    
    This parameter is mandatory when data filtering rules are verified.
    This parameter is mandatory when data processing rules (such as data filtering and column processing rules) need to be updated.
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].source
    optional    string    body    Comparison source.
    - **job** indicates the data filtering during synchronization.
    - **compare** indicates the data filtering during comparison.
  --jobs.[N].action_params.compare_task_param.db_object.{*}.all
    optional    boolean    body    Whether to migrate or synchronize the entire database. Notes:1. If data filtering, column filtering, and column mapping are required for schemas, tables, and columns in the database, set this parameter to **false**. Otherwise, set this parameter to **true**.2. If additional columns are required for tables in the database, set this parameter to **true** and enter additional column information in **columns** of table-level objects.3. If the table columns in the database are used as association columns in advanced settings for data filtering, set this parameter to **true**, enter the association column information in **columns**, and enter the configuration criteria in advanced settings for data filtering in **config_conditions**.
  --jobs.[N].action_params.compare_task_param.db_object.{*}.is_synchronized
    optional    boolean    body    Whether data has been synchronized.
  --jobs.[N].action_params.compare_task_param.db_object.{*}.name
    optional    string    body    Name of the database in the destination database (database name mapping).
  --jobs.[N].action_params.compare_task_param.db_object.{*}.schemas.{*}.all
    optional    boolean    body    Whether to migrate or synchronize the entire schema. Notes:1. If data filtering, column filtering, and column mapping are required for tables and columns in the schema, set this parameter to **false**. Otherwise, set this parameter to **true**.2. If additional columns are required for tables in the schema, set this parameter to **true** and enter additional column information in **columns** of table-level objects.3. If the table columns in the schema are used as association columns in advanced settings for data filtering, set this parameter to **true**, enter the association column information in **columns**, and enter the configuration criteria in advanced settings for data filtering in **config_conditions**.
  --jobs.[N].action_params.compare_task_param.db_object.{*}.schemas.{*}.name
    optional    string    body    Name of the schema in the destination database (schema name mapping).
  --jobs.[N].action_params.compare_task_param.db_object.{*}.schemas.{*}.sync_type
    optional    string    body    Type of the schema in real-time synchronization. The value can be one of the following:- config: This parameter is mandatory only when the schema is used as an association schema in advanced settings for data filtering. In this case, the schema and its tables will not be synchronized to the destination database. The **name** and **all** parameters do not take effect. Enter the associated objects in **tables**. (Note: To synchronize the schema-level object, set **sync_type** to **config** for the lower-level object.)
  --jobs.[N].action_params.compare_task_param.db_object.{*}.schemas.{*}.tables.{*}.all
    optional    boolean    body    Whether to migrate or synchronize the entire table. Notes:1. If column filtering and column mapping are not required for the table, set this parameter to **true**. Otherwise, set this parameter to **false**.2. If additional columns are required for the table, set this parameter to **true** and enter additional column information in **columns**.3. If the table columns are used as association columns in advanced settings for data filtering, set this parameter to **true**, enter the association column information in **columns**, and enter the configuration criteria in advanced settings for data filtering in **config_conditions**.
  --jobs.[N].action_params.compare_task_param.db_object.{*}.schemas.{*}.tables.{*}.columns.{*}.additional
    optional    boolean    body    Whether the column is an additional column. If the column is an additional column, the value of name must be the same as the column name in the table-level object, and this parameter cannot be used together with **filtered**.
  --jobs.[N].action_params.compare_task_param.db_object.{*}.schemas.{*}.tables.{*}.columns.{*}.filtered
    optional    boolean    body    Whether the column is filtered out. This parameter cannot be used together with **additional**. The value can be:
    - true: indicates that the column will be synchronized.
    - false: indicates that the column is filtered out and will not synchronized.
  --jobs.[N].action_params.compare_task_param.db_object.{*}.schemas.{*}.tables.{*}.columns.{*}.index_for_data_filtering
    optional    string    body    Whether the column is an index column required for optimizing the query. The index is added to the cached data. It does not affect the source table. If the column is an index column in advanced settings for data filtering, this parameter is mandatory. Otherwise, leave this parameter blank.
  --jobs.[N].action_params.compare_task_param.db_object.{*}.schemas.{*}.tables.{*}.columns.{*}.name
    optional    string    body    Name of the column in the destination database (column name mapping). If the column is an additional column, the value must be the same as the column name in the table-level object.
  --jobs.[N].action_params.compare_task_param.db_object.{*}.schemas.{*}.tables.{*}.columns.{*}.operation_type
    optional    string    body    Operation type. The new column is filled with a specific operation type. The value can be one of the following:- **Default**: "operation_type":"ADDITIONALCOLUMN,default_value"- **create_time**: "operation_type":"ADDITIONALCOLUMN,create_time"- **update_time**: "operation_type":"ADDITIONALCOLUMN,update_time"- **Expression**: "operation_type":"ADDITIONALCOLUMN,expression"- **serverName@database@table**: "operation_type":"ADDITIONALCOLUMN,server_database_table"
  --jobs.[N].action_params.compare_task_param.db_object.{*}.schemas.{*}.tables.{*}.columns.{*}.primary_key_for_column_filtering
    optional    string    body    Whether the column is a primary key column in column mapping. If the column is a primary key column, set this parameter to PRI. Otherwise, leave this parameter blank.
  --jobs.[N].action_params.compare_task_param.db_object.{*}.schemas.{*}.tables.{*}.columns.{*}.primary_key_for_data_filtering
    optional    string    body    Whether the column is a primary key column in advanced settings for data filtering. If the column is a primary key column, set this parameter to the column name. Otherwise, leave this parameter blank.
  --jobs.[N].action_params.compare_task_param.db_object.{*}.schemas.{*}.tables.{*}.columns.{*}.sync_type
    optional    string    body    Type of the column in real-time synchronization. The value can be one of the following:- config: This parameter is mandatory only when the column is used as an association column in advanced settings for data filtering. If the column is a primary key column or index column required for optimizing the query, **primary_key_for_data_filtering** or **index_for_data_filtering** is mandatory. (Note: Whether to synchronize the column to the destination database depends on the **filtered** parameter, which is different from the database, schema, and table-level synchronization.)
  --jobs.[N].action_params.compare_task_param.db_object.{*}.schemas.{*}.tables.{*}.columns.{*}.type
    optional    string    body    Data type of the column.
    Column filtering: Enter the data type of the source column.
    Additional column adding: Enter the data type of the new column. The values and constraints vary depending on the operation type. The value can be:
    - **Default**: The value can be int, long, varchar(256), datetime, or timestamp.
    - **create_time**: The value can be long, datetime, or timestamp.
    - **update_time**: The value can be long, datetime, or timestamp.
    - **Expression**: The value can be varchar (256), and the column value must be concat(__current_database, '@',
    __current_table).
    - **serverName@database@table**: The value can be varchar(256).
  --jobs.[N].action_params.compare_task_param.db_object.{*}.schemas.{*}.tables.{*}.columns.{*}.value
    optional    string    body    Value of the additional column. Constraints:
    - This parameter is mandatory only when operation type is set to **Default** or **serverName@database@table**.
    - When operation type is set to **Expression**, this parameter has a fixed value of concat(__current_database, '@',
    __current_table).
  --jobs.[N].action_params.compare_task_param.db_object.{*}.schemas.{*}.tables.{*}.config_conditions.[N]
    optional    array<string>    body    Configuration criteria in advanced settings for data filtering of the table. This parameter is mandatory when the table is used as an association table for query. The processing rule value is a SQL statement. The value contains a maximum of 512 characters.
  --jobs.[N].action_params.compare_task_param.db_object.{*}.schemas.{*}.tables.{*}.db_alias_name
    optional    string    body    Mapping of database names at the table level in the one-to-many scenario.
  --jobs.[N].action_params.compare_task_param.db_object.{*}.schemas.{*}.tables.{*}.filter_conditions.[N]
    optional    array<string>    body    Filtering criteria for the table data. The processing rule value is a SQL statement. The value contains a maximum of 512 characters.
  --jobs.[N].action_params.compare_task_param.db_object.{*}.schemas.{*}.tables.{*}.filtered
    optional    boolean    body    Whether to filter data in the table.
  --jobs.[N].action_params.compare_task_param.db_object.{*}.schemas.{*}.tables.{*}.is_synchronized
    optional    boolean    body    Whether synchronization has been performed.
  --jobs.[N].action_params.compare_task_param.db_object.{*}.schemas.{*}.tables.{*}.name
    optional    string    body    Name of the table in the destination database (table name mapping).
  --jobs.[N].action_params.compare_task_param.db_object.{*}.schemas.{*}.tables.{*}.schema_alias_name
    optional    string    body    Mapping of schema names at the table level in the one-to-many scenario.
  --jobs.[N].action_params.compare_task_param.db_object.{*}.schemas.{*}.tables.{*}.sync_type
    optional    string    body    Type of the table in real-time synchronization. The value can be one of the following:- config: This parameter is mandatory only when the table is used as an association table in advanced settings for data filtering. In this case, the table and its columns will not be synchronized to the destination database. The **name**, **all**, **filtered**, and **filter_conditions** parameters do not take effect. Enter the associated objects in **columns** and the configuration criteria in advanced settings for data filtering in **config_conditions**. (Note: To synchronize the table-level object, set **sync_type** to **config** for the lower-level object.)
  --jobs.[N].action_params.compare_task_param.db_object.{*}.schemas.{*}.tables.{*}.type
    optional    string    body    Object type. The value can be:
    - table: indicates a table.
    - view: indicates a view.
    - procedure: indicates a stored procedure.
  --jobs.[N].action_params.compare_task_param.db_object.{*}.sync_type
    optional    string    body    Type of the database in real-time synchronization. The value can be one of the following:- config: This parameter is mandatory only when the database is used as an association database in advanced settings for data filtering. In this case, the database and its schemas and tables will not be synchronized to the destination database. The **name** and **all** parameters do not take effect. Enter the associated objects in **schemas** and **tables**. (Note: To synchronize the database-level object, set **sync_type** to **config** for the lower-level object.)
  --jobs.[N].action_params.compare_task_param.db_object.{*}.tables.{*}.all
    optional    boolean    body    Whether to migrate or synchronize the entire table. Notes:1. If column filtering and column mapping are not required for the table, set this parameter to **true**. Otherwise, set this parameter to **false**.2. If additional columns are required for the table, set this parameter to **true** and enter additional column information in **columns**.3. If the table columns are used as association columns in advanced settings for data filtering, set this parameter to **true**, enter the association column information in **columns**, and enter the configuration criteria in advanced settings for data filtering in **config_conditions**.
  --jobs.[N].action_params.compare_task_param.db_object.{*}.tables.{*}.columns.{*}.additional
    optional    boolean    body    Whether the column is an additional column. If the column is an additional column, the value of name must be the same as the column name in the table-level object, and this parameter cannot be used together with **filtered**.
  --jobs.[N].action_params.compare_task_param.db_object.{*}.tables.{*}.columns.{*}.filtered
    optional    boolean    body    Whether the column is filtered out. This parameter cannot be used together with **additional**. The value can be:
    - true: indicates that the column will be synchronized.
    - false: indicates that the column is filtered out and will not synchronized.
  --jobs.[N].action_params.compare_task_param.db_object.{*}.tables.{*}.columns.{*}.index_for_data_filtering
    optional    string    body    Whether the column is an index column required for optimizing the query. The index is added to the cached data. It does not affect the source table. If the column is an index column in advanced settings for data filtering, this parameter is mandatory. Otherwise, leave this parameter blank.
  --jobs.[N].action_params.compare_task_param.db_object.{*}.tables.{*}.columns.{*}.name
    optional    string    body    Name of the column in the destination database (column name mapping). If the column is an additional column, the value must be the same as the column name in the table-level object.
  --jobs.[N].action_params.compare_task_param.db_object.{*}.tables.{*}.columns.{*}.operation_type
    optional    string    body    Operation type. The new column is filled with a specific operation type. The value can be one of the following:- **Default**: "operation_type":"ADDITIONALCOLUMN,default_value"- **create_time**: "operation_type":"ADDITIONALCOLUMN,create_time"- **update_time**: "operation_type":"ADDITIONALCOLUMN,update_time"- **Expression**: "operation_type":"ADDITIONALCOLUMN,expression"- **serverName@database@table**: "operation_type":"ADDITIONALCOLUMN,server_database_table"
  --jobs.[N].action_params.compare_task_param.db_object.{*}.tables.{*}.columns.{*}.primary_key_for_column_filtering
    optional    string    body    Whether the column is a primary key column in column mapping. If the column is a primary key column, set this parameter to PRI. Otherwise, leave this parameter blank.
  --jobs.[N].action_params.compare_task_param.db_object.{*}.tables.{*}.columns.{*}.primary_key_for_data_filtering
    optional    string    body    Whether the column is a primary key column in advanced settings for data filtering. If the column is a primary key column, set this parameter to the column name. Otherwise, leave this parameter blank.
  --jobs.[N].action_params.compare_task_param.db_object.{*}.tables.{*}.columns.{*}.sync_type
    optional    string    body    Type of the column in real-time synchronization. The value can be one of the following:- config: This parameter is mandatory only when the column is used as an association column in advanced settings for data filtering. If the column is a primary key column or index column required for optimizing the query, **primary_key_for_data_filtering** or **index_for_data_filtering** is mandatory. (Note: Whether to synchronize the column to the destination database depends on the **filtered** parameter, which is different from the database, schema, and table-level synchronization.)
  --jobs.[N].action_params.compare_task_param.db_object.{*}.tables.{*}.columns.{*}.type
    optional    string    body    Data type of the column.
    Column filtering: Enter the data type of the source column.
    Additional column adding: Enter the data type of the new column. The values and constraints vary depending on the operation type. The value can be:
    - **Default**: The value can be int, long, varchar(256), datetime, or timestamp.
    - **create_time**: The value can be long, datetime, or timestamp.
    - **update_time**: The value can be long, datetime, or timestamp.
    - **Expression**: The value can be varchar (256), and the column value must be concat(__current_database, '@',
    __current_table).
    - **serverName@database@table**: The value can be varchar(256).
  --jobs.[N].action_params.compare_task_param.db_object.{*}.tables.{*}.columns.{*}.value
    optional    string    body    Value of the additional column. Constraints:
    - This parameter is mandatory only when operation type is set to **Default** or **serverName@database@table**.
    - When operation type is set to **Expression**, this parameter has a fixed value of concat(__current_database, '@',
    __current_table).
  --jobs.[N].action_params.compare_task_param.db_object.{*}.tables.{*}.config_conditions.[N]
    optional    array<string>    body    Configuration criteria in advanced settings for data filtering of the table. This parameter is mandatory when the table is used as an association table for query. The processing rule value is a SQL statement. The value contains a maximum of 512 characters.
  --jobs.[N].action_params.compare_task_param.db_object.{*}.tables.{*}.db_alias_name
    optional    string    body    Mapping of database names at the table level in the one-to-many scenario.
  --jobs.[N].action_params.compare_task_param.db_object.{*}.tables.{*}.filter_conditions.[N]
    optional    array<string>    body    Filtering criteria for the table data. The processing rule value is a SQL statement. The value contains a maximum of 512 characters.
  --jobs.[N].action_params.compare_task_param.db_object.{*}.tables.{*}.filtered
    optional    boolean    body    Whether to filter data in the table.
  --jobs.[N].action_params.compare_task_param.db_object.{*}.tables.{*}.is_synchronized
    optional    boolean    body    Whether synchronization has been performed.
  --jobs.[N].action_params.compare_task_param.db_object.{*}.tables.{*}.name
    optional    string    body    Name of the table in the destination database (table name mapping).
  --jobs.[N].action_params.compare_task_param.db_object.{*}.tables.{*}.schema_alias_name
    optional    string    body    Mapping of schema names at the table level in the one-to-many scenario.
  --jobs.[N].action_params.compare_task_param.db_object.{*}.tables.{*}.sync_type
    optional    string    body    Type of the table in real-time synchronization. The value can be one of the following:- config: This parameter is mandatory only when the table is used as an association table in advanced settings for data filtering. In this case, the table and its columns will not be synchronized to the destination database. The **name**, **all**, **filtered**, and **filter_conditions** parameters do not take effect. Enter the associated objects in **columns** and the configuration criteria in advanced settings for data filtering in **config_conditions**. (Note: To synchronize the table-level object, set **sync_type** to **config** for the lower-level object.)
  --jobs.[N].action_params.compare_task_param.db_object.{*}.tables.{*}.type
    optional    string    body    Object type. The value can be:
    - table: indicates a table.
    - view: indicates a view.
    - procedure: indicates a stored procedure.
  --jobs.[N].action_params.compare_task_param.db_object.{*}.total_table_num
    optional    integer    body    Number of tables in the database. If the number of tables exceeds the threshold, this parameter is not displayed.
  --jobs.[N].action_params.compare_task_param.option.{*}
    optional    string    body    Comparison policy.
  --jobs.[N].action_params.compare_task_param.start_time
    optional    string    body    Scheduled start time, in timestamp format.
  --jobs.[N].action_params.compare_task_param.type
    optional    string    body    Comparison task mode. The value can be:
    - object: Object-level comparison.
    - lines: Row comparison.
    - contents: Value comparison.
  --jobs.[N].action_params.endpoints.[N].cloud.az_code
    optional    string    body    Name of the AZ where the database is located.
  --jobs.[N].action_params.endpoints.[N].cloud.project_id
    optional    string    body    Project ID of a tenant in a region. For details about how to obtain the project ID, see "Obtaining a Project ID".
  --jobs.[N].action_params.endpoints.[N].cloud.region
    optional    string    body    Specifies the region ID. This parameter is mandatory when the DB instance is a database built on Huawei Cloud ECS or Huawei Cloud database. For details, see "Regions and Endpoints."
    Note: If the region has subprojects, the region ID is a combination of regional project ID and subproject ID, which are combined by an underscore (_), for example, cn-north-4_abc.
  --jobs.[N].action_params.endpoints.[N].config.is_target_readonly
    optional    boolean    body    Whether the destination DB instance can be read-only.- This parameter is valid only when **job_direction** is set to **up** during MySQL migration and DR. In the single-DR scenario, this parameter is mandatory and set to **true** if the current cloud is a standby cloud. If this parameter is not specified, the default value is **true**.
  --jobs.[N].action_params.endpoints.[N].config.node_num
    optional    integer    body    Number of subtasks connected to the source cluster Redis in the scenario of data migration from cluster Redis to GeminiDB Redis. The value ranges from 1 to 16 and cannot be greater than the number of shards in the source cluster Redis database. You are advised to set one subtask to connect to four shards in the source cluster.
  --jobs.[N].action_params.endpoints.[N].customized_dns.dns_ip
    optional    string    body    This API is used to set DNS server IP address.
  --jobs.[N].action_params.endpoints.[N].customized_dns.is_set_dns
    optional    boolean    body    Specifies whether to set your own DNS server.
  --jobs.[N].action_params.endpoints.[N].customized_dns.set_dns_action
    optional    string    body    Behavior of setting your own DNS server.
    - add: Add a customized DNS server IP address.
    - keep: Retain the DNS server IP address.
    - update: Update the customized DNS server IP address. (The update takes effect when the DNS server IP address changes.)
    - recover: Restore the default DNS server IP address. (Restoration may cause domain name resolution failures. Exercise caution when performing this operation.)
  --jobs.[N].action_params.endpoints.[N].db_type
    optional    string    body    Database type. Values:
    - oracle: Oracle.
    - gaussdbv5: GaussDB Distributed.
    - redis: Redis.
    - rediscluster: Redis Cluster.
    - gaussredis: GeminiDB Redis.
    - mysql: MySQL.
  --jobs.[N].action_params.endpoints.[N].endpoint.db_name
    optional    string    body    Database name. Example:
    - oracle: serviceName.orcl.
  --jobs.[N].action_params.endpoints.[N].endpoint.db_password
    optional    string    body    Database password.
  --jobs.[N].action_params.endpoints.[N].endpoint.db_port
    optional    string    body    Database port.
    
    The value is an integer ranging from 1 to 65535.
  --jobs.[N].action_params.endpoints.[N].endpoint.db_user
    optional    string    body    Database username.
  --jobs.[N].action_params.endpoints.[N].endpoint.endpoint_name
    optional    string    body    Database scenario type. The value can be one of the following:
    - oracle: On-premises Oracle database.
    - ecs_oracle: Oracle database built on Huawei Cloud ECS.
    - cloud_gaussdbv5: Huawei Cloud distributed GaussDB database.
    - mysql: MySQL database on other clouds or on-premises.
    - ecs_mysql: MySQL database built on Huawei Cloud ECS.
    - cloud_mysql: Huawei Cloud RDS for MySQL database.
    - redis: On-premises Redis database.
    - ecs_redis: Redis database built on Huawei Cloud ECS.
    - rediscluster: On-premises cluster Redis database.
    - ecs_rediscluster: Cluster Redis database built on Huawei Cloud ECS.
    - cloud_gaussdb_redis: Huawei Cloud GeminiDB Redis.
    - postgresql: On-premises PostgreSQL database.
    - ecs_postgresql: PostgreSQL database built on Huawei Cloud ECS.
    - cloud_postgresql: Huawei Cloud RDS for PostgreSQL database.
    - mongodb: On-premises MongoDB database.
    - ecs_mongodb: MongoDB database built on Huawei Cloud ECS.
    - cloud_mongodb: Huawei Cloud DDS database.
  --jobs.[N].action_params.endpoints.[N].endpoint.id
    optional    string    body    Database information ID.
  --jobs.[N].action_params.endpoints.[N].endpoint.instance_id
    optional    string    body    ID of a Huawei Cloud DB instance.
  --jobs.[N].action_params.endpoints.[N].endpoint.instance_name
    optional    string    body    Name of a Huawei Cloud DB instance.
  --jobs.[N].action_params.endpoints.[N].endpoint.ip
    optional    string    body    Database IP address.Constraints:- If the database is a self-managed MongoDB database, use colons (:) to separate the database IP address and port number, and use commas (,) to separate multiple values. A maximum of three IP addresses or domain names are supported.- If the database is a DDS DB instance, use colons (:) to separate a database IP address and port number, and use commas (,) to separate multiple values.- If the database is a cluster Redis database, enter the IP addresses and port numbers of all shards in the source cluster Redis database. Use colons (:) to separate a database IP address and port number, and use commas (,) to separate multiple values. You are advised to enter the IP address of the slave node of a cluster shard. A maximum of 32 IP addresses or domain names can be entered. Separate multiple values with commas (,).Example:- MySQL: ip- MongoDB: ip:port,ip:port,ip:port- DDS: ip:port,ip:port- Cluster Redis: ip:port,ip:port
  --jobs.[N].action_params.endpoints.[N].endpoint_role
    optional    string    body    DB instance role. The value can be:
    - **so**: indicates the source database.
    - **ta**: indicates the destination database.
  --jobs.[N].action_params.endpoints.[N].endpoint_type
    optional    string    body    DB instance type. The value can be:
    - offline: indicates an on-premises database.
    - ecs: indicates a database built on Huawei Cloud ECSs.
    - cloud: indicates a Huawei Cloud database.
  --jobs.[N].action_params.endpoints.[N].ssl.ssl_cert_check_sum
    optional    string    body    The checksum value of the SSL certificate, which is used for backend verification. This parameter is mandatory for secure connection to the source database.
  --jobs.[N].action_params.endpoints.[N].ssl.ssl_cert_key
    optional    string    body    SSL certificate content, which is encrypted using Base64.
  --jobs.[N].action_params.endpoints.[N].ssl.ssl_cert_name
    optional    string    body    SSL certificate name.
  --jobs.[N].action_params.endpoints.[N].ssl.ssl_cert_password
    optional    string    body    SSL certificate password. This parameter is mandatory if the certificate file name extension is .p12.
  --jobs.[N].action_params.endpoints.[N].ssl.ssl_link
    optional    boolean    body    Whether SSL is enabled. If SSL is enabled, the value of this parameter is **true**.
  --jobs.[N].action_params.endpoints.[N].vpc.security_group_id
    optional    string    body    ID of the security group of the DB instance. To obtain the ID, perform the following steps:
    Method 1: Log in to the VPC console and view the security group ID on the security group details page.
    Method 2: Query the security group ID through the VPC API. For details, see "Querying Security Groups."
  --jobs.[N].action_params.endpoints.[N].vpc.subnet_id
    optional    string    body    ID of the subnet of the DB instance. To obtain the ID, perform the following steps:
    Method 1: Log in to VPC console and click the target subnet on the **Subnets** page. You can view the network ID on the displayed page.
    Method 2: Query the subnet ID through the VPC API. For details, see "Querying Subnets."
  --jobs.[N].action_params.endpoints.[N].vpc.vpc_id
    optional    string    body    ID of the VPC of the DB instance. To obtain the ID, perform the following steps:
    Method 1: Log in to the VPC console and view the VPC ID on the VPC details page.
    Method 2: Query the VPC ID through the VPC API. For details, see "Querying VPCs."
  --jobs.[N].action_params.force_delete
    optional    boolean    body    The value is **true** when the task is forcibly stopped.
  --jobs.[N].action_params.is_auto_create_compare
    optional    boolean    body    Whether to automatically create a comparison task when the task is complete. If this parameter is left blank, the default value **true** is used.
  --jobs.[N].action_params.is_only_init_task
    optional    boolean    body    Specifies whether to initialize a task only. This function is available only to whitelisted users. To use this function, you need to submit a service ticket.
  --jobs.[N].action_params.is_sync_re_edit
    optional    boolean    body    The value is **true** when the editing task is started.
  --jobs.[N].action_params.pause_mode
    optional    string    body    Task pause mode.
  --jobs.[N].action_params.precheck_mode
    optional    string    body    Pre-check mode.
  --jobs.[N].action_params.public_ip_config.id
    optional    string    body    ID of a specified EIP.
  --jobs.[N].action_params.public_ip_config.public_ip
    optional    string    body    Specifying an EIP.
  --jobs.[N].action_params.public_ip_config.type
    optional    string    body    Type of a task with an EIP bound.
    - master/slave.
    - master.
  --jobs.[N].action_params.repair_info.objects.[N].database
    optional    string    body    Database name.
  --jobs.[N].action_params.repair_info.objects.[N].schema
    optional    string    body    Schema name.
  --jobs.[N].action_params.repair_info.objects.[N].table
    optional    string    body    Table name.
  --jobs.[N].action_params.repair_info.query_id
    optional    string    body    ID of a comparison task.
  --jobs.[N].action_params.replay_config.ak
    optional    string    body    AK information of other clouds.
  --jobs.[N].action_params.replay_config.cloud_type
    optional    string    body    Cloud type.
    - **AWSCloud**: AWS Cloud.
    - **TencentCloud**: Tencent Cloud.
    - **AliCloud**: Alibaba Cloud.
  --jobs.[N].action_params.replay_config.db_instance_id
    optional    string    body    Source instance ID.
  --jobs.[N].action_params.replay_config.db_source
    optional    string    body    Source of the source database. The value can be:
    - aws_aurora_mysql: Amazon Aurora MySQL.
    - tencent_tdsql_c: Tencent Cloud TDSQL-C MySQL.
    - ali_rds_mysql: Alibaba Cloud ApsaraDB RDS for MySQL.
  --jobs.[N].action_params.replay_config.region
    optional    string    body    Region name of other clouds.
  --jobs.[N].action_params.replay_config.sk
    optional    string    body    SK information of other clouds.
  --jobs.[N].action_params.replay_config.traffic_source
    optional    string    body    Workload file source.
    - sdk: Download audit logs through third-party cloud APIs.
  --jobs.[N].action_params.skip_precheck_info.skip_reason
    optional    string    body    Reason for skipping the pre-check.
  --jobs.[N].action_params.skip_precheck_info.skipped_precheck_list.[N]
    optional    array<string>    body    Skipped pre-check items.
    **dstDbDiskSize**: whether the available space of the destination database is sufficient
    **MysqlForeignKeyReferentialActionCheck**: whether there are foreign keys containing unsupported reference operations in the source database
    **MysqlSourceMaxAllowedPacketActionChecker**: whether the value of max_allowed_packet in the source database is too small to cause data migration failure
    **checkJobDbObjectInfo**: object selection information check
    **checkRecycleBinConsistent**: recycle bin consistency check
    **dbClockConsistency**: clock consistency check
    **dbGroupConcatMaxLenConsistency**: group_concat_max_len value consistency check
    **dbIsolationLevelConsistency**: transaction isolation level consistency check
    **dbParamConsistency**: whether the structure parameters are consistent
    **dbServerUuidConsistency**: SERVER_UUID value consistency check
    **dbTimeZoneConsistency**: TIME_ZONE value consistency check
    **dstMaxAllowedPacketCheck**: max_allowed_packet parameter of the destination database check
    **gtidFormatCheck**: GTID format check of the MySQL source database
    **innodbStrictModeConsistency**: INNODB_STRICT_MODE value consistency check
    **isUserRequireSslLink**: whether SSL is required
    **mappedNameCheck**: object naming constraint check for the destination database
    **mysqlBlockEncryptionModeInconsistency**: block_encryption_mode value consistency check
    **rdsCreateDefaultPrimaryKeyConsistency**: whether implicit primary key check is enabled for the primary and standby databases
    **sourceCheckDynamicMasking**: data masking check for the source database
    **sourceEncryptTableActionChecker**: encrypted table check for the source database
    **sqlModeConsistency**: SQL_MODE value consistency check
    **sqlModeNoEngine**: NO_ENGINE value check in SQL_MODE of the destination database
    **srcBinlogFormatCheck**: binlog format check for the source database
    **srcBinlogRowImageCheck**: binlog_row_image check for the source database
    **srcDbBinlogExpireLogsDays**: ExpireLogsDays check for the source database
    **srcDbBinlogIsOff**: whether the binary log of the source database is enabled
    **srcDbExistUnsupportEngineTable**: whether the source database tables use storage engines not supported by the destination database
    **srcDbIndexKeyLength**: index column length check in the source database
    **srcDbIsStandbyTaurus**: whether the source database is a TaurusDB standby database
    **srcDbNameContainsUnsupportedSymbols**: whether the source database name is valid
    **srcDbServerIdCheck**: server_id check for the source database
    **srcDstTableNameCaseSensitiveCheck**: case sensitivity check of table names in the source and destination databases
    **srcGtidStatusCheck**: GTID status check of the source database
    **srcHasLargeColumnTypeCheck**: whether there are tables containing longtext or longblob fields in synchronized objects
    **srcIdentifierWithBreakCheck**: whether the source table structure contains newline characters
    **srcTableNameContainsNonAscii**: whether the source database contains table names with non-ASCII characters
    **srcTriggerAndEventCheck**: whether the source database contains triggers or events
    **srclogSlaveUpdatesCheck**: slave_updates_check check for the source database
    **targetCheckDynamicMasking**: data masking check for the destination database
    **targetGtidStatusCheck**: GTID status check of the destination database
    **tenantDbActionCheck**: multi-tenancy check
    **userSelectObjectsCheck**: synchronization object pre-check
    **dstStatusCheck**: whether the destination DB instance is available
    **dstDbPrivilegesIsEnough**: whether the destination database user has sufficient permissions
    **dstDbVersionSupport**: whether the destination database version is supported
    **srcDbVersionSupport**: whether the source database version is supported
    **dstDbConnection**: whether the destination database is connected
    **srcDbConnection**: whether the source database is connected
    **checkEmptyDstDb**: whether the destination database is empty
    **srcDbPrivilegesIsEnoughForIncre**: whether the source database user has sufficient permissions for incremental migration
    **srcHasNoPkTableWhenTgtHasInvisiblePk**: whether the source database contains tables without primary keys
    **userPrivilegeIsEnoughForDefiner**: whether the database user has required permissions to migrate definer
  --jobs.[N].action_params.start_time
    optional    string    body    Scheduled start time of a task.
  --jobs.[N].job_id
    optional    string    body    Task ID. This parameter is mandatory for batch operations. In the multi-task scenario, this parameter is set to the value of master_job_id returned by the parent task details.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DRS BatchExecuteJobActions/v5 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DRS BatchExecuteJobActions/v5 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "jobs": [
      {
        "action_name": "network",
        "action_params": {
          "compare_task_param": {
            "compare_task_id": "string",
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
            ],
            "db_object": {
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
            "option": {
              "{*}": "value"
            },
            "start_time": "string",
            "type": "object"
          },
          "endpoints": [
            {
              "cloud": {
                "az_code": "cn-north-4a: CN North-Beijing4, AZ1",
                "project_id": "054ba152d480d55b2f5dc0069e7ddef0",
                "region": "cn-north-4: CN North-Beijing4, cn-east-3: CN East-Shanghai1, cn-south-1: CN South-Guangzhou"
              },
              "config": {
                "is_target_readonly": true,
                "node_num": 0
              },
              "customized_dns": {
                "dns_ip": "string",
                "is_set_dns": true,
                "set_dns_action": "add"
              },
              "db_type": "oracle",
              "endpoint": {
                "db_name": "string",
                "db_password": "******",
                "db_port": "3306",
                "db_user": "root",
                "endpoint_name": "oracle",
                "id": "string",
                "instance_id": "string",
                "instance_name": "string",
                "ip": "MySQL: ip; MongoDB: ip:port,ip:port,ip:port; DDS: ip:port,ip:port; Cluster Redis: ip:port,ip:port"
              },
              "endpoint_role": "so",
              "endpoint_type": "offline",
              "ssl": {
                "ssl_cert_check_sum": "string",
                "ssl_cert_key": "string",
                "ssl_cert_name": "string",
                "ssl_cert_password": "string",
                "ssl_link": true
              },
              "vpc": {
                "security_group_id": "2a1f7fc8-3307-42a7-aa6f-42c8b9b8f8c5",
                "subnet_id": "54886391-4bf0-443a-8145-e2bfacfdf5ca",
                "vpc_id": "ab155e40-35f2-4463-b22b-c67a56e2fbb9"
              }
            }
          ],
          "force_delete": true,
          "is_auto_create_compare": true,
          "is_only_init_task": true,
          "is_sync_re_edit": true,
          "pause_mode": "string",
          "precheck_mode": "string",
          "public_ip_config": {
            "id": "string",
            "public_ip": "string",
            "type": "master"
          },
          "repair_info": {
            "objects": [
              {
                "database": "string",
                "schema": "string",
                "table": "string"
              }
            ],
            "query_id": "string"
          },
          "replay_config": {
            "ak": "string",
            "cloud_type": "AWSCloud",
            "db_instance_id": "string",
            "db_source": "aws_aurora_mysql",
            "region": "string",
            "sk": "string",
            "traffic_source": "string"
          },
          "skip_precheck_info": {
            "skip_reason": "string",
            "skipped_precheck_list": [
              {}
            ]
          },
          "start_time": "string"
        },
        "job_id": "string"
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DRS BatchExecuteJobActions/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  jobs.[N]
    array<string>    Response body for operating a task.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "jobs": [
    {
      "id": "c7debc9c-8e09-4a5d-8dd6-cc44f78jb20r",
      "name": "DRS-1234",
      "status": "Success"
    },
    {
      "error_code": "DRS.10020102",
      "error_msg": "Job does not exist, please check job ID",
      "id": "dc6016cf-f3b6-4c2d-b4d7-5084b0fjb20r",
      "name": "DRS-2345",
      "status": "Failed"
    }
  ]
}
```
### Successful response example (HTTP 202)

```json
{
  "jobs": [
    {
      "id": "c7debc9c-8e09-4a5d-8dd6-cc44f78jb20r",
      "name": "DRS-1234",
      "query_id": "7debc9c-8e09-4a5d-8dd6-cc44f45566"
    },
    {
      "id": "dc6016cf-f3b6-4c2d-b4d7-5084b0fjb20r",
      "name": "DRS-2345",
      "query_id": "7debc9c-8e09-4a5d-8dd6-cc44f45566"
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DRS.10000001",
  "error_msg": "Failed."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
