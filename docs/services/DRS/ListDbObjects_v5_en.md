# ListDbObjects

This API is used to query database object information.

- Service: DRS (DRS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/jobs/{{job_id}}/db-objects`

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
  --type
    required    string    query    Type of the object information to be queried.
    The value can be:
    - source: Query information about objects in the source database.
    - modified: Query information about the selected objects that are not delivered.
    - synchronized: Query information about synchronized (delivered) objects. This function is used when a task is in the full or incremental phase.
  --db_names
    optional    array<string>    query    Information about a specified database.
  --limit
    optional    integer    query    Maximum number of records that can be returned.
  --offset
    optional    integer    query    Offset. The records after this offset will be queried.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DRS ListDbObjects/v5 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DRS ListDbObjects/v5 --skeleton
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
    "db_names": [
      "value1"
    ],
    "limit": 1,
    "offset": 1,
    "type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DRS ListDbObjects/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  target_root_db.db_name
    string    Database name.
  target_root_db.db_encoding
    string    Encoding format. The default value is UTF-8.
  object_info.{*}.sync_type
    string    Type of the database in real-time synchronization. The value can be one of the following:- config: This parameter is mandatory only when the database is used as an association database in advanced settings for data filtering. In this case, the database and its schemas and tables will not be synchronized to the destination database. The **name** and **all** parameters do not take effect. Enter the associated objects in **schemas** and **tables**. (Note: To synchronize the database-level object, set **sync_type** to **config** for the lower-level object.)
  object_info.{*}.name
    string    Name of the database in the destination database (database name mapping).
  object_info.{*}.all
    boolean    Whether to migrate or synchronize the entire database. Notes:1. If data filtering, column filtering, and column mapping are required for schemas, tables, and columns in the database, set this parameter to **false**. Otherwise, set this parameter to **true**.2. If additional columns are required for tables in the database, set this parameter to **true** and enter additional column information in **columns** of table-level objects.3. If the table columns in the database are used as association columns in advanced settings for data filtering, set this parameter to **true**, enter the association column information in **columns**, and enter the configuration criteria in advanced settings for data filtering in **config_conditions**.
  object_info.{*}.schemas.{*}.sync_type
    string    Type of the schema in real-time synchronization. The value can be one of the following:- config: This parameter is mandatory only when the schema is used as an association schema in advanced settings for data filtering. In this case, the schema and its tables will not be synchronized to the destination database. The **name** and **all** parameters do not take effect. Enter the associated objects in **tables**. (Note: To synchronize the schema-level object, set **sync_type** to **config** for the lower-level object.)
  object_info.{*}.schemas.{*}.name
    string    Name of the schema in the destination database (schema name mapping).
  object_info.{*}.schemas.{*}.all
    boolean    Whether to migrate or synchronize the entire schema. Notes:1. If data filtering, column filtering, and column mapping are required for tables and columns in the schema, set this parameter to **false**. Otherwise, set this parameter to **true**.2. If additional columns are required for tables in the schema, set this parameter to **true** and enter additional column information in **columns** of table-level objects.3. If the table columns in the schema are used as association columns in advanced settings for data filtering, set this parameter to **true**, enter the association column information in **columns**, and enter the configuration criteria in advanced settings for data filtering in **config_conditions**.
  object_info.{*}.schemas.{*}.tables.{*}.sync_type
    string    Type of the table in real-time synchronization. The value can be one of the following:- config: This parameter is mandatory only when the table is used as an association table in advanced settings for data filtering. In this case, the table and its columns will not be synchronized to the destination database. The **name**, **all**, **filtered**, and **filter_conditions** parameters do not take effect. Enter the associated objects in **columns** and the configuration criteria in advanced settings for data filtering in **config_conditions**. (Note: To synchronize the table-level object, set **sync_type** to **config** for the lower-level object.)
  object_info.{*}.schemas.{*}.tables.{*}.type
    string    Object type. The value can be:
    - table: indicates a table.
    - view: indicates a view.
    - procedure: indicates a stored procedure.
  object_info.{*}.schemas.{*}.tables.{*}.name
    string    Name of the table in the destination database (table name mapping).
  object_info.{*}.schemas.{*}.tables.{*}.all
    boolean    Whether to migrate or synchronize the entire table. Notes:1. If column filtering and column mapping are not required for the table, set this parameter to **true**. Otherwise, set this parameter to **false**.2. If additional columns are required for the table, set this parameter to **true** and enter additional column information in **columns**.3. If the table columns are used as association columns in advanced settings for data filtering, set this parameter to **true**, enter the association column information in **columns**, and enter the configuration criteria in advanced settings for data filtering in **config_conditions**.
  object_info.{*}.schemas.{*}.tables.{*}.db_alias_name
    string    Mapping of database names at the table level in the one-to-many scenario.
  object_info.{*}.schemas.{*}.tables.{*}.schema_alias_name
    string    Mapping of schema names at the table level in the one-to-many scenario.
  object_info.{*}.schemas.{*}.tables.{*}.filtered
    boolean    Whether to filter data in the table.
  object_info.{*}.schemas.{*}.tables.{*}.filter_conditions.[N]
    array<string>    Filtering criteria for the table data. The processing rule value is a SQL statement. The value contains a maximum of 512 characters.
  object_info.{*}.schemas.{*}.tables.{*}.config_conditions.[N]
    array<string>    Configuration criteria in advanced settings for data filtering of the table. This parameter is mandatory when the table is used as an association table for query. The processing rule value is a SQL statement. The value contains a maximum of 512 characters.
  object_info.{*}.schemas.{*}.tables.{*}.is_synchronized
    boolean    Whether synchronization has been performed.
  object_info.{*}.schemas.{*}.tables.{*}.columns.{*}.sync_type
    string    Type of the column in real-time synchronization. The value can be one of the following:- config: This parameter is mandatory only when the column is used as an association column in advanced settings for data filtering. If the column is a primary key column or index column required for optimizing the query, **primary_key_for_data_filtering** or **index_for_data_filtering** is mandatory. (Note: Whether to synchronize the column to the destination database depends on the **filtered** parameter, which is different from the database, schema, and table-level synchronization.)
  object_info.{*}.schemas.{*}.tables.{*}.columns.{*}.primary_key_for_data_filtering
    string    Whether the column is a primary key column in advanced settings for data filtering. If the column is a primary key column, set this parameter to the column name. Otherwise, leave this parameter blank.
  object_info.{*}.schemas.{*}.tables.{*}.columns.{*}.index_for_data_filtering
    string    Whether the column is an index column required for optimizing the query. The index is added to the cached data. It does not affect the source table. If the column is an index column in advanced settings for data filtering, this parameter is mandatory. Otherwise, leave this parameter blank.
  object_info.{*}.schemas.{*}.tables.{*}.columns.{*}.name
    string    Name of the column in the destination database (column name mapping). If the column is an additional column, the value must be the same as the column name in the table-level object.
  object_info.{*}.schemas.{*}.tables.{*}.columns.{*}.type
    string    Data type of the column.
    Column filtering: Enter the data type of the source column.
    Additional column adding: Enter the data type of the new column. The values and constraints vary depending on the operation type. The value can be:
    - **Default**: The value can be int, long, varchar(256), datetime, or timestamp.
    - **create_time**: The value can be long, datetime, or timestamp.
    - **update_time**: The value can be long, datetime, or timestamp.
    - **Expression**: The value can be varchar (256), and the column value must be concat(__current_database, '@',
    __current_table).
    - **serverName@database@table**: The value can be varchar(256).
  object_info.{*}.schemas.{*}.tables.{*}.columns.{*}.primary_key_for_column_filtering
    string    Whether the column is a primary key column in column mapping. If the column is a primary key column, set this parameter to PRI. Otherwise, leave this parameter blank.
  object_info.{*}.schemas.{*}.tables.{*}.columns.{*}.filtered
    boolean    Whether the column is filtered out. This parameter cannot be used together with **additional**. The value can be:
    - true: indicates that the column will be synchronized.
    - false: indicates that the column is filtered out and will not synchronized.
  object_info.{*}.schemas.{*}.tables.{*}.columns.{*}.additional
    boolean    Whether the column is an additional column. If the column is an additional column, the value of name must be the same as the column name in the table-level object, and this parameter cannot be used together with **filtered**.
  object_info.{*}.schemas.{*}.tables.{*}.columns.{*}.operation_type
    string    Operation type. The new column is filled with a specific operation type. The value can be one of the following:- **Default**: "operation_type":"ADDITIONALCOLUMN,default_value"- **create_time**: "operation_type":"ADDITIONALCOLUMN,create_time"- **update_time**: "operation_type":"ADDITIONALCOLUMN,update_time"- **Expression**: "operation_type":"ADDITIONALCOLUMN,expression"- **serverName@database@table**: "operation_type":"ADDITIONALCOLUMN,server_database_table"
  object_info.{*}.schemas.{*}.tables.{*}.columns.{*}.value
    string    Value of the additional column. Constraints:
    - This parameter is mandatory only when operation type is set to **Default** or **serverName@database@table**.
    - When operation type is set to **Expression**, this parameter has a fixed value of concat(__current_database, '@',
    __current_table).
  object_info.{*}.tables.{*}.sync_type
    string    Type of the table in real-time synchronization. The value can be one of the following:- config: This parameter is mandatory only when the table is used as an association table in advanced settings for data filtering. In this case, the table and its columns will not be synchronized to the destination database. The **name**, **all**, **filtered**, and **filter_conditions** parameters do not take effect. Enter the associated objects in **columns** and the configuration criteria in advanced settings for data filtering in **config_conditions**. (Note: To synchronize the table-level object, set **sync_type** to **config** for the lower-level object.)
  object_info.{*}.tables.{*}.type
    string    Object type. The value can be:
    - table: indicates a table.
    - view: indicates a view.
    - procedure: indicates a stored procedure.
  object_info.{*}.tables.{*}.name
    string    Name of the table in the destination database (table name mapping).
  object_info.{*}.tables.{*}.all
    boolean    Whether to migrate or synchronize the entire table. Notes:1. If column filtering and column mapping are not required for the table, set this parameter to **true**. Otherwise, set this parameter to **false**.2. If additional columns are required for the table, set this parameter to **true** and enter additional column information in **columns**.3. If the table columns are used as association columns in advanced settings for data filtering, set this parameter to **true**, enter the association column information in **columns**, and enter the configuration criteria in advanced settings for data filtering in **config_conditions**.
  object_info.{*}.tables.{*}.db_alias_name
    string    Mapping of database names at the table level in the one-to-many scenario.
  object_info.{*}.tables.{*}.schema_alias_name
    string    Mapping of schema names at the table level in the one-to-many scenario.
  object_info.{*}.tables.{*}.filtered
    boolean    Whether to filter data in the table.
  object_info.{*}.tables.{*}.filter_conditions.[N]
    array<string>    Filtering criteria for the table data. The processing rule value is a SQL statement. The value contains a maximum of 512 characters.
  object_info.{*}.tables.{*}.config_conditions.[N]
    array<string>    Configuration criteria in advanced settings for data filtering of the table. This parameter is mandatory when the table is used as an association table for query. The processing rule value is a SQL statement. The value contains a maximum of 512 characters.
  object_info.{*}.tables.{*}.is_synchronized
    boolean    Whether synchronization has been performed.
  object_info.{*}.tables.{*}.columns.{*}.sync_type
    string    Type of the column in real-time synchronization. The value can be one of the following:- config: This parameter is mandatory only when the column is used as an association column in advanced settings for data filtering. If the column is a primary key column or index column required for optimizing the query, **primary_key_for_data_filtering** or **index_for_data_filtering** is mandatory. (Note: Whether to synchronize the column to the destination database depends on the **filtered** parameter, which is different from the database, schema, and table-level synchronization.)
  object_info.{*}.tables.{*}.columns.{*}.primary_key_for_data_filtering
    string    Whether the column is a primary key column in advanced settings for data filtering. If the column is a primary key column, set this parameter to the column name. Otherwise, leave this parameter blank.
  object_info.{*}.tables.{*}.columns.{*}.index_for_data_filtering
    string    Whether the column is an index column required for optimizing the query. The index is added to the cached data. It does not affect the source table. If the column is an index column in advanced settings for data filtering, this parameter is mandatory. Otherwise, leave this parameter blank.
  object_info.{*}.tables.{*}.columns.{*}.name
    string    Name of the column in the destination database (column name mapping). If the column is an additional column, the value must be the same as the column name in the table-level object.
  object_info.{*}.tables.{*}.columns.{*}.type
    string    Data type of the column.
    Column filtering: Enter the data type of the source column.
    Additional column adding: Enter the data type of the new column. The values and constraints vary depending on the operation type. The value can be:
    - **Default**: The value can be int, long, varchar(256), datetime, or timestamp.
    - **create_time**: The value can be long, datetime, or timestamp.
    - **update_time**: The value can be long, datetime, or timestamp.
    - **Expression**: The value can be varchar (256), and the column value must be concat(__current_database, '@',
    __current_table).
    - **serverName@database@table**: The value can be varchar(256).
  object_info.{*}.tables.{*}.columns.{*}.primary_key_for_column_filtering
    string    Whether the column is a primary key column in column mapping. If the column is a primary key column, set this parameter to PRI. Otherwise, leave this parameter blank.
  object_info.{*}.tables.{*}.columns.{*}.filtered
    boolean    Whether the column is filtered out. This parameter cannot be used together with **additional**. The value can be:
    - true: indicates that the column will be synchronized.
    - false: indicates that the column is filtered out and will not synchronized.
  object_info.{*}.tables.{*}.columns.{*}.additional
    boolean    Whether the column is an additional column. If the column is an additional column, the value of name must be the same as the column name in the table-level object, and this parameter cannot be used together with **filtered**.
  object_info.{*}.tables.{*}.columns.{*}.operation_type
    string    Operation type. The new column is filled with a specific operation type. The value can be one of the following:- **Default**: "operation_type":"ADDITIONALCOLUMN,default_value"- **create_time**: "operation_type":"ADDITIONALCOLUMN,create_time"- **update_time**: "operation_type":"ADDITIONALCOLUMN,update_time"- **Expression**: "operation_type":"ADDITIONALCOLUMN,expression"- **serverName@database@table**: "operation_type":"ADDITIONALCOLUMN,server_database_table"
  object_info.{*}.tables.{*}.columns.{*}.value
    string    Value of the additional column. Constraints:
    - This parameter is mandatory only when operation type is set to **Default** or **serverName@database@table**.
    - When operation type is set to **Expression**, this parameter has a fixed value of concat(__current_database, '@',
    __current_table).
  object_info.{*}.total_table_num
    integer    Number of tables in the database. If the number of tables exceeds the threshold, this parameter is not displayed.
  object_info.{*}.is_synchronized
    boolean    Whether data has been synchronized.
  max_table_num
    integer    Threshold of the number of tables in a database.
  status
    string    Status of submitting the query of database object information.
  id
    string    Task ID.
  object_scope
    string    Type of the database in real-time synchronization.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "id": "c7debc9c-8e09-4a5d-8dd6-cc44f78jb20r",
  "max_table_num": 50000,
  "object_info": {
    "TEST": {
      "is_synchronized": true,
      "name": "TEST",
      "tables": {
        "TBL_2": {
          "all": true,
          "is_synchronized": true,
          "name": "TBL_2",
          "type": "table"
        }
      },
      "total_table_num": 1
    }
  },
  "object_scope": "table",
  "target_root_db": {
    "db_encoding": "utf8",
    "db_name": "mytest"
  }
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
