# CreateJob

This API is used to create a single task. You can create a real-time migration, synchronization, or DR task based on different request parameters.

- Service: DRS (DRS)
- API Version: v5
- Request: `POST /v5/{{project_id}}/jobs`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type.
  --job.node_info.spec.node_type
    required    string    body    Instance specifications code. The value can be:
    - micro: minimum specification.
    - small: small specification.
    - medium: medium specification.
    - high: large specification.
  --job.source_endpoint.[N].db_type
    required    string    body    Database type. Values:
    - oracle: Oracle.
    - gaussdbv5: GaussDB Distributed.
    - redis: Redis.
    - rediscluster: Redis Cluster.
    - gaussredis: GeminiDB Redis.
    - mysql: MySQL.
  --job.source_endpoint.[N].endpoint.db_password
    required    string    body    Database password.
  --job.source_endpoint.[N].endpoint.db_user
    required    string    body    Database username.
  --job.source_endpoint.[N].endpoint.endpoint_name
    required    string    body    Database scenario type. The value can be one of the following:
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
  --job.source_endpoint.[N].endpoint_role
    required    string    body    DB instance role. The value can be:
    - **so**: indicates the source database.
    - **ta**: indicates the destination database.
  --job.source_endpoint.[N].endpoint_type
    required    string    body    DB instance type. The value can be:
    - offline: indicates an on-premises database.
    - ecs: indicates a database built on Huawei Cloud ECSs.
    - cloud: indicates a Huawei Cloud database.
  --job.target_endpoint.[N].db_type
    required    string    body    Database type. Values:
    - oracle: Oracle.
    - gaussdbv5: GaussDB Distributed.
    - redis: Redis.
    - rediscluster: Redis Cluster.
    - gaussredis: GeminiDB Redis.
    - mysql: MySQL.
  --job.target_endpoint.[N].endpoint.db_password
    required    string    body    Database password.
  --job.target_endpoint.[N].endpoint.db_user
    required    string    body    Database username.
  --job.target_endpoint.[N].endpoint.endpoint_name
    required    string    body    Database scenario type. The value can be one of the following:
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
  --job.target_endpoint.[N].endpoint_role
    required    string    body    DB instance role. The value can be:
    - **so**: indicates the source database.
    - **ta**: indicates the destination database.
  --job.target_endpoint.[N].endpoint_type
    required    string    body    DB instance type. The value can be:
    - offline: indicates an on-premises database.
    - ecs: indicates a database built on Huawei Cloud ECSs.
    - cloud: indicates a Huawei Cloud database.
  --job.base_info.charging_mode
    optional    string    body    Billing mode. The default value is Pay-per-use. The value can be:
    - period: yearly/monthly billing.
    - on_demand: pay-per-use billing.
  --job.base_info.description
    optional    string    body    Task description.
    The task description can contain a maximum of 256 characters and cannot contain the following special characters: !<>'&"\
  --job.base_info.engine_type
    optional    string    body    Engine type. Values:
    - oracle-to-gaussdbv5: Data synchronization from Oracle to GaussDB Distributed.
    - redis-to-gaussredis: Data migration from Redis to GeminiDB Redis.
    - rediscluster-to-gaussredis: Data migration from Redis Cluster to GeminiDB Redis.
    - mysql-to-mysql: Data synchronization from MySQL to MySQL.
  --job.base_info.enterprise_project_id
    optional    string    body    Enterprise project ID.
    The default value is "0", indicating the default enterprise project.
  --job.base_info.expired_days
    optional    string    body    Number of days after which an abnormal task automatically stops. The unit is day. The value ranges from 14 to 100. If this parameter is not transferred, the default value is **14*.
  --job.base_info.is_open_fast_clean
    optional    boolean    body    Specifies whether to enable binlog clearing for RDS for MySQL/MariaDB.
  --job.base_info.job_direction
    optional    string    body    Migration direction. The value can be:
    - **up**: to-the-cloud scenarios and DR scenarios where the current cloud is the standby.
    - **down**: out-of-cloud scenarios and DR scenarios where the current cloud is the active.
    - **non-dbs**: self-built databases.
  --job.base_info.job_type
    optional    string    body    Task scenario. The value can be:
    - **migration**: real-time migration.
    - **sync**: real-time synchronization.
    - **cloudDataGuard**: real-time disaster recovery.
  --job.base_info.multi_write
    optional    boolean    body    Whether the DR type is dual-active. Notes:
    - This parameter is mandatory when **job_type** is set to **cloudDataGuard**. If the DR type is dual-active, the value of **multi_write** is **true**. Otherwise, the value is **false**.
    - If **job_type** is set to other values, **multi_write** is optional.
  --job.base_info.name
    optional    string    body    Task name.
    The task name can be 4 to 50 characters in length. It is case-insensitive and can contain only letters, digits, hyphens (-), and underscores (_).
    - Minimum length: 4
    - Maximum length: 50
  --job.base_info.net_type
    optional    string    body    Network type. The value can be:
    - eip: public network.
    - vpc: VPC network. The VPC network is not available in DR scenarios.
    - vpn: VPN and Direct Connect.
  --job.base_info.start_time
    optional    string    body    Scheduled start time of a task.
  --job.base_info.tags.[N].key
    optional    string    body    Tag key.
    The value can contain a maximum of 36 characters, including letters, digits, underscores (_), and hyphens (-).
  --job.base_info.tags.[N].value
    optional    string    body    The tag value. A tag value can contain letters, digits, spaces, and any of the following characters: _.:/=+-@
  --job.base_info.task_type
    optional    string    body    Migration type. The value can be:
    - **FULL_TRANS**: full migration.
    - **FULL_INCR_TRANS**: full+incremental migration.
    - **INCR_TRANS**: incremental migration.
  --job.node_info.base_info.arch
    optional    string    body    CPU architecture. The value can be:
    - x86
    - arm
  --job.node_info.base_info.availability_zone
    optional    string    body    AZ ID.
    If the task instance is not a single instance, you need to specify an AZ for each node of the instance and separate the AZs with commas (,). Example:
    - If the instance type is set to **single**, the value can be **cn-north-4a**.
    - If the instance type is set to **HA**, the value can be **cn-north-4a,cn-north-4b**.
  --job.node_info.base_info.instance_type
    optional    string    body    Instance type. The value can be:
    - single: single-node.
    - ha: primary/standby.
  --job.node_info.base_info.role
    optional    string    body    Primary/Standby role of a task.
  --job.node_info.base_info.status
    optional    string    body    Status.
    **CREATING**: The task is being created. **CREATE_FAILED**: The task failed to be created. **CONFIGURATION**: The task is being configured. **WAITING_FOR_START**: The task is waiting for starting. **RELEASE_RESOURCE_COMPLETE**: The task is completed. **DELETED**: The task is deleted. **INCRE_TRANSFER_STARTED**: The incremental migration is in progress. **INCRE_TRANSFER_FAILED**: The incremental migration failed. **FULL_TRANSFER_STARTED**: The full migration is in progress. **FULL_TRANSFER_COMPLETE**: The full migration is completed. **PAUSING**: The task is paused. **FULL_TRANSFER_FAILED**: The full migration failed.
  --job.node_info.vpc.custom_node_ip
    optional    string    body    IP address of the DRS instance to be created. Use commas (,) to separate multiple values. Only IPv4 addresses are supported. To obtain the IP address, perform the following steps:
    - Method 1: Log in to the VPC console and click the target subnet on the **Subnets** page. View the subnet CIDR block and select an IP address that is not in use.
    - Method 2: Call the API for querying private IP addresses. For details, see "Querying Private IP Addresses". Select a private IP address whose **device_owner** is left blank.
  --job.node_info.vpc.security_group_id
    optional    string    body    ID of the security group associated with the DRS instance.
  --job.node_info.vpc.subnet_id
    optional    string    body    ID of the subnet where the DRS instance is located.
  --job.node_info.vpc.vpc_id
    optional    string    body    ID of the VPC where the DRS instance is located.
  --job.period_order.is_auto_renew
    optional    integer    body    Whether auto renewal is enabled. The value can be:
    - **0**: No (Default value. You must manually pay the order.)
    - **1**: The order will be automatically paid.
  --job.period_order.period_num
    optional    integer    body    Number of subscription periods. This parameter depends on the value of **period_type**. For example:
    - When **period_type** is set to 2, the value 1 indicates one month.
    - When **period_type** is set to 3, the value 1 indicates one year.
  --job.period_order.period_type
    optional    integer    body    Subscription period type. The value can be:
    - **2**: indicates that the service is subscribed by month.
    - **3**: indicates that the service is subscribed by year.
  --job.public_ip_list.[N].id
    optional    string    body    ID of a specified EIP.
  --job.public_ip_list.[N].public_ip
    optional    string    body    Specifying an EIP.
  --job.public_ip_list.[N].type
    optional    string    body    Type of a task with an EIP bound.
    - master/slave.
    - master.
  --job.source_endpoint.[N].cloud.az_code
    optional    string    body    Name of the AZ where the database is located.
  --job.source_endpoint.[N].cloud.project_id
    optional    string    body    Project ID of a tenant in a region. For details about how to obtain the project ID, see "Obtaining a Project ID".
  --job.source_endpoint.[N].cloud.region
    optional    string    body    Specifies the region ID. This parameter is mandatory when the DB instance is a database built on Huawei Cloud ECS or Huawei Cloud database. For details, see "Regions and Endpoints."
    Note: If the region has subprojects, the region ID is a combination of regional project ID and subproject ID, which are combined by an underscore (_), for example, cn-north-4_abc.
  --job.source_endpoint.[N].config.is_target_readonly
    optional    boolean    body    Whether the destination DB instance can be read-only.- This parameter is valid only when **job_direction** is set to **up** during MySQL migration and DR. In the single-DR scenario, this parameter is mandatory and set to **true** if the current cloud is a standby cloud. If this parameter is not specified, the default value is **true**.
  --job.source_endpoint.[N].config.node_num
    optional    integer    body    Number of subtasks connected to the source cluster Redis in the scenario of data migration from cluster Redis to GeminiDB Redis. The value ranges from 1 to 16 and cannot be greater than the number of shards in the source cluster Redis database. You are advised to set one subtask to connect to four shards in the source cluster.
  --job.source_endpoint.[N].customized_dns.dns_ip
    optional    string    body    This API is used to set DNS server IP address.
  --job.source_endpoint.[N].customized_dns.is_set_dns
    optional    boolean    body    Specifies whether to set your own DNS server.
  --job.source_endpoint.[N].customized_dns.set_dns_action
    optional    string    body    Behavior of setting your own DNS server.
    - add: Add a customized DNS server IP address.
    - keep: Retain the DNS server IP address.
    - update: Update the customized DNS server IP address. (The update takes effect when the DNS server IP address changes.)
    - recover: Restore the default DNS server IP address. (Restoration may cause domain name resolution failures. Exercise caution when performing this operation.)
  --job.source_endpoint.[N].endpoint.db_name
    optional    string    body    Database name. Example:
    - oracle: serviceName.orcl.
  --job.source_endpoint.[N].endpoint.db_port
    optional    string    body    Database port.
    
    The value is an integer ranging from 1 to 65535.
  --job.source_endpoint.[N].endpoint.id
    optional    string    body    Database information ID.
  --job.source_endpoint.[N].endpoint.instance_id
    optional    string    body    ID of a Huawei Cloud DB instance.
  --job.source_endpoint.[N].endpoint.instance_name
    optional    string    body    Name of a Huawei Cloud DB instance.
  --job.source_endpoint.[N].endpoint.ip
    optional    string    body    Database IP address.Constraints:- If the database is a self-managed MongoDB database, use colons (:) to separate the database IP address and port number, and use commas (,) to separate multiple values. A maximum of three IP addresses or domain names are supported.- If the database is a DDS DB instance, use colons (:) to separate a database IP address and port number, and use commas (,) to separate multiple values.- If the database is a cluster Redis database, enter the IP addresses and port numbers of all shards in the source cluster Redis database. Use colons (:) to separate a database IP address and port number, and use commas (,) to separate multiple values. You are advised to enter the IP address of the slave node of a cluster shard. A maximum of 32 IP addresses or domain names can be entered. Separate multiple values with commas (,).Example:- MySQL: ip- MongoDB: ip:port,ip:port,ip:port- DDS: ip:port,ip:port- Cluster Redis: ip:port,ip:port
  --job.source_endpoint.[N].ssl.ssl_cert_check_sum
    optional    string    body    The checksum value of the SSL certificate, which is used for backend verification. This parameter is mandatory for secure connection to the source database.
  --job.source_endpoint.[N].ssl.ssl_cert_key
    optional    string    body    SSL certificate content, which is encrypted using Base64.
  --job.source_endpoint.[N].ssl.ssl_cert_name
    optional    string    body    SSL certificate name.
  --job.source_endpoint.[N].ssl.ssl_cert_password
    optional    string    body    SSL certificate password. This parameter is mandatory if the certificate file name extension is .p12.
  --job.source_endpoint.[N].ssl.ssl_link
    optional    boolean    body    Whether SSL is enabled. If SSL is enabled, the value of this parameter is **true**.
  --job.source_endpoint.[N].vpc.security_group_id
    optional    string    body    ID of the security group of the DB instance. To obtain the ID, perform the following steps:
    Method 1: Log in to the VPC console and view the security group ID on the security group details page.
    Method 2: Query the security group ID through the VPC API. For details, see "Querying Security Groups."
  --job.source_endpoint.[N].vpc.subnet_id
    optional    string    body    ID of the subnet of the DB instance. To obtain the ID, perform the following steps:
    Method 1: Log in to VPC console and click the target subnet on the **Subnets** page. You can view the network ID on the displayed page.
    Method 2: Query the subnet ID through the VPC API. For details, see "Querying Subnets."
  --job.source_endpoint.[N].vpc.vpc_id
    optional    string    body    ID of the VPC of the DB instance. To obtain the ID, perform the following steps:
    Method 1: Log in to the VPC console and view the VPC ID on the VPC details page.
    Method 2: Query the VPC ID through the VPC API. For details, see "Querying VPCs."
  --job.target_endpoint.[N].cloud.az_code
    optional    string    body    Name of the AZ where the database is located.
  --job.target_endpoint.[N].cloud.project_id
    optional    string    body    Project ID of a tenant in a region. For details about how to obtain the project ID, see "Obtaining a Project ID".
  --job.target_endpoint.[N].cloud.region
    optional    string    body    Specifies the region ID. This parameter is mandatory when the DB instance is a database built on Huawei Cloud ECS or Huawei Cloud database. For details, see "Regions and Endpoints."
    Note: If the region has subprojects, the region ID is a combination of regional project ID and subproject ID, which are combined by an underscore (_), for example, cn-north-4_abc.
  --job.target_endpoint.[N].config.is_target_readonly
    optional    boolean    body    Whether the destination DB instance can be read-only.- This parameter is valid only when **job_direction** is set to **up** during MySQL migration and DR. In the single-DR scenario, this parameter is mandatory and set to **true** if the current cloud is a standby cloud. If this parameter is not specified, the default value is **true**.
  --job.target_endpoint.[N].config.node_num
    optional    integer    body    Number of subtasks connected to the source cluster Redis in the scenario of data migration from cluster Redis to GeminiDB Redis. The value ranges from 1 to 16 and cannot be greater than the number of shards in the source cluster Redis database. You are advised to set one subtask to connect to four shards in the source cluster.
  --job.target_endpoint.[N].customized_dns.dns_ip
    optional    string    body    This API is used to set DNS server IP address.
  --job.target_endpoint.[N].customized_dns.is_set_dns
    optional    boolean    body    Specifies whether to set your own DNS server.
  --job.target_endpoint.[N].customized_dns.set_dns_action
    optional    string    body    Behavior of setting your own DNS server.
    - add: Add a customized DNS server IP address.
    - keep: Retain the DNS server IP address.
    - update: Update the customized DNS server IP address. (The update takes effect when the DNS server IP address changes.)
    - recover: Restore the default DNS server IP address. (Restoration may cause domain name resolution failures. Exercise caution when performing this operation.)
  --job.target_endpoint.[N].endpoint.db_name
    optional    string    body    Database name. Example:
    - oracle: serviceName.orcl.
  --job.target_endpoint.[N].endpoint.db_port
    optional    string    body    Database port.
    
    The value is an integer ranging from 1 to 65535.
  --job.target_endpoint.[N].endpoint.id
    optional    string    body    Database information ID.
  --job.target_endpoint.[N].endpoint.instance_id
    optional    string    body    ID of a Huawei Cloud DB instance.
  --job.target_endpoint.[N].endpoint.instance_name
    optional    string    body    Name of a Huawei Cloud DB instance.
  --job.target_endpoint.[N].endpoint.ip
    optional    string    body    Database IP address.Constraints:- If the database is a self-managed MongoDB database, use colons (:) to separate the database IP address and port number, and use commas (,) to separate multiple values. A maximum of three IP addresses or domain names are supported.- If the database is a DDS DB instance, use colons (:) to separate a database IP address and port number, and use commas (,) to separate multiple values.- If the database is a cluster Redis database, enter the IP addresses and port numbers of all shards in the source cluster Redis database. Use colons (:) to separate a database IP address and port number, and use commas (,) to separate multiple values. You are advised to enter the IP address of the slave node of a cluster shard. A maximum of 32 IP addresses or domain names can be entered. Separate multiple values with commas (,).Example:- MySQL: ip- MongoDB: ip:port,ip:port,ip:port- DDS: ip:port,ip:port- Cluster Redis: ip:port,ip:port
  --job.target_endpoint.[N].ssl.ssl_cert_check_sum
    optional    string    body    The checksum value of the SSL certificate, which is used for backend verification. This parameter is mandatory for secure connection to the source database.
  --job.target_endpoint.[N].ssl.ssl_cert_key
    optional    string    body    SSL certificate content, which is encrypted using Base64.
  --job.target_endpoint.[N].ssl.ssl_cert_name
    optional    string    body    SSL certificate name.
  --job.target_endpoint.[N].ssl.ssl_cert_password
    optional    string    body    SSL certificate password. This parameter is mandatory if the certificate file name extension is .p12.
  --job.target_endpoint.[N].ssl.ssl_link
    optional    boolean    body    Whether SSL is enabled. If SSL is enabled, the value of this parameter is **true**.
  --job.target_endpoint.[N].vpc.security_group_id
    optional    string    body    ID of the security group of the DB instance. To obtain the ID, perform the following steps:
    Method 1: Log in to the VPC console and view the security group ID on the security group details page.
    Method 2: Query the security group ID through the VPC API. For details, see "Querying Security Groups."
  --job.target_endpoint.[N].vpc.subnet_id
    optional    string    body    ID of the subnet of the DB instance. To obtain the ID, perform the following steps:
    Method 1: Log in to VPC console and click the target subnet on the **Subnets** page. You can view the network ID on the displayed page.
    Method 2: Query the subnet ID through the VPC API. For details, see "Querying Subnets."
  --job.target_endpoint.[N].vpc.vpc_id
    optional    string    body    ID of the VPC of the DB instance. To obtain the ID, perform the following steps:
    Method 1: Log in to the VPC console and view the VPC ID on the VPC details page.
    Method 2: Query the VPC ID through the VPC API. For details, see "Querying VPCs."
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DRS CreateJob/v5 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DRS CreateJob/v5 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "job": {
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
      "public_ip_list": [
        {
          "id": "string",
          "public_ip": "string",
          "type": "master"
        }
      ],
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
      ]
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DRS CreateJob/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Task ID.
  name
    string    Task name.
  status
    string    Task status.
  create_time
    string    Task creation time.
  is_clone_job
    string    Whether a task is a clone task.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "create_time": "2022-11-07T16:15:18Z",
  "id": "c7debc9c-8e09-4a5d-8dd6-cc44f78jb20r",
  "is_clone_job": "false",
  "name": "DRS-1234",
  "status": "CREATING"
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
