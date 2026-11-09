# UpdateBatchAsyncJobs

This API is used to update details about the tasks created asynchronously in batches with a specified ID.

- Service: DRS (DRS)
- API Version: v5
- Request: `PUT /v5/{{project_id}}/batch-async-jobs/{{async_job_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type.
  --async_job_id
    required    string    path    ID of the tasks created asynchronously in batches, which is returned by the API for asynchronously creating tasks in batches.
  --jobs.[N].type
    required    string    body    Type of the task details to be updated with a specified ID.
    
    Scenario 1: If you update details about a single task, the value can be:
    - name: Update the task name.
    - description: Update the task description.
    - re_create: Recreate a task if VM resources of the task are deleted three days after it is in the Configuration state.
    - expired_days: Update the number of days after which an abnormal task is automatically stopped.
    - notify: Update task exception notification information.
    
    Scenario 2: If you update details about tasks asynchronously created in batches, the value can be:
    - all: Specify all parameters for updating the tasks asynchronously created in batches if parameter verification fails.
    - network: Update the source or destination database information about the tasks asynchronously created in batches if the connection testing fails.
    - policy: Update the policy configuration of the tasks asynchronously created in batches.
    - db_object: Update the object information about the tasks asynchronously created in batches.
    - precheck: Perform the pre-check again for the tasks asynchronously created in batches.
  --jobs.[N].params.alarm_notify.alarm_to_user
    optional    boolean    body    Whether to notify users of alarms.
  --jobs.[N].params.alarm_notify.delay_time
    optional    integer    body    Delay threshold, in seconds. The value can be one of the following:- Minimum value: 1- Maximum value: 3600- Default value: 0- Note:1. A synchronization delay is a time difference (in seconds) of synchronization between the source and destination databases.2. If the delay exceeds a specified value and lasts for six minutes, DRS will send notifications to the specified recipients. In the early stages of an incremental migration, more delay is normal because more data is waiting to be synchronized. In this situation, no notifications will be sent.3. This option is available only for full+incremental tasks.
  --jobs.[N].params.alarm_notify.rpo_delay
    optional    integer    body    RPO delay threshold, in seconds. The value can be one of the following:- Minimum value: 1- Maximum value: 3600- Default value: 0- Note:If the RPO synchronization delay between the service database and DRS instance exceeds the threshold you specify for more than 6 minutes, DRS will notify specified recipients. In the early stages of an incremental DR, more delay is normal because more data is waiting to be synchronized. In this situation, no notifications will be sent.
  --jobs.[N].params.alarm_notify.rto_delay
    optional    integer    body    RTO delay threshold, in seconds. The value can be:
    - Minimum value: 1
    - Maximum value: 3600
    - Default value: 0
    - Note:
    If the RTO synchronization delay between the DRS instance and DR database exceeds the threshold you specify for more than 6 minutes, DRS will notify specified recipients.
  --jobs.[N].params.alarm_notify.topic_urn
    optional    string    body    SMN topic URN.
  --jobs.[N].params.base_info.charging_mode
    optional    string    body    Billing mode. The default value is Pay-per-use. The value can be:
    - period: yearly/monthly billing.
    - on_demand: pay-per-use billing.
  --jobs.[N].params.base_info.description
    optional    string    body    Task description.
    The task description can contain a maximum of 256 characters and cannot contain the following special characters: !<>'&"\
  --jobs.[N].params.base_info.engine_type
    optional    string    body    Engine type. Values:
    - oracle-to-gaussdbv5: Data synchronization from Oracle to GaussDB Distributed.
    - redis-to-gaussredis: Data migration from Redis to GeminiDB Redis.
    - rediscluster-to-gaussredis: Data migration from Redis Cluster to GeminiDB Redis.
    - mysql-to-mysql: Data synchronization from MySQL to MySQL.
  --jobs.[N].params.base_info.enterprise_project_id
    optional    string    body    Enterprise project ID.
    The default value is "0", indicating the default enterprise project.
  --jobs.[N].params.base_info.expired_days
    optional    string    body    Number of days after which an abnormal task automatically stops. The unit is day. The value ranges from 14 to 100. If this parameter is not transferred, the default value is **14*.
  --jobs.[N].params.base_info.is_open_fast_clean
    optional    boolean    body    Specifies whether to enable binlog clearing for RDS for MySQL/MariaDB.
  --jobs.[N].params.base_info.job_direction
    optional    string    body    Migration direction. The value can be:
    - **up**: to-the-cloud scenarios and DR scenarios where the current cloud is the standby.
    - **down**: out-of-cloud scenarios and DR scenarios where the current cloud is the active.
    - **non-dbs**: self-built databases.
  --jobs.[N].params.base_info.job_type
    optional    string    body    Task scenario. The value can be:
    - **migration**: real-time migration.
    - **sync**: real-time synchronization.
    - **cloudDataGuard**: real-time disaster recovery.
  --jobs.[N].params.base_info.multi_write
    optional    boolean    body    Whether the DR type is dual-active. Notes:
    - This parameter is mandatory when **job_type** is set to **cloudDataGuard**. If the DR type is dual-active, the value of **multi_write** is **true**. Otherwise, the value is **false**.
    - If **job_type** is set to other values, **multi_write** is optional.
  --jobs.[N].params.base_info.name
    optional    string    body    Task name.
    The task name can be 4 to 50 characters in length. It is case-insensitive and can contain only letters, digits, hyphens (-), and underscores (_).
    - Minimum length: 4
    - Maximum length: 50
  --jobs.[N].params.base_info.net_type
    optional    string    body    Network type. The value can be:
    - eip: public network.
    - vpc: VPC network. The VPC network is not available in DR scenarios.
    - vpn: VPN and Direct Connect.
  --jobs.[N].params.base_info.start_time
    optional    string    body    Scheduled start time of a task.
  --jobs.[N].params.base_info.tags.[N].key
    optional    string    body    Tag key.
    The value can contain a maximum of 36 characters, including letters, digits, underscores (_), and hyphens (-).
  --jobs.[N].params.base_info.tags.[N].value
    optional    string    body    The tag value. A tag value can contain letters, digits, spaces, and any of the following characters: _.:/=+-@
  --jobs.[N].params.base_info.task_type
    optional    string    body    Migration type. The value can be:
    - **FULL_TRANS**: full migration.
    - **FULL_INCR_TRANS**: full+incremental migration.
    - **INCR_TRANS**: incremental migration.
  --jobs.[N].params.db_object.object_info.{*}.all
    optional    boolean    body    Whether to migrate or synchronize the entire database. Notes:1. If data filtering, column filtering, and column mapping are required for schemas, tables, and columns in the database, set this parameter to **false**. Otherwise, set this parameter to **true**.2. If additional columns are required for tables in the database, set this parameter to **true** and enter additional column information in **columns** of table-level objects.3. If the table columns in the database are used as association columns in advanced settings for data filtering, set this parameter to **true**, enter the association column information in **columns**, and enter the configuration criteria in advanced settings for data filtering in **config_conditions**.
  --jobs.[N].params.db_object.object_info.{*}.is_synchronized
    optional    boolean    body    Whether data has been synchronized.
  --jobs.[N].params.db_object.object_info.{*}.name
    optional    string    body    Name of the database in the destination database (database name mapping).
  --jobs.[N].params.db_object.object_info.{*}.schemas.{*}.all
    optional    boolean    body    Whether to migrate or synchronize the entire schema. Notes:1. If data filtering, column filtering, and column mapping are required for tables and columns in the schema, set this parameter to **false**. Otherwise, set this parameter to **true**.2. If additional columns are required for tables in the schema, set this parameter to **true** and enter additional column information in **columns** of table-level objects.3. If the table columns in the schema are used as association columns in advanced settings for data filtering, set this parameter to **true**, enter the association column information in **columns**, and enter the configuration criteria in advanced settings for data filtering in **config_conditions**.
  --jobs.[N].params.db_object.object_info.{*}.schemas.{*}.name
    optional    string    body    Name of the schema in the destination database (schema name mapping).
  --jobs.[N].params.db_object.object_info.{*}.schemas.{*}.sync_type
    optional    string    body    Type of the schema in real-time synchronization. The value can be one of the following:- config: This parameter is mandatory only when the schema is used as an association schema in advanced settings for data filtering. In this case, the schema and its tables will not be synchronized to the destination database. The **name** and **all** parameters do not take effect. Enter the associated objects in **tables**. (Note: To synchronize the schema-level object, set **sync_type** to **config** for the lower-level object.)
  --jobs.[N].params.db_object.object_info.{*}.schemas.{*}.tables.{*}.all
    optional    boolean    body    Whether to migrate or synchronize the entire table. Notes:1. If column filtering and column mapping are not required for the table, set this parameter to **true**. Otherwise, set this parameter to **false**.2. If additional columns are required for the table, set this parameter to **true** and enter additional column information in **columns**.3. If the table columns are used as association columns in advanced settings for data filtering, set this parameter to **true**, enter the association column information in **columns**, and enter the configuration criteria in advanced settings for data filtering in **config_conditions**.
  --jobs.[N].params.db_object.object_info.{*}.schemas.{*}.tables.{*}.columns.{*}.additional
    optional    boolean    body    Whether the column is an additional column. If the column is an additional column, the value of name must be the same as the column name in the table-level object, and this parameter cannot be used together with **filtered**.
  --jobs.[N].params.db_object.object_info.{*}.schemas.{*}.tables.{*}.columns.{*}.filtered
    optional    boolean    body    Whether the column is filtered out. This parameter cannot be used together with **additional**. The value can be:
    - true: indicates that the column will be synchronized.
    - false: indicates that the column is filtered out and will not synchronized.
  --jobs.[N].params.db_object.object_info.{*}.schemas.{*}.tables.{*}.columns.{*}.index_for_data_filtering
    optional    string    body    Whether the column is an index column required for optimizing the query. The index is added to the cached data. It does not affect the source table. If the column is an index column in advanced settings for data filtering, this parameter is mandatory. Otherwise, leave this parameter blank.
  --jobs.[N].params.db_object.object_info.{*}.schemas.{*}.tables.{*}.columns.{*}.name
    optional    string    body    Name of the column in the destination database (column name mapping). If the column is an additional column, the value must be the same as the column name in the table-level object.
  --jobs.[N].params.db_object.object_info.{*}.schemas.{*}.tables.{*}.columns.{*}.operation_type
    optional    string    body    Operation type. The new column is filled with a specific operation type. The value can be one of the following:- **Default**: "operation_type":"ADDITIONALCOLUMN,default_value"- **create_time**: "operation_type":"ADDITIONALCOLUMN,create_time"- **update_time**: "operation_type":"ADDITIONALCOLUMN,update_time"- **Expression**: "operation_type":"ADDITIONALCOLUMN,expression"- **serverName@database@table**: "operation_type":"ADDITIONALCOLUMN,server_database_table"
  --jobs.[N].params.db_object.object_info.{*}.schemas.{*}.tables.{*}.columns.{*}.primary_key_for_column_filtering
    optional    string    body    Whether the column is a primary key column in column mapping. If the column is a primary key column, set this parameter to PRI. Otherwise, leave this parameter blank.
  --jobs.[N].params.db_object.object_info.{*}.schemas.{*}.tables.{*}.columns.{*}.primary_key_for_data_filtering
    optional    string    body    Whether the column is a primary key column in advanced settings for data filtering. If the column is a primary key column, set this parameter to the column name. Otherwise, leave this parameter blank.
  --jobs.[N].params.db_object.object_info.{*}.schemas.{*}.tables.{*}.columns.{*}.sync_type
    optional    string    body    Type of the column in real-time synchronization. The value can be one of the following:- config: This parameter is mandatory only when the column is used as an association column in advanced settings for data filtering. If the column is a primary key column or index column required for optimizing the query, **primary_key_for_data_filtering** or **index_for_data_filtering** is mandatory. (Note: Whether to synchronize the column to the destination database depends on the **filtered** parameter, which is different from the database, schema, and table-level synchronization.)
  --jobs.[N].params.db_object.object_info.{*}.schemas.{*}.tables.{*}.columns.{*}.type
    optional    string    body    Data type of the column.
    Column filtering: Enter the data type of the source column.
    Additional column adding: Enter the data type of the new column. The values and constraints vary depending on the operation type. The value can be:
    - **Default**: The value can be int, long, varchar(256), datetime, or timestamp.
    - **create_time**: The value can be long, datetime, or timestamp.
    - **update_time**: The value can be long, datetime, or timestamp.
    - **Expression**: The value can be varchar (256), and the column value must be concat(__current_database, '@',
    __current_table).
    - **serverName@database@table**: The value can be varchar(256).
  --jobs.[N].params.db_object.object_info.{*}.schemas.{*}.tables.{*}.columns.{*}.value
    optional    string    body    Value of the additional column. Constraints:
    - This parameter is mandatory only when operation type is set to **Default** or **serverName@database@table**.
    - When operation type is set to **Expression**, this parameter has a fixed value of concat(__current_database, '@',
    __current_table).
  --jobs.[N].params.db_object.object_info.{*}.schemas.{*}.tables.{*}.config_conditions.[N]
    optional    array<string>    body    Configuration criteria in advanced settings for data filtering of the table. This parameter is mandatory when the table is used as an association table for query. The processing rule value is a SQL statement. The value contains a maximum of 512 characters.
  --jobs.[N].params.db_object.object_info.{*}.schemas.{*}.tables.{*}.db_alias_name
    optional    string    body    Mapping of database names at the table level in the one-to-many scenario.
  --jobs.[N].params.db_object.object_info.{*}.schemas.{*}.tables.{*}.filter_conditions.[N]
    optional    array<string>    body    Filtering criteria for the table data. The processing rule value is a SQL statement. The value contains a maximum of 512 characters.
  --jobs.[N].params.db_object.object_info.{*}.schemas.{*}.tables.{*}.filtered
    optional    boolean    body    Whether to filter data in the table.
  --jobs.[N].params.db_object.object_info.{*}.schemas.{*}.tables.{*}.is_synchronized
    optional    boolean    body    Whether synchronization has been performed.
  --jobs.[N].params.db_object.object_info.{*}.schemas.{*}.tables.{*}.name
    optional    string    body    Name of the table in the destination database (table name mapping).
  --jobs.[N].params.db_object.object_info.{*}.schemas.{*}.tables.{*}.schema_alias_name
    optional    string    body    Mapping of schema names at the table level in the one-to-many scenario.
  --jobs.[N].params.db_object.object_info.{*}.schemas.{*}.tables.{*}.sync_type
    optional    string    body    Type of the table in real-time synchronization. The value can be one of the following:- config: This parameter is mandatory only when the table is used as an association table in advanced settings for data filtering. In this case, the table and its columns will not be synchronized to the destination database. The **name**, **all**, **filtered**, and **filter_conditions** parameters do not take effect. Enter the associated objects in **columns** and the configuration criteria in advanced settings for data filtering in **config_conditions**. (Note: To synchronize the table-level object, set **sync_type** to **config** for the lower-level object.)
  --jobs.[N].params.db_object.object_info.{*}.schemas.{*}.tables.{*}.type
    optional    string    body    Object type. The value can be:
    - table: indicates a table.
    - view: indicates a view.
    - procedure: indicates a stored procedure.
  --jobs.[N].params.db_object.object_info.{*}.sync_type
    optional    string    body    Type of the database in real-time synchronization. The value can be one of the following:- config: This parameter is mandatory only when the database is used as an association database in advanced settings for data filtering. In this case, the database and its schemas and tables will not be synchronized to the destination database. The **name** and **all** parameters do not take effect. Enter the associated objects in **schemas** and **tables**. (Note: To synchronize the database-level object, set **sync_type** to **config** for the lower-level object.)
  --jobs.[N].params.db_object.object_info.{*}.tables.{*}.all
    optional    boolean    body    Whether to migrate or synchronize the entire table. Notes:1. If column filtering and column mapping are not required for the table, set this parameter to **true**. Otherwise, set this parameter to **false**.2. If additional columns are required for the table, set this parameter to **true** and enter additional column information in **columns**.3. If the table columns are used as association columns in advanced settings for data filtering, set this parameter to **true**, enter the association column information in **columns**, and enter the configuration criteria in advanced settings for data filtering in **config_conditions**.
  --jobs.[N].params.db_object.object_info.{*}.tables.{*}.columns.{*}.additional
    optional    boolean    body    Whether the column is an additional column. If the column is an additional column, the value of name must be the same as the column name in the table-level object, and this parameter cannot be used together with **filtered**.
  --jobs.[N].params.db_object.object_info.{*}.tables.{*}.columns.{*}.filtered
    optional    boolean    body    Whether the column is filtered out. This parameter cannot be used together with **additional**. The value can be:
    - true: indicates that the column will be synchronized.
    - false: indicates that the column is filtered out and will not synchronized.
  --jobs.[N].params.db_object.object_info.{*}.tables.{*}.columns.{*}.index_for_data_filtering
    optional    string    body    Whether the column is an index column required for optimizing the query. The index is added to the cached data. It does not affect the source table. If the column is an index column in advanced settings for data filtering, this parameter is mandatory. Otherwise, leave this parameter blank.
  --jobs.[N].params.db_object.object_info.{*}.tables.{*}.columns.{*}.name
    optional    string    body    Name of the column in the destination database (column name mapping). If the column is an additional column, the value must be the same as the column name in the table-level object.
  --jobs.[N].params.db_object.object_info.{*}.tables.{*}.columns.{*}.operation_type
    optional    string    body    Operation type. The new column is filled with a specific operation type. The value can be one of the following:- **Default**: "operation_type":"ADDITIONALCOLUMN,default_value"- **create_time**: "operation_type":"ADDITIONALCOLUMN,create_time"- **update_time**: "operation_type":"ADDITIONALCOLUMN,update_time"- **Expression**: "operation_type":"ADDITIONALCOLUMN,expression"- **serverName@database@table**: "operation_type":"ADDITIONALCOLUMN,server_database_table"
  --jobs.[N].params.db_object.object_info.{*}.tables.{*}.columns.{*}.primary_key_for_column_filtering
    optional    string    body    Whether the column is a primary key column in column mapping. If the column is a primary key column, set this parameter to PRI. Otherwise, leave this parameter blank.
  --jobs.[N].params.db_object.object_info.{*}.tables.{*}.columns.{*}.primary_key_for_data_filtering
    optional    string    body    Whether the column is a primary key column in advanced settings for data filtering. If the column is a primary key column, set this parameter to the column name. Otherwise, leave this parameter blank.
  --jobs.[N].params.db_object.object_info.{*}.tables.{*}.columns.{*}.sync_type
    optional    string    body    Type of the column in real-time synchronization. The value can be one of the following:- config: This parameter is mandatory only when the column is used as an association column in advanced settings for data filtering. If the column is a primary key column or index column required for optimizing the query, **primary_key_for_data_filtering** or **index_for_data_filtering** is mandatory. (Note: Whether to synchronize the column to the destination database depends on the **filtered** parameter, which is different from the database, schema, and table-level synchronization.)
  --jobs.[N].params.db_object.object_info.{*}.tables.{*}.columns.{*}.type
    optional    string    body    Data type of the column.
    Column filtering: Enter the data type of the source column.
    Additional column adding: Enter the data type of the new column. The values and constraints vary depending on the operation type. The value can be:
    - **Default**: The value can be int, long, varchar(256), datetime, or timestamp.
    - **create_time**: The value can be long, datetime, or timestamp.
    - **update_time**: The value can be long, datetime, or timestamp.
    - **Expression**: The value can be varchar (256), and the column value must be concat(__current_database, '@',
    __current_table).
    - **serverName@database@table**: The value can be varchar(256).
  --jobs.[N].params.db_object.object_info.{*}.tables.{*}.columns.{*}.value
    optional    string    body    Value of the additional column. Constraints:
    - This parameter is mandatory only when operation type is set to **Default** or **serverName@database@table**.
    - When operation type is set to **Expression**, this parameter has a fixed value of concat(__current_database, '@',
    __current_table).
  --jobs.[N].params.db_object.object_info.{*}.tables.{*}.config_conditions.[N]
    optional    array<string>    body    Configuration criteria in advanced settings for data filtering of the table. This parameter is mandatory when the table is used as an association table for query. The processing rule value is a SQL statement. The value contains a maximum of 512 characters.
  --jobs.[N].params.db_object.object_info.{*}.tables.{*}.db_alias_name
    optional    string    body    Mapping of database names at the table level in the one-to-many scenario.
  --jobs.[N].params.db_object.object_info.{*}.tables.{*}.filter_conditions.[N]
    optional    array<string>    body    Filtering criteria for the table data. The processing rule value is a SQL statement. The value contains a maximum of 512 characters.
  --jobs.[N].params.db_object.object_info.{*}.tables.{*}.filtered
    optional    boolean    body    Whether to filter data in the table.
  --jobs.[N].params.db_object.object_info.{*}.tables.{*}.is_synchronized
    optional    boolean    body    Whether synchronization has been performed.
  --jobs.[N].params.db_object.object_info.{*}.tables.{*}.name
    optional    string    body    Name of the table in the destination database (table name mapping).
  --jobs.[N].params.db_object.object_info.{*}.tables.{*}.schema_alias_name
    optional    string    body    Mapping of schema names at the table level in the one-to-many scenario.
  --jobs.[N].params.db_object.object_info.{*}.tables.{*}.sync_type
    optional    string    body    Type of the table in real-time synchronization. The value can be one of the following:- config: This parameter is mandatory only when the table is used as an association table in advanced settings for data filtering. In this case, the table and its columns will not be synchronized to the destination database. The **name**, **all**, **filtered**, and **filter_conditions** parameters do not take effect. Enter the associated objects in **columns** and the configuration criteria in advanced settings for data filtering in **config_conditions**. (Note: To synchronize the table-level object, set **sync_type** to **config** for the lower-level object.)
  --jobs.[N].params.db_object.object_info.{*}.tables.{*}.type
    optional    string    body    Object type. The value can be:
    - table: indicates a table.
    - view: indicates a view.
    - procedure: indicates a stored procedure.
  --jobs.[N].params.db_object.object_info.{*}.total_table_num
    optional    integer    body    Number of tables in the database. If the number of tables exceeds the threshold, this parameter is not displayed.
  --jobs.[N].params.db_object.object_scope
    optional    string    body    Migration or synchronization object scope. The value can be:
    - all: Migrate or synchronize all objects.
    - database: database-level migration or synchronization.
    - table: table-level migration or synchronization.
  --jobs.[N].params.db_object.target_root_db.db_encoding
    optional    string    body    Encoding format. The default value is UTF-8.
  --jobs.[N].params.db_object.target_root_db.db_name
    optional    string    body    Database name.
  --jobs.[N].params.db_param.common.[N].key
    optional    string    body    Database parameter name.
    Values: **binlog_cache_size**, **binlog_stmt_cache_size**, **bulk_insert_buffer_size**, **innodb_buffer_pool_size**, **key_buffer_size**, **long_query_time**, **query_cache_type**, **read_buffer_size**, **read_rnd_buffer_size**, **sort_buffer_size**, **sync_binlog**, and **innodb_buffer_pool_instances**
  --jobs.[N].params.db_param.common.[N].target_value
    optional    string    body    Parameter value of the destination database.
  --jobs.[N].params.db_param.performance.[N].key
    optional    string    body    Database parameter name.
    Values: **binlog_cache_size**, **binlog_stmt_cache_size**, **bulk_insert_buffer_size**, **innodb_buffer_pool_size**, **key_buffer_size**, **long_query_time**, **query_cache_type**, **read_buffer_size**, **read_rnd_buffer_size**, **sort_buffer_size**, **sync_binlog**, and **innodb_buffer_pool_instances**
  --jobs.[N].params.db_param.performance.[N].target_value
    optional    string    body    Parameter value of the destination database.
  --jobs.[N].params.job_id
    optional    string    body    ID of the task to be updated.
  --jobs.[N].params.node_info.base_info.arch
    optional    string    body    CPU architecture. The value can be:
    - x86
    - arm
  --jobs.[N].params.node_info.base_info.availability_zone
    optional    string    body    AZ ID.
    If the task instance is not a single instance, you need to specify an AZ for each node of the instance and separate the AZs with commas (,). Example:
    - If the instance type is set to **single**, the value can be **cn-north-4a**.
    - If the instance type is set to **HA**, the value can be **cn-north-4a,cn-north-4b**.
  --jobs.[N].params.node_info.base_info.instance_type
    optional    string    body    Instance type. The value can be:
    - single: single-node.
    - ha: primary/standby.
  --jobs.[N].params.node_info.base_info.role
    optional    string    body    Primary/Standby role of a task.
  --jobs.[N].params.node_info.base_info.status
    optional    string    body    Status.
    **CREATING**: The task is being created. **CREATE_FAILED**: The task failed to be created. **CONFIGURATION**: The task is being configured. **WAITING_FOR_START**: The task is waiting for starting. **RELEASE_RESOURCE_COMPLETE**: The task is completed. **DELETED**: The task is deleted. **INCRE_TRANSFER_STARTED**: The incremental migration is in progress. **INCRE_TRANSFER_FAILED**: The incremental migration failed. **FULL_TRANSFER_STARTED**: The full migration is in progress. **FULL_TRANSFER_COMPLETE**: The full migration is completed. **PAUSING**: The task is paused. **FULL_TRANSFER_FAILED**: The full migration failed.
  --jobs.[N].params.node_info.spec.node_type
    optional    string    body    Instance specifications code. The value can be:
    - micro: minimum specification.
    - small: small specification.
    - medium: medium specification.
    - high: large specification.
  --jobs.[N].params.node_info.vpc.custom_node_ip
    optional    string    body    IP address of the DRS instance to be created. Use commas (,) to separate multiple values. Only IPv4 addresses are supported. To obtain the IP address, perform the following steps:
    - Method 1: Log in to the VPC console and click the target subnet on the **Subnets** page. View the subnet CIDR block and select an IP address that is not in use.
    - Method 2: Call the API for querying private IP addresses. For details, see "Querying Private IP Addresses". Select a private IP address whose **device_owner** is left blank.
  --jobs.[N].params.node_info.vpc.security_group_id
    optional    string    body    ID of the security group associated with the DRS instance.
  --jobs.[N].params.node_info.vpc.subnet_id
    optional    string    body    ID of the subnet where the DRS instance is located.
  --jobs.[N].params.node_info.vpc.vpc_id
    optional    string    body    ID of the VPC where the DRS instance is located.
  --jobs.[N].params.period_order.is_auto_renew
    optional    integer    body    Whether auto renewal is enabled. The value can be:
    - **0**: No (Default value. You must manually pay the order.)
    - **1**: The order will be automatically paid.
  --jobs.[N].params.period_order.period_num
    optional    integer    body    Number of subscription periods. This parameter depends on the value of **period_type**. For example:
    - When **period_type** is set to 2, the value 1 indicates one month.
    - When **period_type** is set to 3, the value 1 indicates one year.
  --jobs.[N].params.period_order.period_type
    optional    integer    body    Subscription period type. The value can be:
    - **2**: indicates that the service is subscribed by month.
    - **3**: indicates that the service is subscribed by year.
  --jobs.[N].params.policy_config.conflict_policy
    optional    string    body    Incremental conflict policy. The conflict policy refers to the conflict handling policy during incremental synchronization. By default, conflicts in the full synchronization phase are ignored. The value can be:
    - **ignore**: Ignore the conflict. The system will ignore the conflicting data and continue the subsequent synchronization process. 	
    - **stop**: The conflict fails. The synchronization task will be stopped and fail. You can view the details in synchronization logs. 	
    **overwrite**: Overwrite the existing data with the synchronized data. Conflicting data will be overwritten.
    
    Scenarios:
    - Real-time migration: Not supported.
    - Real-time synchronization: Supported.
  --jobs.[N].params.policy_config.data_sync_topology_type
    optional    string    body    Data synchronization topology. Data synchronization supports multiple synchronization topologies. You can plan your synchronization instances based on service requirements. Reference link. The value can be:
    - one2one: one-to-one.
    - one2many: one-to-many.
    - many2one: many-to-one.
  --jobs.[N].params.policy_config.ddl_trans
    optional    boolean    body    Object synchronization scope: indicates whether to synchronize DDLs in the incremental phase. The value can be:
    - true: DDLs are synchronized in the incremental phase.
    - false: DDLs are not synchronized in the incremental phase.
  --jobs.[N].params.policy_config.dml_types
    optional    string    body    DML synchronization type.
  --jobs.[N].params.policy_config.filter_ddl_policy
    optional    string    body    DDL filtering policy. The value can be:
    - drop_database
    
    Scenarios:
    - Real-time migration: For MySQL migration, this parameter can be set to "", indicating that DROP DATABASE is not filtered.
    - Real-time synchronization: For MySQL synchronization, this parameter can only be set to **drop_database**.
  --jobs.[N].params.policy_config.increment_read_mode
    optional    string    body    Incremental log reading mode for synchronization from Oracle to GaussDB: logminer or xstream.
  --jobs.[N].params.policy_config.index_trans
    optional    boolean    body    Object synchronization scope: indicates whether to synchronize normal indexes. By default, DRS synchronizes the primary key or unique index. A normal index refers to an index other than the primary key or unique index. The value can be:
    - true: All indexes will be synchronized.
    - false: Only primary key or unique indexes are synchronized.
  --jobs.[N].params.policy_config.is_create_table_with_index
    optional    boolean    body    Specifies whether to create indexes along with the table structure.
  --jobs.[N].params.policy_config.support_ddl_info
    optional    string    body    DDLs to be synchronized in the incremental phase. The value can be one of the following:- "CREATE_TABLE,ADD_COLUMN,MODIFY_COLUMN,CHANGE_COLUMN,DROP_INDEX,ADD_INDEX,CREATE_INDEX,RENAME_INDEX".- Description:- CREATE_TABLE: Create a table.- ADD_COLUMN: Add a column.- MODIFY_COLUMN: Modify column attribute.- CHANGE_COLUMN: Change column attribute.- DROP_INDEX: Delete an index.- ADD_INDEX: Add an index.- CREATE_INDEX: Create an index.- RENAME_INDEX: Rename an index.- Notes:1. In one-to-one and one-to-many scenarios, if the DDL usage of the source and destination databases must be consistent, high-risk DDLs must be synchronized.2. In one-to-one and one-to-many scenarios, if a high-risk DDL is not required, do not select the DDL. In this case, DRS will intercept and filter out the DDL to protect the destination data. However, filtering out a DDL may cause synchronization failure, for example, filtering out the DROP COLUMN operation.3. In many-to-one data synchronization scenarios, it is a best practice to only synchronize the ADD COLUMN operation. If this practice is not followed, tasks may fail or data may be inconsistent due to changes in the destination table. Typical failure scenarios are as follows: Synchronizing the TRUNCATE operation clears all destination data; Synchronizing the ADD INDEX operation locks the destination table; Synchronizing the RENAME operation causes other task failure because the destination table cannot be found; Synchronizing the MODIFY COLUMN operation causes other task failure due to incompatible data types.
  --jobs.[N].params.policy_config.sync_type_policy
    optional    string    body    Synchronization object type. The value can be **supportAllType** (synchronizing all types), **tableData** (synchronizing data), **tableStructure** (synchronizing table structures), or **constraintData** (synchronizing indexes).Note: Except **supportAllType**, other types can be specified together, for example, **tableData,tableStructure**.
  --jobs.[N].params.source_endpoint.[N].cloud.az_code
    optional    string    body    Name of the AZ where the database is located.
  --jobs.[N].params.source_endpoint.[N].cloud.project_id
    optional    string    body    Project ID of a tenant in a region. For details about how to obtain the project ID, see "Obtaining a Project ID".
  --jobs.[N].params.source_endpoint.[N].cloud.region
    optional    string    body    Specifies the region ID. This parameter is mandatory when the DB instance is a database built on Huawei Cloud ECS or Huawei Cloud database. For details, see "Regions and Endpoints."
    Note: If the region has subprojects, the region ID is a combination of regional project ID and subproject ID, which are combined by an underscore (_), for example, cn-north-4_abc.
  --jobs.[N].params.source_endpoint.[N].config.is_target_readonly
    optional    boolean    body    Whether the destination DB instance can be read-only.- This parameter is valid only when **job_direction** is set to **up** during MySQL migration and DR. In the single-DR scenario, this parameter is mandatory and set to **true** if the current cloud is a standby cloud. If this parameter is not specified, the default value is **true**.
  --jobs.[N].params.source_endpoint.[N].config.node_num
    optional    integer    body    Number of subtasks connected to the source cluster Redis in the scenario of data migration from cluster Redis to GeminiDB Redis. The value ranges from 1 to 16 and cannot be greater than the number of shards in the source cluster Redis database. You are advised to set one subtask to connect to four shards in the source cluster.
  --jobs.[N].params.source_endpoint.[N].customized_dns.dns_ip
    optional    string    body    This API is used to set DNS server IP address.
  --jobs.[N].params.source_endpoint.[N].customized_dns.is_set_dns
    optional    boolean    body    Specifies whether to set your own DNS server.
  --jobs.[N].params.source_endpoint.[N].customized_dns.set_dns_action
    optional    string    body    Behavior of setting your own DNS server.
    - add: Add a customized DNS server IP address.
    - keep: Retain the DNS server IP address.
    - update: Update the customized DNS server IP address. (The update takes effect when the DNS server IP address changes.)
    - recover: Restore the default DNS server IP address. (Restoration may cause domain name resolution failures. Exercise caution when performing this operation.)
  --jobs.[N].params.source_endpoint.[N].db_type
    optional    string    body    Database type. Values:
    - oracle: Oracle.
    - gaussdbv5: GaussDB Distributed.
    - redis: Redis.
    - rediscluster: Redis Cluster.
    - gaussredis: GeminiDB Redis.
    - mysql: MySQL.
  --jobs.[N].params.source_endpoint.[N].endpoint.db_name
    optional    string    body    Database name. Example:
    - oracle: serviceName.orcl.
  --jobs.[N].params.source_endpoint.[N].endpoint.db_password
    optional    string    body    Database password.
  --jobs.[N].params.source_endpoint.[N].endpoint.db_port
    optional    string    body    Database port.
    
    The value is an integer ranging from 1 to 65535.
  --jobs.[N].params.source_endpoint.[N].endpoint.db_user
    optional    string    body    Database username.
  --jobs.[N].params.source_endpoint.[N].endpoint.endpoint_name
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
  --jobs.[N].params.source_endpoint.[N].endpoint.id
    optional    string    body    Database information ID.
  --jobs.[N].params.source_endpoint.[N].endpoint.instance_id
    optional    string    body    ID of a Huawei Cloud DB instance.
  --jobs.[N].params.source_endpoint.[N].endpoint.instance_name
    optional    string    body    Name of a Huawei Cloud DB instance.
  --jobs.[N].params.source_endpoint.[N].endpoint.ip
    optional    string    body    Database IP address.Constraints:- If the database is a self-managed MongoDB database, use colons (:) to separate the database IP address and port number, and use commas (,) to separate multiple values. A maximum of three IP addresses or domain names are supported.- If the database is a DDS DB instance, use colons (:) to separate a database IP address and port number, and use commas (,) to separate multiple values.- If the database is a cluster Redis database, enter the IP addresses and port numbers of all shards in the source cluster Redis database. Use colons (:) to separate a database IP address and port number, and use commas (,) to separate multiple values. You are advised to enter the IP address of the slave node of a cluster shard. A maximum of 32 IP addresses or domain names can be entered. Separate multiple values with commas (,).Example:- MySQL: ip- MongoDB: ip:port,ip:port,ip:port- DDS: ip:port,ip:port- Cluster Redis: ip:port,ip:port
  --jobs.[N].params.source_endpoint.[N].endpoint_role
    optional    string    body    DB instance role. The value can be:
    - **so**: indicates the source database.
    - **ta**: indicates the destination database.
  --jobs.[N].params.source_endpoint.[N].endpoint_type
    optional    string    body    DB instance type. The value can be:
    - offline: indicates an on-premises database.
    - ecs: indicates a database built on Huawei Cloud ECSs.
    - cloud: indicates a Huawei Cloud database.
  --jobs.[N].params.source_endpoint.[N].ssl.ssl_cert_check_sum
    optional    string    body    The checksum value of the SSL certificate, which is used for backend verification. This parameter is mandatory for secure connection to the source database.
  --jobs.[N].params.source_endpoint.[N].ssl.ssl_cert_key
    optional    string    body    SSL certificate content, which is encrypted using Base64.
  --jobs.[N].params.source_endpoint.[N].ssl.ssl_cert_name
    optional    string    body    SSL certificate name.
  --jobs.[N].params.source_endpoint.[N].ssl.ssl_cert_password
    optional    string    body    SSL certificate password. This parameter is mandatory if the certificate file name extension is .p12.
  --jobs.[N].params.source_endpoint.[N].ssl.ssl_link
    optional    boolean    body    Whether SSL is enabled. If SSL is enabled, the value of this parameter is **true**.
  --jobs.[N].params.source_endpoint.[N].vpc.security_group_id
    optional    string    body    ID of the security group of the DB instance. To obtain the ID, perform the following steps:
    Method 1: Log in to the VPC console and view the security group ID on the security group details page.
    Method 2: Query the security group ID through the VPC API. For details, see "Querying Security Groups."
  --jobs.[N].params.source_endpoint.[N].vpc.subnet_id
    optional    string    body    ID of the subnet of the DB instance. To obtain the ID, perform the following steps:
    Method 1: Log in to VPC console and click the target subnet on the **Subnets** page. You can view the network ID on the displayed page.
    Method 2: Query the subnet ID through the VPC API. For details, see "Querying Subnets."
  --jobs.[N].params.source_endpoint.[N].vpc.vpc_id
    optional    string    body    ID of the VPC of the DB instance. To obtain the ID, perform the following steps:
    Method 1: Log in to the VPC console and view the VPC ID on the VPC details page.
    Method 2: Query the VPC ID through the VPC API. For details, see "Querying VPCs."
  --jobs.[N].params.speed_limit.[N].begin
    optional    string    body    Start time (UTC) of flow control. The start time is an integer in hh:mm format and the minutes part is ignored. hh indicates the hour, for example, 01:00.
  --jobs.[N].params.speed_limit.[N].end
    optional    string    body    End time (UTC) in the format of hh:mm, for example, 15:59. The value must end with 59.
  --jobs.[N].params.speed_limit.[N].speed
    optional    string    body    Speed. The value ranges from 1 to 9,999, in MB/s.
  --jobs.[N].params.target_endpoint.[N].cloud.az_code
    optional    string    body    Name of the AZ where the database is located.
  --jobs.[N].params.target_endpoint.[N].cloud.project_id
    optional    string    body    Project ID of a tenant in a region. For details about how to obtain the project ID, see "Obtaining a Project ID".
  --jobs.[N].params.target_endpoint.[N].cloud.region
    optional    string    body    Specifies the region ID. This parameter is mandatory when the DB instance is a database built on Huawei Cloud ECS or Huawei Cloud database. For details, see "Regions and Endpoints."
    Note: If the region has subprojects, the region ID is a combination of regional project ID and subproject ID, which are combined by an underscore (_), for example, cn-north-4_abc.
  --jobs.[N].params.target_endpoint.[N].config.is_target_readonly
    optional    boolean    body    Whether the destination DB instance can be read-only.- This parameter is valid only when **job_direction** is set to **up** during MySQL migration and DR. In the single-DR scenario, this parameter is mandatory and set to **true** if the current cloud is a standby cloud. If this parameter is not specified, the default value is **true**.
  --jobs.[N].params.target_endpoint.[N].config.node_num
    optional    integer    body    Number of subtasks connected to the source cluster Redis in the scenario of data migration from cluster Redis to GeminiDB Redis. The value ranges from 1 to 16 and cannot be greater than the number of shards in the source cluster Redis database. You are advised to set one subtask to connect to four shards in the source cluster.
  --jobs.[N].params.target_endpoint.[N].customized_dns.dns_ip
    optional    string    body    This API is used to set DNS server IP address.
  --jobs.[N].params.target_endpoint.[N].customized_dns.is_set_dns
    optional    boolean    body    Specifies whether to set your own DNS server.
  --jobs.[N].params.target_endpoint.[N].customized_dns.set_dns_action
    optional    string    body    Behavior of setting your own DNS server.
    - add: Add a customized DNS server IP address.
    - keep: Retain the DNS server IP address.
    - update: Update the customized DNS server IP address. (The update takes effect when the DNS server IP address changes.)
    - recover: Restore the default DNS server IP address. (Restoration may cause domain name resolution failures. Exercise caution when performing this operation.)
  --jobs.[N].params.target_endpoint.[N].db_type
    optional    string    body    Database type. Values:
    - oracle: Oracle.
    - gaussdbv5: GaussDB Distributed.
    - redis: Redis.
    - rediscluster: Redis Cluster.
    - gaussredis: GeminiDB Redis.
    - mysql: MySQL.
  --jobs.[N].params.target_endpoint.[N].endpoint.db_name
    optional    string    body    Database name. Example:
    - oracle: serviceName.orcl.
  --jobs.[N].params.target_endpoint.[N].endpoint.db_password
    optional    string    body    Database password.
  --jobs.[N].params.target_endpoint.[N].endpoint.db_port
    optional    string    body    Database port.
    
    The value is an integer ranging from 1 to 65535.
  --jobs.[N].params.target_endpoint.[N].endpoint.db_user
    optional    string    body    Database username.
  --jobs.[N].params.target_endpoint.[N].endpoint.endpoint_name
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
  --jobs.[N].params.target_endpoint.[N].endpoint.id
    optional    string    body    Database information ID.
  --jobs.[N].params.target_endpoint.[N].endpoint.instance_id
    optional    string    body    ID of a Huawei Cloud DB instance.
  --jobs.[N].params.target_endpoint.[N].endpoint.instance_name
    optional    string    body    Name of a Huawei Cloud DB instance.
  --jobs.[N].params.target_endpoint.[N].endpoint.ip
    optional    string    body    Database IP address.Constraints:- If the database is a self-managed MongoDB database, use colons (:) to separate the database IP address and port number, and use commas (,) to separate multiple values. A maximum of three IP addresses or domain names are supported.- If the database is a DDS DB instance, use colons (:) to separate a database IP address and port number, and use commas (,) to separate multiple values.- If the database is a cluster Redis database, enter the IP addresses and port numbers of all shards in the source cluster Redis database. Use colons (:) to separate a database IP address and port number, and use commas (,) to separate multiple values. You are advised to enter the IP address of the slave node of a cluster shard. A maximum of 32 IP addresses or domain names can be entered. Separate multiple values with commas (,).Example:- MySQL: ip- MongoDB: ip:port,ip:port,ip:port- DDS: ip:port,ip:port- Cluster Redis: ip:port,ip:port
  --jobs.[N].params.target_endpoint.[N].endpoint_role
    optional    string    body    DB instance role. The value can be:
    - **so**: indicates the source database.
    - **ta**: indicates the destination database.
  --jobs.[N].params.target_endpoint.[N].endpoint_type
    optional    string    body    DB instance type. The value can be:
    - offline: indicates an on-premises database.
    - ecs: indicates a database built on Huawei Cloud ECSs.
    - cloud: indicates a Huawei Cloud database.
  --jobs.[N].params.target_endpoint.[N].ssl.ssl_cert_check_sum
    optional    string    body    The checksum value of the SSL certificate, which is used for backend verification. This parameter is mandatory for secure connection to the source database.
  --jobs.[N].params.target_endpoint.[N].ssl.ssl_cert_key
    optional    string    body    SSL certificate content, which is encrypted using Base64.
  --jobs.[N].params.target_endpoint.[N].ssl.ssl_cert_name
    optional    string    body    SSL certificate name.
  --jobs.[N].params.target_endpoint.[N].ssl.ssl_cert_password
    optional    string    body    SSL certificate password. This parameter is mandatory if the certificate file name extension is .p12.
  --jobs.[N].params.target_endpoint.[N].ssl.ssl_link
    optional    boolean    body    Whether SSL is enabled. If SSL is enabled, the value of this parameter is **true**.
  --jobs.[N].params.target_endpoint.[N].vpc.security_group_id
    optional    string    body    ID of the security group of the DB instance. To obtain the ID, perform the following steps:
    Method 1: Log in to the VPC console and view the security group ID on the security group details page.
    Method 2: Query the security group ID through the VPC API. For details, see "Querying Security Groups."
  --jobs.[N].params.target_endpoint.[N].vpc.subnet_id
    optional    string    body    ID of the subnet of the DB instance. To obtain the ID, perform the following steps:
    Method 1: Log in to VPC console and click the target subnet on the **Subnets** page. You can view the network ID on the displayed page.
    Method 2: Query the subnet ID through the VPC API. For details, see "Querying Subnets."
  --jobs.[N].params.target_endpoint.[N].vpc.vpc_id
    optional    string    body    ID of the VPC of the DB instance. To obtain the ID, perform the following steps:
    Method 1: Log in to the VPC console and view the VPC ID on the VPC details page.
    Method 2: Query the VPC ID through the VPC API. For details, see "Querying VPCs."
  --jobs.[N].params.tuning_params.full_sync.{*}
    optional    string    body    Names and values of full migration parameters.
  --jobs.[N].params.tuning_params.incre_apply.{*}
    optional    string    body    Names and values of incremental replay parameters.
  --jobs.[N].params.tuning_params.incre_capture.{*}
    optional    string    body    Names and values of incremental capture parameters.
  --jobs.[N].params.tuning_params.incre_relay.{*}
    optional    string    body    Names and values of incremental log extraction parameters.
  --jobs.[N].params.tuning_params.recovery
    optional    boolean    body    Whether to restore to the default value.
  --jobs.[N].params.user_migration.is_migrate_user
    optional    boolean    body    Whether to migrate users.
  --jobs.[N].params.user_migration.is_set_password
    optional    boolean    body    Whether to reset a unified password. The value can be:
    - true: Reset a unified password.
    - false: Do not reset a unified password.
    The following scenarios are supported:
    - Real-time migration: MySQL migration.
  --jobs.[N].params.user_migration.password
    optional    string    body    Unified password. This parameter is mandatory when **is_set_password** is set to **true**.
    The password cannot be empty.
  --jobs.[N].params.user_migration.role_list.[N].role
    optional    string    body    Role.
  --jobs.[N].params.user_migration.user_list.[N].account
    optional    string    body    User.
  --jobs.[N].params.user_migration.user_list.[N].id
    optional    string    body    User ID.
  --jobs.[N].params.user_migration.user_list.[N].is_set_password
    optional    boolean    body    Whether to reset the user password. The following scenarios are supported:
    - Real-time migration: MySQL migration.
  --jobs.[N].params.user_migration.user_list.[N].password
    optional    string    body    New password. This parameter is mandatory when **is_set_password** is set to **true**. The password cannot be empty.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DRS UpdateBatchAsyncJobs/v5 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DRS UpdateBatchAsyncJobs/v5 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "jobs": [
      {
        "params": {
          "alarm_notify": {
            "alarm_to_user": true,
            "delay_time": 0,
            "rpo_delay": 0,
            "rto_delay": 0,
            "topic_urn": "urn:smn:cn-east-3:05f03202268025e12f4bc00a36a6c166:test"
          },
          "base_info": {
            "charging_mode": "period",
            "description": "string",
            "engine_type": "oracle-to-gaussdbv5",
            "enterprise_project_id": "string",
            "expired_days": "14",
            "is_open_fast_clean": true,
            "job_direction": "up",
            "job_type": "migration",
            "multi_write": "",
            "name": "DRS-0001",
            "net_type": "",
            "start_time": "string",
            "tags": [
              {
                "key": "string",
                "value": "string"
              }
            ],
            "task_type": "FULL_TRANS"
          },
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
          "db_param": {
            "common": [
              {
                "key": "binlog_stmt_cache_size",
                "target_value": "32678"
              }
            ],
            "performance": [
              {
                "key": "binlog_stmt_cache_size",
                "target_value": "32678"
              }
            ]
          },
          "job_id": "string",
          "node_info": {
            "base_info": {
              "arch": "x86",
              "availability_zone": "string",
              "instance_type": "single",
              "role": "string",
              "status": "string"
            },
            "spec": {
              "node_type": "micro"
            },
            "vpc": {
              "custom_node_ip": "string",
              "security_group_id": "2a1f7fc8-3307-42a7-aa6f-42c8b9b8f8c5",
              "subnet_id": "54886391-4bf0-443a-8145-e2bfacfdf5ca",
              "vpc_id": "ab155e40-35f2-4463-b22b-c67a56e2fbb9"
            }
          },
          "period_order": {
            "is_auto_renew": 0,
            "period_num": 0,
            "period_type": 2
          },
          "policy_config": {
            "conflict_policy": "ignore",
            "data_sync_topology_type": "one2one",
            "ddl_trans": true,
            "dml_types": "string",
            "filter_ddl_policy": "drop_database",
            "increment_read_mode": "string",
            "index_trans": true,
            "is_create_table_with_index": true,
            "support_ddl_info": "CREATE_TABLE",
            "sync_type_policy": "string"
          },
          "source_endpoint": [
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
          "speed_limit": [
            {
              "begin": "01:00",
              "end": "15:59",
              "speed": "50"
            }
          ],
          "target_endpoint": [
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
          "tuning_params": {
            "full_sync": {
              "{*}": "value"
            },
            "incre_apply": {
              "{*}": "value"
            },
            "incre_capture": {
              "{*}": "value"
            },
            "incre_relay": {
              "{*}": "value"
            },
            "recovery": true
          },
          "user_migration": {
            "is_migrate_user": true,
            "is_set_password": true,
            "password": "string",
            "role_list": [
              {
                "role": "string"
              }
            ],
            "user_list": [
              {
                "account": "string",
                "id": "string",
                "is_set_password": true,
                "password": "string"
              }
            ]
          }
        },
        "type": ""
      }
    ]
  },
  "path": {
    "async_job_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DRS UpdateBatchAsyncJobs/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 202) fields:

```text
  jobs.[N].id
    string    Task ID.
  jobs.[N].name
    string    Task name.
  jobs.[N].status
    string    Operation result.
    Values: **success** and **failed**
  jobs.[N].error_code
    string    Error code.
  jobs.[N].error_msg
    string    Error message.
```

## Output Examples

### Successful response example (HTTP 202)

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
### Error response example (HTTP 400)

```json
{
  "error_code": "DRS.10000001",
  "error_msg": "Failed."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
