# ShowJobDetail

This API is used to query task details.

- Service: DRS (DRS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/jobs/{{job_id}}`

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
    required    string    query    Type of task details. Values:
    - overview: task overview.
    - detail: basic task information.
    - network: connection testing result, which must be used together with the **query_id** parameter.
    - precheck: pre-check result, which must be used together with the **query_id** parameter.
    - progress: task progress information.
    - log: task log information. Pagination query parameters **offset** and **limit** are supported.
    - compare: a comparison task.
    - file: object import information.
    - is_writable: Result for disabling read-only for the destination database.
    - cloud_connection: the connectivity test of workload replay from other clouds, which must be used together with the **query_id** parameter.
    - diagnosis: quick diagnosis result, which must be used together with the **query_id** parameter.
    - diagnosis_history: quick diagnosis result history, which must be used together with the **query_id** parameter.
    - repair_progress: data repair progress, which must be used together with the **query_id** parameter.
    - repair_detail: data repair details, which must be used together with the **query_id** parameter.
    - repair_export_status: data repair SQL export status, which must be used together with the **compare_task_id** parameter.
  --compare_detail_type
    optional    string    query    Comparison result type. The value can be:
    - compare: The comparison is complete.
    - uncompare: The comparison cannot be performed.
  --compare_task_id
    optional    string    query    ID of a comparison task.
  --compare_type
    optional    string    query    Type of a comparison task.
    - object_compare: object-level comparison.
    - line_compare: row comparison.
    - content_compare: value comparison.
    - data_compare: data-level comparison.
  --limit
    optional    integer    query    Maximum number of records that can be returned.
    
    Note: Pagination query is supported for task details of some types. This parameter can be specified to control pagination query.
  --log_level
    optional    string    query    This API is used to query the log level. The value can be:
    - **Info**: information
    - **Warning**: warning
    - **Error**: error
  --object_type
    optional    string    query    Type of comparison details. The value can be:
    - DB: database-level comparison details.
    - TABLE: table-level comparison details.
    - INDEX: index comparison details.
  --offset
    optional    integer    query    Offset. The records after this offset will be queried.
    
    Note: Pagination query is supported for task details of some types. This parameter can be specified to control pagination query.
  --query_id
    optional    string    query    Query ID, which is used to query task details.
    
    Note: For task details of some types, query the operation result based on the **query_id** returned by the request that triggers the operation.
  --query_type
    optional    string    query    Comparison task query. The value can be:
    - overview: comparison task overview.
    - list: list of data comparison tasks.
    - detail: comparison details.
    - diff: inconsistency details.
  --source_db_name
    optional    string    query    Name of the source database for data comparison.
  --target_db_name
    optional    string    query    Name of the destination database for data comparison.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DRS ShowJobDetail/v5 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DRS ShowJobDetail/v5 --skeleton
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
    "compare_detail_type": "value",
    "compare_task_id": "value",
    "compare_type": "value",
    "limit": 1,
    "log_level": "value",
    "object_type": "value",
    "offset": 1,
    "query_id": "value",
    "query_type": "value",
    "source_db_name": "value",
    "target_db_name": "value",
    "type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DRS ShowJobDetail/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  job.id
    string    Task ID.
  job.status
    string    Task status.
    - **CREATING**: The task is being created.
    - **CREATE_FAILED**: The task creation fails.
    **CONFIGURATION**: The task is being configured.
    - **STARTJOBING**: The task is being started.
    - **WAITING_FOR_START**: The task is waiting to be started.
    - **START_JOB_FAILED**: The task fails to be started.
    - **PAUSING**: The task is paused.
    - **FULL_TRANSFER_STARTED**: Full migration or synchronization starts. Task initialization is in progress in the DR scenario.
    - **FULL_TRANSFER_FAILED**: Full migration or synchronization fails. Task initialization fails in the DR scenario.
    - **FULL_TRANSFER_COMPLETE**: Full migration or synchronization is complete. Task initialization is complete in the DR scenario.
    - **INCRE_TRANSFER_STARTED**: Incremental migration or synchronization starts. Disaster recovery is in progress in the DR scenario.
    - **INCRE_TRANSFER_FAILED**: Incremental migration or synchronization fails. An exception occurs in the DR scenario.
    - **RELEASE_RESOURCE_STARTED**: The task is being stopped.
    - **RELEASE_RESOURCE_FAILED**: The task fails to be stopped.
    - **RELEASE_RESOURCE_COMPLETE**: The task is stopped.
    - **REBUILD_NODE_STARTED**: The task is being recovered.
    - **REBUILD_NODE_FAILED**: The task fails to be recovered.
    - **CHANGE_JOB_STARTED**: The task is being changed.
    - **CHANGE_JOB_FAILED**: The task fails to be changed.
    - **DELETED**: The task has been deleted.
    - **CHILD_TRANSFER_STARTING**: The subtask is being started.
    - **CHILD_TRANSFER_STARTED**: The subtask is being migrated.
    - **CHILD_TRANSFER_COMPLETE**: The subtask migration is complete.
    - **CHILD_TRANSFER_FAILED**: The subtask fails to be migrated.
    - **RELEASE_CHILD_TRANSFER_STARTED**: The subtask is being stopped.
    - **RELEASE_CHILD_TRANSFER_COMPLETE**: The subtask is stopped.
    - **NODE_UPGRADE_START**: The upgrade starts.
    - **NODE_UPGRADE_COMPLETE**: The upgrade is complete.
    - **NODE_UPGRADE_FAILED**: The upgrade fails.
  job.create_time
    string    Task creation time.
  job.total_count
    integer    Total number of items in the list, which is irrelevant to pagination.
  job.master_job_id
    string    ID of the primary task.
  job.base_info.name
    string    Task name.
    The task name can be 4 to 50 characters in length. It is case-insensitive and can contain only letters, digits, hyphens (-), and underscores (_).
    - Minimum length: 4
    - Maximum length: 50
  job.base_info.job_type
    string    Task scenario. The value can be:
    - **migration**: real-time migration.
    - **sync**: real-time synchronization.
    - **cloudDataGuard**: real-time disaster recovery.
  job.base_info.multi_write
    boolean    Whether the DR type is dual-active. Notes:
    - This parameter is mandatory when **job_type** is set to **cloudDataGuard**. If the DR type is dual-active, the value of **multi_write** is **true**. Otherwise, the value is **false**.
    - If **job_type** is set to other values, **multi_write** is optional.
  job.base_info.engine_type
    string    Engine type. Values:
    - oracle-to-gaussdbv5: Data synchronization from Oracle to GaussDB Distributed.
    - redis-to-gaussredis: Data migration from Redis to GeminiDB Redis.
    - rediscluster-to-gaussredis: Data migration from Redis Cluster to GeminiDB Redis.
    - mysql-to-mysql: Data synchronization from MySQL to MySQL.
  job.base_info.job_direction
    string    Migration direction. The value can be:
    - **up**: to-the-cloud scenarios and DR scenarios where the current cloud is the standby.
    - **down**: out-of-cloud scenarios and DR scenarios where the current cloud is the active.
    - **non-dbs**: self-built databases.
  job.base_info.task_type
    string    Migration type. The value can be:
    - **FULL_TRANS**: full migration.
    - **FULL_INCR_TRANS**: full+incremental migration.
    - **INCR_TRANS**: incremental migration.
  job.base_info.net_type
    string    Network type. The value can be:
    - eip: public network.
    - vpc: VPC network. The VPC network is not available in DR scenarios.
    - vpn: VPN and Direct Connect.
  job.base_info.charging_mode
    string    Billing mode. The default value is Pay-per-use. The value can be:
    - period: yearly/monthly billing.
    - on_demand: pay-per-use billing.
  job.base_info.enterprise_project_id
    string    Enterprise project ID.
    The default value is "0", indicating the default enterprise project.
  job.base_info.description
    string    Task description.
    The task description can contain a maximum of 256 characters and cannot contain the following special characters: !<>'&"\
  job.base_info.start_time
    string    Scheduled start time of a task.
  job.base_info.expired_days
    string    Number of days after which an abnormal task automatically stops. The unit is day. The value ranges from 14 to 100. If this parameter is not transferred, the default value is **14*.
  job.base_info.tags.[N].key
    string    Tag key.
    The value can contain a maximum of 36 characters, including letters, digits, underscores (_), and hyphens (-).
  job.base_info.tags.[N].value
    string    The tag value. A tag value can contain letters, digits, spaces, and any of the following characters: _.:/=+-@
  job.base_info.is_open_fast_clean
    boolean    Specifies whether to enable binlog clearing for RDS for MySQL/MariaDB.
  job.source_endpoint.[N].db_type
    string    Database type. Values:
    - oracle: Oracle.
    - gaussdbv5: GaussDB Distributed.
    - redis: Redis.
    - rediscluster: Redis Cluster.
    - gaussredis: GeminiDB Redis.
    - mysql: MySQL.
  job.source_endpoint.[N].endpoint_type
    string    DB instance type. The value can be:
    - offline: indicates an on-premises database.
    - ecs: indicates a database built on Huawei Cloud ECSs.
    - cloud: indicates a Huawei Cloud database.
  job.source_endpoint.[N].endpoint_role
    string    DB instance role. The value can be:
    - **so**: indicates the source database.
    - **ta**: indicates the destination database.
  job.source_endpoint.[N].endpoint.id
    string    Database information ID.
  job.source_endpoint.[N].endpoint.endpoint_name
    string    Database scenario type. The value can be one of the following:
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
  job.source_endpoint.[N].endpoint.ip
    string    Database IP address.Constraints:- If the database is a self-managed MongoDB database, use colons (:) to separate the database IP address and port number, and use commas (,) to separate multiple values. A maximum of three IP addresses or domain names are supported.- If the database is a DDS DB instance, use colons (:) to separate a database IP address and port number, and use commas (,) to separate multiple values.- If the database is a cluster Redis database, enter the IP addresses and port numbers of all shards in the source cluster Redis database. Use colons (:) to separate a database IP address and port number, and use commas (,) to separate multiple values. You are advised to enter the IP address of the slave node of a cluster shard. A maximum of 32 IP addresses or domain names can be entered. Separate multiple values with commas (,).Example:- MySQL: ip- MongoDB: ip:port,ip:port,ip:port- DDS: ip:port,ip:port- Cluster Redis: ip:port,ip:port
  job.source_endpoint.[N].endpoint.db_port
    string    Database port.
    
    The value is an integer ranging from 1 to 65535.
  job.source_endpoint.[N].endpoint.db_user
    string    Database username.
  job.source_endpoint.[N].endpoint.db_password
    string    Database password.
  job.source_endpoint.[N].endpoint.instance_id
    string    ID of a Huawei Cloud DB instance.
  job.source_endpoint.[N].endpoint.instance_name
    string    Name of a Huawei Cloud DB instance.
  job.source_endpoint.[N].endpoint.db_name
    string    Database name. Example:
    - oracle: serviceName.orcl.
  job.source_endpoint.[N].cloud.region
    string    Specifies the region ID. This parameter is mandatory when the DB instance is a database built on Huawei Cloud ECS or Huawei Cloud database. For details, see "Regions and Endpoints."
    Note: If the region has subprojects, the region ID is a combination of regional project ID and subproject ID, which are combined by an underscore (_), for example, cn-north-4_abc.
  job.source_endpoint.[N].cloud.project_id
    string    Project ID of a tenant in a region. For details about how to obtain the project ID, see "Obtaining a Project ID".
  job.source_endpoint.[N].cloud.az_code
    string    Name of the AZ where the database is located.
  job.source_endpoint.[N].vpc.vpc_id
    string    ID of the VPC of the DB instance. To obtain the ID, perform the following steps:
    Method 1: Log in to the VPC console and view the VPC ID on the VPC details page.
    Method 2: Query the VPC ID through the VPC API. For details, see "Querying VPCs."
  job.source_endpoint.[N].vpc.subnet_id
    string    ID of the subnet of the DB instance. To obtain the ID, perform the following steps:
    Method 1: Log in to VPC console and click the target subnet on the **Subnets** page. You can view the network ID on the displayed page.
    Method 2: Query the subnet ID through the VPC API. For details, see "Querying Subnets."
  job.source_endpoint.[N].vpc.security_group_id
    string    ID of the security group of the DB instance. To obtain the ID, perform the following steps:
    Method 1: Log in to the VPC console and view the security group ID on the security group details page.
    Method 2: Query the security group ID through the VPC API. For details, see "Querying Security Groups."
  job.source_endpoint.[N].config.is_target_readonly
    boolean    Whether the destination DB instance can be read-only.- This parameter is valid only when **job_direction** is set to **up** during MySQL migration and DR. In the single-DR scenario, this parameter is mandatory and set to **true** if the current cloud is a standby cloud. If this parameter is not specified, the default value is **true**.
  job.source_endpoint.[N].config.node_num
    integer    Number of subtasks connected to the source cluster Redis in the scenario of data migration from cluster Redis to GeminiDB Redis. The value ranges from 1 to 16 and cannot be greater than the number of shards in the source cluster Redis database. You are advised to set one subtask to connect to four shards in the source cluster.
  job.source_endpoint.[N].ssl.ssl_link
    boolean    Whether SSL is enabled. If SSL is enabled, the value of this parameter is **true**.
  job.source_endpoint.[N].ssl.ssl_cert_name
    string    SSL certificate name.
  job.source_endpoint.[N].ssl.ssl_cert_key
    string    SSL certificate content, which is encrypted using Base64.
  job.source_endpoint.[N].ssl.ssl_cert_check_sum
    string    The checksum value of the SSL certificate, which is used for backend verification. This parameter is mandatory for secure connection to the source database.
  job.source_endpoint.[N].ssl.ssl_cert_password
    string    SSL certificate password. This parameter is mandatory if the certificate file name extension is .p12.
  job.source_endpoint.[N].customized_dns.is_set_dns
    boolean    Specifies whether to set your own DNS server.
  job.source_endpoint.[N].customized_dns.set_dns_action
    string    Behavior of setting your own DNS server.
    - add: Add a customized DNS server IP address.
    - keep: Retain the DNS server IP address.
    - update: Update the customized DNS server IP address. (The update takes effect when the DNS server IP address changes.)
    - recover: Restore the default DNS server IP address. (Restoration may cause domain name resolution failures. Exercise caution when performing this operation.)
  job.source_endpoint.[N].customized_dns.dns_ip
    string    This API is used to set DNS server IP address.
  job.target_endpoint.[N].db_type
    string    Database type. Values:
    - oracle: Oracle.
    - gaussdbv5: GaussDB Distributed.
    - redis: Redis.
    - rediscluster: Redis Cluster.
    - gaussredis: GeminiDB Redis.
    - mysql: MySQL.
  job.target_endpoint.[N].endpoint_type
    string    DB instance type. The value can be:
    - offline: indicates an on-premises database.
    - ecs: indicates a database built on Huawei Cloud ECSs.
    - cloud: indicates a Huawei Cloud database.
  job.target_endpoint.[N].endpoint_role
    string    DB instance role. The value can be:
    - **so**: indicates the source database.
    - **ta**: indicates the destination database.
  job.target_endpoint.[N].endpoint.id
    string    Database information ID.
  job.target_endpoint.[N].endpoint.endpoint_name
    string    Database scenario type. The value can be one of the following:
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
  job.target_endpoint.[N].endpoint.ip
    string    Database IP address.Constraints:- If the database is a self-managed MongoDB database, use colons (:) to separate the database IP address and port number, and use commas (,) to separate multiple values. A maximum of three IP addresses or domain names are supported.- If the database is a DDS DB instance, use colons (:) to separate a database IP address and port number, and use commas (,) to separate multiple values.- If the database is a cluster Redis database, enter the IP addresses and port numbers of all shards in the source cluster Redis database. Use colons (:) to separate a database IP address and port number, and use commas (,) to separate multiple values. You are advised to enter the IP address of the slave node of a cluster shard. A maximum of 32 IP addresses or domain names can be entered. Separate multiple values with commas (,).Example:- MySQL: ip- MongoDB: ip:port,ip:port,ip:port- DDS: ip:port,ip:port- Cluster Redis: ip:port,ip:port
  job.target_endpoint.[N].endpoint.db_port
    string    Database port.
    
    The value is an integer ranging from 1 to 65535.
  job.target_endpoint.[N].endpoint.db_user
    string    Database username.
  job.target_endpoint.[N].endpoint.db_password
    string    Database password.
  job.target_endpoint.[N].endpoint.instance_id
    string    ID of a Huawei Cloud DB instance.
  job.target_endpoint.[N].endpoint.instance_name
    string    Name of a Huawei Cloud DB instance.
  job.target_endpoint.[N].endpoint.db_name
    string    Database name. Example:
    - oracle: serviceName.orcl.
  job.target_endpoint.[N].cloud.region
    string    Specifies the region ID. This parameter is mandatory when the DB instance is a database built on Huawei Cloud ECS or Huawei Cloud database. For details, see "Regions and Endpoints."
    Note: If the region has subprojects, the region ID is a combination of regional project ID and subproject ID, which are combined by an underscore (_), for example, cn-north-4_abc.
  job.target_endpoint.[N].cloud.project_id
    string    Project ID of a tenant in a region. For details about how to obtain the project ID, see "Obtaining a Project ID".
  job.target_endpoint.[N].cloud.az_code
    string    Name of the AZ where the database is located.
  job.target_endpoint.[N].vpc.vpc_id
    string    ID of the VPC of the DB instance. To obtain the ID, perform the following steps:
    Method 1: Log in to the VPC console and view the VPC ID on the VPC details page.
    Method 2: Query the VPC ID through the VPC API. For details, see "Querying VPCs."
  job.target_endpoint.[N].vpc.subnet_id
    string    ID of the subnet of the DB instance. To obtain the ID, perform the following steps:
    Method 1: Log in to VPC console and click the target subnet on the **Subnets** page. You can view the network ID on the displayed page.
    Method 2: Query the subnet ID through the VPC API. For details, see "Querying Subnets."
  job.target_endpoint.[N].vpc.security_group_id
    string    ID of the security group of the DB instance. To obtain the ID, perform the following steps:
    Method 1: Log in to the VPC console and view the security group ID on the security group details page.
    Method 2: Query the security group ID through the VPC API. For details, see "Querying Security Groups."
  job.target_endpoint.[N].config.is_target_readonly
    boolean    Whether the destination DB instance can be read-only.- This parameter is valid only when **job_direction** is set to **up** during MySQL migration and DR. In the single-DR scenario, this parameter is mandatory and set to **true** if the current cloud is a standby cloud. If this parameter is not specified, the default value is **true**.
  job.target_endpoint.[N].config.node_num
    integer    Number of subtasks connected to the source cluster Redis in the scenario of data migration from cluster Redis to GeminiDB Redis. The value ranges from 1 to 16 and cannot be greater than the number of shards in the source cluster Redis database. You are advised to set one subtask to connect to four shards in the source cluster.
  job.target_endpoint.[N].ssl.ssl_link
    boolean    Whether SSL is enabled. If SSL is enabled, the value of this parameter is **true**.
  job.target_endpoint.[N].ssl.ssl_cert_name
    string    SSL certificate name.
  job.target_endpoint.[N].ssl.ssl_cert_key
    string    SSL certificate content, which is encrypted using Base64.
  job.target_endpoint.[N].ssl.ssl_cert_check_sum
    string    The checksum value of the SSL certificate, which is used for backend verification. This parameter is mandatory for secure connection to the source database.
  job.target_endpoint.[N].ssl.ssl_cert_password
    string    SSL certificate password. This parameter is mandatory if the certificate file name extension is .p12.
  job.target_endpoint.[N].customized_dns.is_set_dns
    boolean    Specifies whether to set your own DNS server.
  job.target_endpoint.[N].customized_dns.set_dns_action
    string    Behavior of setting your own DNS server.
    - add: Add a customized DNS server IP address.
    - keep: Retain the DNS server IP address.
    - update: Update the customized DNS server IP address. (The update takes effect when the DNS server IP address changes.)
    - recover: Restore the default DNS server IP address. (Restoration may cause domain name resolution failures. Exercise caution when performing this operation.)
  job.target_endpoint.[N].customized_dns.dns_ip
    string    This API is used to set DNS server IP address.
  job.alarm_notify.alarm_to_user
    boolean    Whether to notify users of alarms.
  job.alarm_notify.topic_urn
    string    SMN topic URN.
  job.alarm_notify.delay_time
    integer    Delay threshold, in seconds. The value can be one of the following:- Minimum value: 1- Maximum value: 3600- Default value: 0- Note:1. A synchronization delay is a time difference (in seconds) of synchronization between the source and destination databases.2. If the delay exceeds a specified value and lasts for six minutes, DRS will send notifications to the specified recipients. In the early stages of an incremental migration, more delay is normal because more data is waiting to be synchronized. In this situation, no notifications will be sent.3. This option is available only for full+incremental tasks.
  job.alarm_notify.rpo_delay
    integer    RPO delay threshold, in seconds. The value can be one of the following:- Minimum value: 1- Maximum value: 3600- Default value: 0- Note:If the RPO synchronization delay between the service database and DRS instance exceeds the threshold you specify for more than 6 minutes, DRS will notify specified recipients. In the early stages of an incremental DR, more delay is normal because more data is waiting to be synchronized. In this situation, no notifications will be sent.
  job.alarm_notify.rto_delay
    integer    RTO delay threshold, in seconds. The value can be:
    - Minimum value: 1
    - Maximum value: 3600
    - Default value: 0
    - Note:
    If the RTO synchronization delay between the DRS instance and DR database exceeds the threshold you specify for more than 6 minutes, DRS will notify specified recipients.
  job.speed_limit.[N].begin
    string    Start time (UTC) of flow control. The start time is an integer in hh:mm format and the minutes part is ignored. hh indicates the hour, for example, 01:00.
  job.speed_limit.[N].end
    string    End time (UTC) in the format of hh:mm, for example, 15:59. The value must end with 59.
  job.speed_limit.[N].speed
    string    Speed. The value ranges from 1 to 9,999, in MB/s.
  job.user_migration.is_migrate_user
    boolean    Whether to migrate users.
  job.user_migration.is_set_password
    boolean    Whether to reset a unified password. The value can be:
    - true: Reset a unified password.
    - false: Do not reset a unified password.
    The following scenarios are supported:
    - Real-time migration: MySQL migration.
  job.user_migration.password
    string    Unified password. This parameter is mandatory when **is_set_password** is set to **true**.
    The password cannot be empty.
  job.user_migration.user_list.[N].id
    string    User ID.
  job.user_migration.user_list.[N].account
    string    User.
  job.user_migration.user_list.[N].is_set_password
    boolean    Whether to reset the user password. The following scenarios are supported:
    - Real-time migration: MySQL migration.
  job.user_migration.user_list.[N].password
    string    New password. This parameter is mandatory when **is_set_password** is set to **true**. The password cannot be empty.
  job.user_migration.role_list.[N].role
    string    Role.
  job.policy_config.filter_ddl_policy
    string    DDL filtering policy. The value can be:
    - drop_database
    
    Scenarios:
    - Real-time migration: For MySQL migration, this parameter can be set to "", indicating that DROP DATABASE is not filtered.
    - Real-time synchronization: For MySQL synchronization, this parameter can only be set to **drop_database**.
  job.policy_config.conflict_policy
    string    Incremental conflict policy. The conflict policy refers to the conflict handling policy during incremental synchronization. By default, conflicts in the full synchronization phase are ignored. The value can be:
    - **ignore**: Ignore the conflict. The system will ignore the conflicting data and continue the subsequent synchronization process. 	
    - **stop**: The conflict fails. The synchronization task will be stopped and fail. You can view the details in synchronization logs. 	
    **overwrite**: Overwrite the existing data with the synchronized data. Conflicting data will be overwritten.
    
    Scenarios:
    - Real-time migration: Not supported.
    - Real-time synchronization: Supported.
  job.policy_config.index_trans
    boolean    Object synchronization scope: indicates whether to synchronize normal indexes. By default, DRS synchronizes the primary key or unique index. A normal index refers to an index other than the primary key or unique index. The value can be:
    - true: All indexes will be synchronized.
    - false: Only primary key or unique indexes are synchronized.
  job.policy_config.ddl_trans
    boolean    Object synchronization scope: indicates whether to synchronize DDLs in the incremental phase. The value can be:
    - true: DDLs are synchronized in the incremental phase.
    - false: DDLs are not synchronized in the incremental phase.
  job.policy_config.data_sync_topology_type
    string    Data synchronization topology. Data synchronization supports multiple synchronization topologies. You can plan your synchronization instances based on service requirements. Reference link. The value can be:
    - one2one: one-to-one.
    - one2many: one-to-many.
    - many2one: many-to-one.
  job.policy_config.support_ddl_info
    string    DDLs to be synchronized in the incremental phase. The value can be one of the following:- "CREATE_TABLE,ADD_COLUMN,MODIFY_COLUMN,CHANGE_COLUMN,DROP_INDEX,ADD_INDEX,CREATE_INDEX,RENAME_INDEX".- Description:- CREATE_TABLE: Create a table.- ADD_COLUMN: Add a column.- MODIFY_COLUMN: Modify column attribute.- CHANGE_COLUMN: Change column attribute.- DROP_INDEX: Delete an index.- ADD_INDEX: Add an index.- CREATE_INDEX: Create an index.- RENAME_INDEX: Rename an index.- Notes:1. In one-to-one and one-to-many scenarios, if the DDL usage of the source and destination databases must be consistent, high-risk DDLs must be synchronized.2. In one-to-one and one-to-many scenarios, if a high-risk DDL is not required, do not select the DDL. In this case, DRS will intercept and filter out the DDL to protect the destination data. However, filtering out a DDL may cause synchronization failure, for example, filtering out the DROP COLUMN operation.3. In many-to-one data synchronization scenarios, it is a best practice to only synchronize the ADD COLUMN operation. If this practice is not followed, tasks may fail or data may be inconsistent due to changes in the destination table. Typical failure scenarios are as follows: Synchronizing the TRUNCATE operation clears all destination data; Synchronizing the ADD INDEX operation locks the destination table; Synchronizing the RENAME operation causes other task failure because the destination table cannot be found; Synchronizing the MODIFY COLUMN operation causes other task failure due to incompatible data types.
  job.policy_config.sync_type_policy
    string    Synchronization object type. The value can be **supportAllType** (synchronizing all types), **tableData** (synchronizing data), **tableStructure** (synchronizing table structures), or **constraintData** (synchronizing indexes).Note: Except **supportAllType**, other types can be specified together, for example, **tableData,tableStructure**.
  job.policy_config.increment_read_mode
    string    Incremental log reading mode for synchronization from Oracle to GaussDB: logminer or xstream.
  job.policy_config.dml_types
    string    DML synchronization type.
  job.policy_config.is_create_table_with_index
    boolean    Specifies whether to create indexes along with the table structure.
  job.db_param.common.[N].key
    string    Database parameter name.
    Values: **binlog_cache_size**, **binlog_stmt_cache_size**, **bulk_insert_buffer_size**, **innodb_buffer_pool_size**, **key_buffer_size**, **long_query_time**, **query_cache_type**, **read_buffer_size**, **read_rnd_buffer_size**, **sort_buffer_size**, **sync_binlog**, and **innodb_buffer_pool_instances**
  job.db_param.common.[N].target_value
    string    Parameter value of the destination database.
  job.db_param.performance.[N].key
    string    Database parameter name.
    Values: **binlog_cache_size**, **binlog_stmt_cache_size**, **bulk_insert_buffer_size**, **innodb_buffer_pool_size**, **key_buffer_size**, **long_query_time**, **query_cache_type**, **read_buffer_size**, **read_rnd_buffer_size**, **sort_buffer_size**, **sync_binlog**, and **innodb_buffer_pool_instances**
  job.db_param.performance.[N].target_value
    string    Parameter value of the destination database.
  job.tuning_params.full_sync.[N].param_name
    string    Parameter name.
  job.tuning_params.full_sync.[N].param_value
    string    Parameter value.
  job.tuning_params.full_sync.[N].availability
    boolean    Whether it is available.
  job.tuning_params.incre_capture.[N].param_name
    string    Parameter name.
  job.tuning_params.incre_capture.[N].param_value
    string    Parameter value.
  job.tuning_params.incre_capture.[N].availability
    boolean    Whether it is available.
  job.tuning_params.incre_apply.[N].param_name
    string    Parameter name.
  job.tuning_params.incre_apply.[N].param_value
    string    Parameter value.
  job.tuning_params.incre_apply.[N].availability
    boolean    Whether it is available.
  job.tuning_params.incre_relay.[N].param_name
    string    Parameter name.
  job.tuning_params.incre_relay.[N].param_value
    string    Parameter value.
  job.tuning_params.incre_relay.[N].availability
    boolean    Whether it is available.
  job.period_order.period_type
    integer    Subscription period type. The value can be:
    - **2**: indicates that the service is subscribed by month.
    - **3**: indicates that the service is subscribed by year.
  job.period_order.period_num
    integer    Number of subscription periods. This parameter depends on the value of **period_type**. For example:
    - When **period_type** is set to 2, the value 1 indicates one month.
    - When **period_type** is set to 3, the value 1 indicates one year.
  job.period_order.is_auto_renew
    integer    Whether auto renewal is enabled. The value can be:
    - **0**: No (Default value. You must manually pay the order.)
    - **1**: The order will be automatically paid.
  job.node_info.spec.node_type
    string    Instance specifications code. The value can be:
    - micro: minimum specification.
    - small: small specification.
    - medium: medium specification.
    - high: large specification.
  job.node_info.vpc.vpc_id
    string    ID of the VPC where the DRS instance is located.
  job.node_info.vpc.subnet_id
    string    ID of the subnet where the DRS instance is located.
  job.node_info.vpc.custom_node_ip
    string    IP address of the DRS instance to be created. Use commas (,) to separate multiple values. Only IPv4 addresses are supported. To obtain the IP address, perform the following steps:
    - Method 1: Log in to the VPC console and click the target subnet on the **Subnets** page. View the subnet CIDR block and select an IP address that is not in use.
    - Method 2: Call the API for querying private IP addresses. For details, see "Querying Private IP Addresses". Select a private IP address whose **device_owner** is left blank.
  job.node_info.vpc.security_group_id
    string    ID of the security group associated with the DRS instance.
  job.node_info.base_info.instance_type
    string    Instance type. The value can be:
    - single: single-node.
    - ha: primary/standby.
  job.node_info.base_info.arch
    string    CPU architecture. The value can be:
    - x86
    - arm
  job.node_info.base_info.availability_zone
    string    AZ ID.
    If the task instance is not a single instance, you need to specify an AZ for each node of the instance and separate the AZs with commas (,). Example:
    - If the instance type is set to **single**, the value can be **cn-north-4a**.
    - If the instance type is set to **HA**, the value can be **cn-north-4a,cn-north-4b**.
  job.node_info.base_info.status
    string    Status.
    **CREATING**: The task is being created. **CREATE_FAILED**: The task failed to be created. **CONFIGURATION**: The task is being configured. **WAITING_FOR_START**: The task is waiting for starting. **RELEASE_RESOURCE_COMPLETE**: The task is completed. **DELETED**: The task is deleted. **INCRE_TRANSFER_STARTED**: The incremental migration is in progress. **INCRE_TRANSFER_FAILED**: The incremental migration failed. **FULL_TRANSFER_STARTED**: The full migration is in progress. **FULL_TRANSFER_COMPLETE**: The full migration is completed. **PAUSING**: The task is paused. **FULL_TRANSFER_FAILED**: The full migration failed.
  job.node_info.base_info.role
    string    Primary/Standby role of a task.
  job.logs.[N].level
    string    Log level.
  job.logs.[N].message
    string    Log information.
  job.logs.[N].create_time
    string    Log time.
  job.network_results.[N].ip
    string    IP address for connection test.
  job.network_results.[N].success
    boolean    Whether the connection test is successful.
  job.network_results.[N].result
    string    Connection test result.
  job.network_results.[N].status
    string    Whether the connection test is successful. The value can be:
    - **success**: The connection test is successful.
    - **failed**: The connection test fails.
  job.network_results.[N].error_code
    string    Error code of the connection test failure.
  job.network_results.[N].error_msg
    string    Error message of the connection test failure.
  job.precheck_result.result
    boolean    Whether the pre-check items are passed.
  job.precheck_result.process
    string    Pre-check progress, in percentage.
  job.precheck_result.total_passed_rate
    string    Percentage of passed pre-checks.
  job.precheck_result.rds_instance_id
    string    DB instance ID.
  job.precheck_result.job_direction
    string    Migration direction.
  job.precheck_result.precheck_results.[N].item
    string    Check item.
  job.precheck_result.precheck_results.[N].result
    string    Check result. The value can be:
    - PASSED: The check is passed.
    - ALARM: There are check items to be confirmed.
    - FAILED: The check fails.
  job.precheck_result.precheck_results.[N].failed_reason
    string    Failure cause.
  job.precheck_result.precheck_results.[N].data
    string    Failure data.
  job.precheck_result.precheck_results.[N].raw_error_msg
    string    Failure details.
  job.precheck_result.precheck_results.[N].group
    string    Check item group.
  job.precheck_result.precheck_results.[N].is_support_skip
    boolean    Whether to skip the check.
  job.precheck_result.precheck_results.[N].is_skipped
    boolean    Skipped.
  job.precheck_result.precheck_results.[N].failed_sub_jobs.[N].id
    string    Subtask ID.
  job.precheck_result.precheck_results.[N].failed_sub_jobs.[N].name
    string    Subtask name.
  job.precheck_result.precheck_results.[N].failed_sub_jobs.[N].check_result
    string    Subtask check result.
  job.progress_info.progress
    string    Migration comparison progress in percentage.
  job.progress_info.incr_trans_delay
    string    Incremental migration delay (unit: s).
  job.progress_info.incr_trans_delay_millis
    string    Incremental migration delay (unit: ms).
  job.progress_info.task_mode
    string    Migration type.
  job.progress_info.transfer_status
    string    Migration status.
    **CREATING**: The task is being created. **CREATE_FAILED**: The task creation failed. **CONFIGURATION**: The task is being configured. **STARTJOBING**: The task is being started. **WAITING_FOR_START**: The task is waiting for starting. **START_JOB_FAILED**: The task failed to be started. **PAUSING**: The task is paused. **FULL_TRANSFER_STARTED**: Full migration or synchronization starts. Task initialization is in progress in the DR scenario. **FULL_TRANSFER_FAILED**: Full migration or synchronization failed. Task initialization failed in the DR scenario. **FULL_TRANSFER_COMPLETE**: Full migration or synchronization is complete. Task initialization is complete in the DR scenario. **INCRE_TRANSFER_STARTED**: Incremental migration or synchronization starts. Disaster recovery is in progress in the DR scenario. **INCRE_TRANSFER_FAILED**: Incremental migration or synchronization failed. An exception occurs in the DR scenario. **RELEASE_RESOURCE_STARTED**: The task is being stopped. **RELEASE_RESOURCE_FAILED**: The task failed to be stopped. **RELEASE_RESOURCE_COMPLETE**: The task is stopped. **REBUILD_NODE_STARTED**: The task is being recovered. **REBUILD_NODE_FAILED**: The task failed to be recovered. **CHANGE_JOB_STARTED**: The task is being changed. **CHANGE_JOB_FAILED**: The task failed to be changed. **DELETED**: The task is deleted. **CHILD_TRANSFER_STARTING**: The subtask is being started. **CHILD_TRANSFER_STARTED**: The subtask is being migrated. **CHILD_TRANSFER_COMPLETE**: The subtask migration is complete. **CHILD_TRANSFER_FAILED**: The subtask failed to be migrated. **RELEASE_CHILD_TRANSFER_STARTED**: The subtask is being stopped. **RELEASE_CHILD_TRANSFER_COMPLETE**: The subtask is stopped. **NODE_UPGRADE_START**: The upgrade starts. **NODE_UPGRADE_COMPLETE**: The upgrade is complete. **NODE_UPGRADE_FAILED**: The upgrade failed.
  job.progress_info.process_time
    string    Migration time.
  job.progress_info.remaining_time
    string    Estimated remaining time.
  job.progress_info.progress_map.{*}.completed
    string    Progress.
  job.progress_info.progress_map.{*}.remaining_time
    string    Estimated remaining time.
  job.migration_object_progress_info.migration_object_overview.[N].type
    string    Type.
    **DATABASE**
    **SCHEMA**
    **PACKAGE**
    **TABLE**
    **COLUMN**
    **VIEW**
    **FUNCTION**
    **PROCEDURE**
    **ROUTINE**
    **TRIGGER**
    **INDEX**
    **TABLE_INDEX**: common index, aggregated based on tables
    **TABLE_RENAME_OR_COPY**: table renaming or copying
    **TABLE_STRUCTURE**
    **EVENT**
    **SYNONYM**: specific to SQL Server
    **TYPE**: user-defined type, specific to SQL Server
    **RULE**: specific to SQL Server
    **DEFAULT**: specific to SQL Server
    **PLAN_GUIDE**: execution plan, specific to SQL Server
    **FILE_GROUP**: specific to SQL Server
    **PARTITION_FUNCTION**: specific to SQL Server
    **SHARD_KEY**: specific to MongoDB
    **VALIDATOR**: specific to MongoDB
    **SEQUENCE**
    **MATVIEW**: materialized view
    **PARTITION_SCHEME**: specific to SQL Server
    **ACCOUNT**
    **EXTENSION**: specific to PostgreSQL
    **AGGREGATE**: specific to PostgreSQL
    **MATERIALIZED_VIEW**: specific to PostgreSQL
    **TEXT_SEARCH_DICTIONARY**: specific to PostgreSQL
    **CONVERSION**: specific to PostgreSQL
    **DATA_TYPE**: specific to PostgreSQL
    **TEXT_SEARCH_CONFIGURATION**: specific to PostgreSQL
    **STATISTICS_EXTENSION**: specific to PostgreSQL
    **MEMBERSHIP**: specific to PostgreSQL
    **EVENT_TRIGGER**: specific to PostgreSQL
    **COLLATION**: specific to PostgreSQL
    **TEXT_SEARCH_PARSER**: specific to PostgreSQL
    **PRIVILEGES**: specific to PostgreSQL
    **FOREIGN_KEY**: specific to PostgreSQL
    **ROLE**
  job.migration_object_progress_info.migration_object_overview.[N].src_count
    string    The amount of data to be migrated.
  job.migration_object_progress_info.migration_object_overview.[N].dst_count
    string    The amount of data migrated.
  job.migration_object_progress_info.migration_object_overview.[N].status
    string    Status.
    **NOT_START**: The task is not started. **TRANSFERING**: The task is being migrated. **COMPLETED**: The task is completed. **FAILED**: The task failed. **TRANSFER_WHEN_END**: The task is migrated after it stops.
  job.migration_object_progress_info.migration_object_overview.[N].start_time
    string    Start time.
  job.migration_object_progress_info.migration_object_overview.[N].end_time
    string    End time.
  job.migration_object_progress_info.create_time
    string    Data generation time.
  job.migration_object_progress_info.full_start_time
    string    Start time of a full migration.
  job.migration_object_progress_info.full_complete_time
    string    End time of a full migration.
  job.migration_object_progress_info.incr_start_time
    string    Start time of an incremental migration.
  job.migration_object_progress_info.end_time
    string    End time.
  job.metrics.job_id
    string    Task ID.
  job.metrics.node_id
    string    Instance ID.
  job.metrics.time_stamp
    string    Report time.
  job.metrics.cpu_util
    string    CPU usage.
  job.metrics.mem_util
    string    Memory usage.
  job.metrics.network_incoming_bytes_rate
    string    Network input throughput.
  job.metrics.network_outgoing_bytes_rate
    string    Network output throughput.
  job.metrics.disk_read_bytes_rate
    string    Disk read throughput.
  job.metrics.disk_write_bytes_rate
    string    Disk write throughput.
  job.metrics.apply_rows_rate
    string    Rows written into destination database per second.
  job.metrics.apply_transactions_rate
    string    DML TPS.
  job.metrics.apply_ddl_rate
    string    DDL TPS.
  job.metrics.apply_average_execute_time
    string    Average transaction execution duration
  job.metrics.apply_average_commit_time
    string    Average transaction commit duration.
  job.metrics.apply_current_state
    string    Synchronization status.
    **succeed**: synchronization succeeded; **failed**: synchronization failed; **processing**: synchronization in progress; **waiting**: waiting to be synchronized
  job.compare_result.objects_compare_overview_info.create_time
    string    Time when a comparison task is created.
  job.compare_result.objects_compare_overview_info.compare_results.[N].type
    string    Object type. The value can be:
    - **DB**: database.
    - **TABLE**: table.
    - **VIEW**: view.
    - **EVENT**: event.
    - **ROUTINE**: stored procedure and function.
    **INDEX**: index.
    **TRIGGER**: trigger.
    - **SYNONYM**: synonym.
    - **FUNCTION**: function.
    - **PROCEDURE**: stored procedure.
    - **TYPE**: user-defined type.
    - **RULE**: rule.
    - **DEFAULT_TYPE**: default value.
    - **PLAN_GUIDE**: execution plan.
    - **CONSTRAINT**: constraint.
    - **FILE_GROUP**: file group.
    - **PARTITION_FUNCTION**: partition function.
    - **PARTITION_SCHEME**: partition scheme.
    - **TABLE_COLLATION**: table collation.
    - **EXTENSIONS**: extension.
  job.compare_result.objects_compare_overview_info.compare_results.[N].source_count
    integer    The number of comparison items in the source database.
  job.compare_result.objects_compare_overview_info.compare_results.[N].target_count
    integer    The number of comparison items in the destination database.
  job.compare_result.objects_compare_overview_info.compare_results.[N].status
    string    Comparison result. The value can be:
    - **CONSISTENT**: The data in the source database is consistent with that in the destination database.
    - **INCONSISTENT**: The data in the source database is inconsistent with that in the destination database.
    - **COMPARING**: The comparison is in progress.
    - **WAITING_FOR_COMPARISON**: The comparison is waiting to be started.
    - **FAILED_TO_COMPARE**: The comparison fails.
    - **TARGET_DB_NOT_EXIST**: The destination database does not exist.
    - **CAN_NOT_COMPARE**: Data cannot be compared.
  job.compare_result.objects_compare_overview_info.start_time
    string    Comparison start time.
  job.compare_result.objects_compare_overview_info.status
    string    Status of a comparison task. The value can be:
    - **RUNNING**: The task is being executed.
    - **WAITING_FOR_RUNNING**: The task is waiting to be started.
    - **SUCCESSFUL**: The task is complete.
    - **FAILED**: The task failed.
    - **CANCELLED**: The task is canceled.
  job.compare_result.objects_compare_overview_info.export_status
    string    Comparison result export status.
  job.compare_result.objects_compare_overview_info.report_remain_seconds
    integer    Remaining validity period of the exported comparison result.
  job.compare_result.objects_compare_overview_info.compare_job_id
    string    ID of a comparison task.
  job.compare_result.objects_compare_overview_info.error_msg
    string    Failure cause.
  job.compare_result.objects_compare_detail_infos.[N].source_db_value
    string    Comparison value of the source database.
  job.compare_result.objects_compare_detail_infos.[N].target_db_value
    string    Comparison value of the destination database.
  job.compare_result.objects_compare_detail_infos.[N].source_db_name
    string    Source database name.
  job.compare_result.objects_compare_detail_infos.[N].target_db_name
    string    Destination database name.
  job.compare_result.objects_compare_detail_infos.[N].error_message
    string    Failure cause.
  job.compare_result.data_compare_task_list.[N].id
    string    ID of a comparison task.
  job.compare_result.data_compare_task_list.[N].type
    string    Comparison type.
    **object**: object comparison; **lines**: row comparison; **contents**: value comparison
  job.compare_result.data_compare_task_list.[N].start_time
    string    Start time.
  job.compare_result.data_compare_task_list.[N].end_time
    string    End time.
  job.compare_result.data_compare_task_list.[N].status
    string    Status of a comparison task. The value can be:
    - **RUNNING**: The task is being executed.
    - **WAITING_FOR_RUNNING**: The task is waiting to be started.
    - **SUCCESSFUL**: The task is complete.
    - **FAILED**: The task failed.
    - **CANCELLED**: The task is canceled.
    - **TIMEOUT_INTERRUPT**: The task timed out.
    - **FULL_DOING**: The full verification is in progress.
    - **INCRE_DOING**: The incremental verification in progress.
  job.compare_result.data_compare_task_list.[N].compute_type
    string    Compute resources of a comparison task.
    Values: **db** and **drs**
  job.compare_result.data_compare_task_list.[N].export_status
    string    Comparison result export status.
    **INIT**: initial status; **EXPORTING**: The comparison result is being exported. **EXPORT_COMPLETE**: The comparison result is exported. **EXPORT_COMMON_FAILED**: The comparison result failed to be exported.
  job.compare_result.data_compare_task_list.[N].report_remain_seconds
    integer    Remaining validity period of the exported comparison result.
  job.compare_result.data_compare_task_list.[N].compare_job_tag.{*}
    string    Tag of a comparison task.
  job.compare_result.data_compare_task_list.[N].options.{*}
    string    Comparison task options.
  job.compare_result.data_compare_task_list.[N].error_msg
    string    Failure cause.
  job.compare_result.data_compare_task_list.[N].dynamic_compare_delay
    integer    Dynamic comparison latency.
  job.compare_result.line_compare_overview_infos.[N].source_db_name
    string    Name of the source database.
  job.compare_result.line_compare_overview_infos.[N].target_db_name
    string    Name of the destination database.
  job.compare_result.line_compare_overview_infos.[N].status
    string    Row comparison result. The value can be:
    - **CONSISTENT**: The data in the source database is consistent with that in the destination database.
    - **INCONSISTENT**: The data in the source database is inconsistent with that in the destination database.
    - **COMPARING**: The comparison is in progress.
    - **WAITING_FOR_COMPARISON**: The comparison is waiting to be started.
    - **FAILED_TO_COMPARE**: The comparison fails.
    - **TARGET_DB_NOT_EXIST**: The destination database does not exist.
    - **CAN_NOT_COMPARE**: Data cannot be compared.
  job.compare_result.line_compare_detail_infos.[N].source_table_name
    string    Table name of the source database.
  job.compare_result.line_compare_detail_infos.[N].source_row_num
    string    Number of table rows in the source database.
  job.compare_result.line_compare_detail_infos.[N].target_table_name
    string    Table name of the destination database.
  job.compare_result.line_compare_detail_infos.[N].target_row_num
    string    Number of table rows in the destination database.
  job.compare_result.line_compare_detail_infos.[N].difference_row_num
    string    Difference value.
  job.compare_result.line_compare_detail_infos.[N].status
    string    Comparison result. The value can be:
    - **CONSISTENT**: The data in the source database is consistent with that in the destination database.
    - **INCONSISTENT**: The data in the source database is inconsistent with that in the destination database.
    - **COMPARING**: The comparison is in progress.
    - **WAITING_FOR_COMPARISON**: The comparison is waiting to be started.
    - **FAILED_TO_COMPARE**: The comparison fails.
    - **TARGET_DB_NOT_EXIST**: The destination database does not exist.
    - **CAN_NOT_COMPARE**: Data cannot be compared.
  job.compare_result.line_compare_detail_infos.[N].message
    string    Information.
  job.compare_result.content_compare_overview_infos.[N].source_db
    string    Name of the source database.
  job.compare_result.content_compare_overview_infos.[N].target_db
    string    Name of the destination database.
  job.compare_result.content_compare_overview_infos.[N].status
    string    Comparison result. The value can be:
    - **CONSISTENT**: The data in the source database is consistent with that in the destination database.
    - **INCONSISTENT**: The data in the source database is inconsistent with that in the destination database.
    - **COMPARING**: The comparison is in progress.
    - **WAITING_FOR_COMPARISON**: The comparison is waiting to be started.
    - **FAILED_TO_COMPARE**: The comparison fails.
    - **TARGET_DB_NOT_EXIST**: The destination database does not exist.
    - **CAN_NOT_COMPARE**: Data cannot be compared.
    - **WAIT_FOR_COMPARE**: The comparison is delivered and is waiting for the result.
    - **CANCELED**: The comparison is canceled.
  job.compare_result.content_compare_overview_infos.[N].compare_result
    boolean    Comparison result.
  job.compare_result.content_compare_detail_infos.[N].source_db
    string    Name of the source database.
  job.compare_result.content_compare_detail_infos.[N].target_db
    string    Name of the destination database.
  job.compare_result.content_compare_detail_infos.[N].source_table_name
    string    Name of the source database table.
  job.compare_result.content_compare_detail_infos.[N].target_table_name
    string    Name of the destination database table.
  job.compare_result.content_compare_detail_infos.[N].source_row_num
    integer    Number of table rows in the source database.
  job.compare_result.content_compare_detail_infos.[N].target_row_num
    integer    Number of table rows in the destination database.
  job.compare_result.content_compare_detail_infos.[N].difference_row_num
    integer    Row differences.
  job.compare_result.content_compare_detail_infos.[N].line_compare_result
    boolean    Row comparison result. The value can be:
    - true: The comparison result is consistent.
    - false: The comparison result is inconsistent.
  job.compare_result.content_compare_detail_infos.[N].content_compare_result
    boolean    Value comparison result. The value can be:
    - true: The comparison result is consistent.
    - false: The comparison result is inconsistent.
  job.compare_result.content_compare_detail_infos.[N].message
    string    Failure cause.
  job.compare_result.content_diff_detail_info.count
    integer    Quantity.
  job.compare_result.content_diff_detail_info.target_meta_is_null
    integer    Inconsistency details: The objects were found only in the source database.
  job.compare_result.content_diff_detail_info.source_meta_is_null
    integer    Inconsistency details: The objects were found only in the destination database.
  job.compare_result.content_diff_detail_info.source_target_meta_not_null
    integer    Inconsistency details: The objects were found in the source and destination databases.
  job.compare_result.content_diff_detail_info.contents_infos.[N].source_key_value.[N]
    array<string>    Key value of the source database.
  job.compare_result.content_diff_detail_info.contents_infos.[N].target_key_value.[N]
    array<string>    Key value of the destination database.
  job.compare_result.content_diff_detail_info.contents_infos.[N].source_select_sql
    string    This API is used to query the SQL statements of the source database.
  job.compare_result.content_diff_detail_info.contents_infos.[N].target_select_sql
    string    This API is used to query the SQL statements of the destination database.
  job.support_import_file_resp.file_size
    string    File import threshold.
  job.support_import_file_resp.previous_select
    string    Mode in which objects are selected last time.
  job.instance_features.{*}
    string    A list of task-level functions controlled by both the switch and version.
  job.task_version
    string    Task version.
  job.connection_management.driver_management.driver_name
    string    Driver name.
  job.public_ip_list.[N].id
    string    ID of a specified EIP.
  job.public_ip_list.[N].public_ip
    string    Specifying an EIP.
  job.public_ip_list.[N].type
    string    Type of a task with an EIP bound.
    - master/slave.
    - master.
  job.bind_public_ip_state
    string    Whether an EIP is successfully bound.
    Values: **SUCCESS** and **FAILED**
  job.children.[N].id
    string    Subtask ID.
  job.children.[N].name
    string    Sub-task name.
  job.is_writable
    string    Whether read-only is disabled for the destination database.
    - pending: Read-only is being disabled for the destination database.
    - success: Read-only is disabled for the destination database.
  job.diagnoses.[N].score
    integer    Score.
  job.diagnoses.[N].status
    string    Status.
    **INIT**: initialization; **RUNNING**: diagnosis in progress; **SUCCESS**: diagnosis completed; **FAILED**: diagnosis failed
  job.diagnoses.[N].progress
    integer    Progress.
  job.diagnoses.[N].error_msg
    string    Failure cause.
  job.diagnoses.[N].start_time
    string    Start time.
  job.diagnoses.[N].end_time
    string    End time.
  job.diagnoses.[N].total
    integer    Total number of diagnosis items.
  job.diagnoses.[N].normal_count
    integer    Number of normal items.
  job.diagnoses.[N].abnormal_count
    integer    Number of exceptions.
  job.diagnoses.[N].alarm_count
    integer    Number of alarms.
  job.diagnoses.[N].failure_count
    integer    Number of failed items.
  job.diagnoses.[N].timeout_count
    integer    Number of timeouts.
  job.diagnoses.[N].diagnosis_results.[N].item.category
    string    Diagnosis item type.
  job.diagnoses.[N].diagnosis_results.[N].item.name
    string    Diagnosis item name.
  job.diagnoses.[N].diagnosis_results.[N].item.weight
    number    Weight of a diagnosis item.
  job.diagnoses.[N].diagnosis_results.[N].state
    string    Diagnosis item status.
  job.diagnoses.[N].diagnosis_results.[N].result_list.[N].key
    string    Content key.
  job.diagnoses.[N].diagnosis_results.[N].result_list.[N].value
    string    Result value.
  job.diagnoses.[N].diagnosis_results.[N].result_list.[N].is_multi_language
    boolean    Whether the result value needs to be internationalized.
  job.diagnoses.[N].diagnosis_results.[N].result_list.[N].module_name
    string    Module name.
  job.diagnoses.[N].diagnosis_results.[N].result_list.[N].level
    string    Level.
  job.diagnoses.[N].diagnosis_results.[N].suggestion_list.[N].content
    string    Diagnosis suggestion content.
  job.diagnoses.[N].diagnosis_results.[N].score
    integer    Score of a diagnosis item.
  job.diagnoses.[N].diagnosis_results.[N].time
    string    Completion time.
  job.repair_progress_info.status
    string    Repair status.
    Values: **FAILED**, **SUCCEEDED**, **FINISHED**, and **SUCCESS**
  job.repair_progress_info.progress
    string    Repair progress, in percentage.
  job.repair_progress_info.error_msg
    string    Error message.
  job.repair_progress_info.count
    integer    Total number.
  job.repair_progress_info.repair_progress_details.query_id
    string    ID of a comparison task.
  job.repair_progress_info.repair_progress_details.db_name
    string    Database name.
  job.repair_progress_info.repair_progress_details.schema_name
    string    Schema name.
  job.repair_progress_info.repair_progress_details.table_name
    string    Table name.
  job.repair_progress_info.repair_progress_details.total_row_count
    integer    Total number of rows.
  job.repair_progress_info.repair_progress_details.complete_row_count
    integer    Number of completed rows.
  job.repair_progress_info.repair_progress_details.filter_row_count
    integer    Number of filtered rows.
  job.repair_progress_info.repair_progress_details.repaired_row_count
    integer    Number of repaired rows.
  job.repair_progress_info.repair_progress_details.failed_row_count
    integer    Number of failed rows.
  job.repair_progress_info.repair_progress_details.repair_status
    integer    Repair status.
  job.repair_progress_info.repair_progress_details.start_time
    string    Start time.
  job.repair_progress_info.repair_progress_details.update_time
    string    Update time.
  job.repair_detail_info.count
    integer    Total number.
  job.repair_detail_info.repair_details.[N].source_meta
    string    Value of the identity column in the source table.
  job.repair_detail_info.repair_details.[N].target_meta
    string    Value of the identity column in the destination table.
  job.repair_detail_info.repair_details.[N].repair_sql_state
    integer    Repair SQL status.
  job.repair_detail_info.repair_details.[N].repair_sql_info
    string    Repair SQL statement.
  job.repair_export_status
    string    Data repair SQL export status.
    **INIT**: initial status; **EXPORTING**: The comparison result is being exported. **EXPORT_COMPLETE**: The comparison result is exported. **EXPORT_COMMON_FAILED**: The comparison result failed to be exported.
  job.job_kernel_direction
    string    Kernel direction of the DR task. The value can be **up** (to the cloud) and **down** (out of the cloud). When the task is in the switchover state, the direction is opposite to that of the DR task. Otherwise, the direction is the same.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job": {
    "alarm_notify": {
      "alarm_to_user": true,
      "delay_time": 60,
      "topic_urn": "urn:smn:cn-north-4:f2c2468c3ee7410c862a461ca073d2f2:test"
    },
    "base_info": {
      "charging_mode": "on_demand",
      "description": "",
      "engine_type": "oracle-to-gaussdbv5",
      "enterprise_project_id": "0",
      "expired_days": 14,
      "job_direction": "up",
      "job_type": "sync",
      "name": "DRS-1234",
      "net_type": "eip",
      "tags": [
        {
          "key": "test",
          "value": "test"
        }
      ],
      "task_type": "FULL_INCR_TRANS"
    },
    "create_time": "2022-11-07T16:15:18Z",
    "id": "c7debc9c-8e09-4a5d-8dd6-cc44f78jb20r",
    "node_info": {
      "spec": {
        "node_type": "medium"
      }
    },
    "policy_config": {
      "ddl_trans": false
    },
    "source_endpoint": [
      {
        "db_type": "oracle",
        "endpoint": {
          "db_name": "serviceName.orcl",
          "db_port": "1521",
          "db_user": "ORACLE_USER",
          "endpoint_name": "oracle",
          "id": "f59e6118-da89-4fdb-9b98-65f56709928a",
          "ip": "******"
        },
        "endpoint_role": "so",
        "endpoint_type": "offline",
        "ssl": {
          "ssl_link": false
        }
      }
    ],
    "speed_limit": [
      {
        "begin": "16:00",
        "end": "15:59",
        "speed": "10"
      }
    ],
    "status": "CONFIGURATION",
    "target_endpoint": [
      {
        "cloud": {
          "az_code": "cn-north-4a,cn-north-4g,cn-north-4c",
          "project_id": "9dc8c0f3f74c4dbb23c29cf0318ee561",
          "region": "cn-north-4"
        },
        "db_type": "gaussdbv5",
        "endpoint": {
          "db_user": "root",
          "endpoint_name": "cloud_gaussdbv5",
          "id": "10deb576-8885-473b-a213-4d76e668dc0d",
          "instance_id": "c2c7579bc09c490b9d8009db715aeb0ain14"
        },
        "endpoint_role": "ta",
        "endpoint_type": "cloud",
        "vpc": {
          "security_group_id": "039a3s89-665a-43e2-9b4f-bda7d9ee148d",
          "subnet_id": "2cb54324-ae63-4fbb-85b7-7d59f4a88f8f",
          "vpc_id": "2cb5d364-ae63-4fbb-85b7-7d59f4a88f8f"
        }
      }
    ]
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
