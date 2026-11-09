# CreateInstance

This API is used to create a DB instance.

- Service: GaussDBforNoSQL (GaussDBforNoSQL)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --availability_zone
    required    string    body    **Definition**
    AZ ID
    **Constraints**
    N/A
    **Range**
    See az_status returned in Querying Instance Specifications. Three AZs can be created. You need to separate AZ IDs using commas (,).
    **Default Value**
    N/A
  --datastore.storage_engine
    required    string    body    **Definition**
    Storage engine
    **Constraints**
    N/A
    **Range**
    - rocksDB: A GeminiDB Cassandra instance supports RocksDB.
    - rocksDB: A GeminiDB Mongo instance supports RocksDB.
    - rocksDB: A GeminiDB Influx instance supports RocksDB.- 
    - rocksDB: A GeminiDB Redis instance supports RocksDB.
    **Default Value**
    N/A
  --datastore.type
    required    string    body    **Definition**
    Database type
    **Constraints**
    GeminiDB Cassandra, GeminiDB Mongo, GeminiDB Influx, and GeminiDB Redis instances are supported.
    **Range**
    - If you set this parameter to cassandra, GeminiDB Cassandra instances will be created.
    - If you set this parameter to mongodb, GeminiDB Mongo instances will be created.
    - If you set this parameter to influxdb, GeminiDB Influx instances will be created.
    - If you set this parameter to redis, GeminiDB Redis instances will be created.
    - If you set this parameter to dynamodb, GeminiDB DynamoDB-Compatible instances will be created.
    - If you set this parameter to hbase, GeminiDB HBase instances will be created.
    **Default Value**
    N/A
  --datastore.version
    required    string    body    **Definition**
    Database version
    **Constraints**
    - 3.11: GeminiDB Cassandra instance 3.11
    - 4.0: GeminiDB Mongo instance 4.0
    - 1.8: GeminiDB Influx cluster instance 1.8 with classic storage
    - 1.8: GeminiDB Influx cluster (performance-enhanced) instance 1.8 with classic storage
    - 1.7: GeminiDB Influx cluster (performance-enhanced) instance 1.7 with cloud native storage
    - 5.0: GeminiDB Redis instance 5.0
    - For a GeminiDB DynamoDB-Compatible instance, the value is "".
    - For a GeminiDB HBase instance, the value is null.
    **Range**
    N/A
    **Default Value**
    N/A
  --flavor.[N].num
    required    string    body    **Definition**
    Node quantity
    **Constraints**
    N/A
    **Range**
    - Each GeminiDB Cassandra instance can contain 3 to 60 nodes.
    - Each GeminiDB Mongo replica set 4.0 can contain 3 nodes.
    - Each GeminiDB Influx cluster instance can contain 3 to 16 nodes.
    - Each GeminiDB Influx single-node instance can contain 1 node.
    - Each GeminiDB Redis instance can contain 3 to 12 nodes.
    **Default Value**
    N/A
  --flavor.[N].size
    required    string    body    **Definition**
    Disk size, which must be an integer, in GB
    **Constraints**
    For GeminiDB Cassandra, GeminiDB Mongo, and GeminiDB Influx instances, the minimum storage space is 100 GB, and the maximum limit depends on instance specifications. The maximum and minimum storage space of a GeminiDB Redis instance depends on node quantity and specifications of the instance.
    **Range**
    - For details about GeminiDB Cassandra instances, see Instance Specifications.
    - For details about GeminiDB Mongo instances, see Instance Specifications.
    - For details about GeminiDB Influx instances, see Instance Specifications.
    - Each GeminiDB Influx single-node instance can contain 1 node.
    - For details about GeminiDB Redis instances, see Instance Specifications.
    **Default Value**
    N/A
  --flavor.[N].spec_code
    required    string    body    **Definition**
    Resource specification code
    **Constraints**
    N/A
    **Range**
    For the code, see the value of response parameter spec_code in Querying Instance Specifications.
    **Default Value**
    N/A
  --flavor.[N].storage
    required    string    body    **Definition**
    Disk type
    **Constraints**
    N/A
    **Range**
    ULTRAHIGH: SSD
    **Default Value**
    N/A
  --mode
    required    string    body    **Definition**
    Instance type
    **Constraints**
    N/A
    **Range**
    - Cluster: GeminiDB Cassandra cluster instance with classic storage
    - CloudNativeCluster: GeminiDB Cassandra cluster instance with cloud native storage
    - ReplicaSet: GeminiDB Mongo instance 4.0 in a replica set
    - Cluster: GeminiDB Influx cluster instance which classic storage
    - CloudNativeCluster: GeminiDB Influx cluster (performance-enhanced) instance with cloud native storage
    - EnhancedCluster: GeminiDB Influx cluster (performance-enhanced) instance with classic storage
    - InfluxdbSingle: single-node GeminiDB Influx instance
    - Cluster: proxy cluster GeminiDB Redis instance with classic storage
    - CloudNativeCluster: GeminiDB Redis cluster instance with cloud native storage
    - RedisCluster: Redis Cluster GeminiDB Redis instance which classic storage For more information about the Redis Cluster GeminiDB Redis instance, see Creating an Instance.
    - Replication: primary/standby GeminiDB Redis instance with classic storage
    **Default Value**
    N/A
  --name
    required    string    body    **Definition**
    Instance name, which can be the same as an existing instance name
    **Constraints**
    The instance name can include 4 to 64 characters and must start with a letter. It is case-sensitive and can contain only letters, digits, hyphens (-), and underscores (_).
    **Range**
    N/A
    **Default Value**
    N/A
  --password
    required    string    body    **Definition**
    Database password
    **Constraints**
    N/A
    **Range**
    The password can contain 8 to 32 characters, including uppercase letters, lowercase letters, digits, and special characters ~!@#%^*-_=+? The password of a GeminiDB Redis instance can contain at least two types of the following characters: uppercase letters, lowercase letters, digits, and special characters ~!@#$%^&*()-_=+?
    Enter a strong password against security risks such as brute force cracking.
    **Default Value**
    N/A
  --region
    required    string    body    **Definition**
    Region ID
    **Constraints**
    The value cannot be empty.
    **Range**
    N/A
    **Default Value**
    N/A
  --security_group_id
    required    string    body    **Definition**
    Security group ID
    **Constraints**
    N/A
    **Range**
    To obtain this value, use either of the following methods:
    - Method 1: Log in to VPC console. Choose Access Control > Security Groups in the navigation pane on the left. On the displayed page, click the target security group. You can view the security group ID on the displayed page.
    - Method 2: Query the security group through the VPC API. For details, see Querying Security Groups.
    **Default Value**
    N/A
  --subnet_id
    required    string    body    **Definition**
    Subnet ID
    **Constraints**
    N/A
    **Range**
    To obtain this value, use either of the following methods:
    - Method 1: Log in to VPC console and click the target subnet on the Subnets page. You can view the subnet ID on the displayed page.
    - Method 2: Query the subnet ID through the VPC API. For details, see Querying Subnets.
    **Default Value**
    N/A
  --vpc_id
    required    string    body    **Definition**
    VPC ID
    **Constraints**
    N/A
    **Range**
    To obtain this parameter value, use either of the following methods:
    - Method 1: Log in to VPC console and view the VPC ID on the VPC details page.
    - Method 2: Query the VPC ID through the VPC API. For details, see Querying VPCs.
    **Default Value**
    N/A
  --availability_zone_detail.primary_availability_zone
    optional    string    body    **Definition**
    Primary AZ, which must be a single AZ and different from the standby AZ
    **Constraints**
    N/A 
    **Range**
    N/A
    **Default Value**
    N/A
  --availability_zone_detail.secondary_availability_zone
    optional    string    body    **Definition**
    Standby AZ, which must be a single AZ and be different from the primary AZ
    **Constraints**
    N/A 
    **Range**
    N/A
    **Default Value**
    N/A
  --backup_strategy.keep_days
    optional    integer    body    **Definition**
    Backup retention days
    **Constraints**
    N/A
    **Range**
    0–35
    - If this parameter is set to 0, the automated backup policy is not set.
    - If this parameter is not transferred, the automated backup policy is enabled by default. Backup files are stored for 7 days by default.
    **Default Value**
    7
  --backup_strategy.start_time
    optional    string    body    **Definition**
    Backup time window. Automated backups will be created during the backup time window.
    **Constraints**
    The value cannot be empty. It must be a valid value in the hh:mm-HH:MM format. The current time is specified in UTC.
    - The HH value must be 1 greater than the hh value.
    - The values of mm and MM must be the same and must be set to any of the following: 00, 15, 30, and 45.
    - If this parameter is not transferred, the default backup time window is from 00:00 to 01:00.
    - Example value: 23:00-00:00
    **Range**
    N/A
    **Default Value**
    00:00–01:00
  --charge_info.charge_mode
    optional    string    body    **Definition**
    Billing mode
    **Constraints**
    N/A 
    **Range**
    - prePaid: yearly/monthly
    - postPaid: pay-per-use
    **Default Value**
    N/A
  --charge_info.is_auto_pay
    optional    string    body    **Definition**
    Whether the order will be automatically paid after yearly/monthly instances are created. This parameter does not affect the payment mode of automatic renewal.
    **Constraints**
    N/A
    **Range**
    - true: An order is automatically paid from the account.
    - false: An order needs to be manually paid. This payment method is used by default.
    **Default Value**
    false
  --charge_info.is_auto_renew
    optional    string    body    **Definition**
    Whether automatic renewal is enabled for yearly/monthly instances. The renewal period is the same as the original period, and the order will be automatically paid during the renewal.
    **Constraints**
    N/A
    **Range**
    - true: The subscription is automatically renewed.
    - false: The subscription is not automatically renewed. The default value is false.
    **Default Value**
    false
  --charge_info.period_num
    optional    string    body    **Definition**
    Subscription period
    **Constraints**
    This parameter is valid and mandatory only when charge_mode is set to prePaid.
    **Range**
    - If period_type is set to month, the value ranges from 1 to 9.
    - If period_type is set to year, the value ranges from 1 to 3.
    **Default Value**
    N/A
  --charge_info.period_type
    optional    string    body    **Definition**
    Subscription type
    **Constraints**
    This parameter is valid and mandatory only when charge_mode is set to prePaid.
    **Range**
    - month: monthly
    - year: yearly
    **Default Value**
    N/A
  --configuration_id
    optional    string    body    **Definition**
    Parameter template ID
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --dedicated_resource_id
    optional    string    body    **Definition**
    Dedicated resource ID
    **Constraints**
    This parameter is available only after a dedicated resource pool is enabled.
    **Range**
    N/A
    **Default Value**
    N/A
  --disk_encryption_id
    optional    string    body    **Definition**
    Key ID used for disk encryption. If this parameter is not specified during instance creation, disk encryption is not performed.
    **Constraints**
    This parameter cannot be specified when data is restored to a new instance using backups. If the original instance uses disk encryption, the new instance reuses the key ID of the original instance.
    This parameter is only available for the following instances:
    - GeminiDB Influx cluster (performance-enhanced) instance with cloud native storage
    - GeminiDB Cassandra instance with classic storage
    - GeminiDB DynamoDB-Compatible instance
    **Range**
    N/A
    **Default Value**
    N/A
  --dr_info.source_instance_id
    optional    string    body    **Definition:**
    Disaster recovery source instance ID. You can obtain the ID by calling the API for querying instances and details.
    **Constraints:**
    - This parameter is mandatory when creating a disaster recovery instance, indicating that a disaster recovery instance is created for the source instance.
    - The source instance is a GeminiDB Cassandra instance.
    - The source instance is in normal state.
    - When this parameter is passed, the value of the type parameter in Datastore must be "cassandra".
    - A source instance can have only one disaster recovery instance.
    **Value Range:**
    N/A
    **Default Value:**
    N/A
  --enterprise_project_id
    optional    string    body    **Definition**
    Enterprise project ID
    **Constraints**
    - Do not transfer this parameter if EPS is not enabled.
    - If EPS is enabled but this parameter is not transferred, the default enterprise project is used. For the enterprise project ID, see the id value in the enterprise_project field data structure table in section "Querying the Enterprise Project List" of the Enterprise Project Management Service API Reference.
    **Range**
    N/A
    **Default Value**
    N/A
  --lb_access_control_settings.enabled
    optional    boolean    body    **Definition**
    Whether to enable load balancing access control.
    **Constraints**
    N/A
    **Range**
    - true
    - false
    **Default Value**
    N/A
  --lb_access_control_settings.ip_groups.[N].description
    optional    string    body    **Definition**
    Remarks
    **Constraints**
    The value contains a maximum of 255 characters. 
    **Range**
    N/A
    **Default Value**
    N/A
  --lb_access_control_settings.ip_groups.[N].ip
    optional    string    body    **Definition**
    IP address or network segment.
    **Constraints**
    Supports IPv4.
    **Range**
    N/A
    **Default Value**
    N/A
  --lb_access_control_settings.type
    optional    string    body    **Definition**
    Blacklist and whitelist type.
    **Constraints**
    Only the blacklist or whitelist can be configured. When the configuration is switched, the original configuration becomes invalid.
    **Range**
    - blackList: indicates the blacklist.
    - whiteList: indicates the whitelist.
    **Default Value**
    N/A
  --port
    optional    string    body    **Definition**
    Database port
    **Constraints**
    Currently, only GeminiDB Redis instances support user-defined ports.
    If you do not specify a port number, port 6379 is used by default when you create a GeminiDB Redis instance.
    If you want to use this instance for dual-active DR, set the port to 8635.
    **Range**
    The value ranges from 1024 to 65535. The disabled ports are 2180, 2887, 3887, 6377, 6378, 6380, 8018, 8079, 8091, 8479, 8484, 8999, 9864, 9866, 9867, 12017, 12333 and 50069.
    **Default Value**
    6379
  --product_type
    optional    string    body    **Definition**
    Product type
    **Constraints**
    This parameter is mandatory when you create a GeminiDB Redis cluster instance with cloud native storage.
    **Range**
    -  Capacity
    **Default Value**
    N/A
  --restore_info.backup_id
    optional    string    body    **Definition**
    Full backup ID
    **Constraints**
    This parameter cannot be left blank when you create an instance to restore data using a specific backup.
    **Range**
    N/A
    **Default Value**
    N/A
  --restore_info.restore_time
    optional    integer    body    **Definition**
    Time point that backup data is restored to
    **Constraints**
    This parameter cannot be left blank when you restore data at a specific point in time from a specific instance to a new instance.
    **Range**
    The value is a 13-digit number (in milliseconds, UTC time). You can query the value by referring to Querying the Time Window When a Backup Can Be Restored.
    **Default Value**
    N/A
  --restore_info.source_instance_id
    optional    string    body    **Definition**
    ID of the specified instance for data restoration
    **Constraints**
    This parameter cannot be left blank when you restore data at a specific point in time from a specific instance to a new instance.
    **Range**
    N/A
    **Default Value**
    N/A
  --ssl_option
    optional    string    body    **Definition**
    Whether SSL is enabled
    **Constraints**
    N/A
    **Range**
    - The value "0" indicates that SSL is disabled by default.
    - The value "1" indicates that SSL is enabled by default.
    **Default Value**
    If this parameter is not transferred, SSL is disabled by default.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforNoSQL CreateInstance --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforNoSQL CreateInstance --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "availability_zone": "az1",
    "availability_zone_detail": {
      "primary_availability_zone": "string",
      "secondary_availability_zone": "string"
    },
    "backup_strategy": {
      "keep_days": 0,
      "start_time": "23:00-00:00"
    },
    "charge_info": {
      "charge_mode": "prePaid",
      "is_auto_pay": false,
      "is_auto_renew": true,
      "period_num": 1,
      "period_type": "month"
    },
    "configuration_id": "string",
    "datastore": {
      "storage_engine": "string",
      "type": "string",
      "version": "string"
    },
    "dedicated_resource_id": "string",
    "disk_encryption_id": "string",
    "dr_info": {
      "source_instance_id": "string"
    },
    "enterprise_project_id": "string",
    "flavor": [
      {
        "num": "string",
        "size": "string",
        "spec_code": "string",
        "storage": "string"
      }
    ],
    "lb_access_control_settings": {
      "enabled": true,
      "ip_groups": [
        {
          "description": "some description",
          "ip": "123.123.123.0/24"
        }
      ],
      "type": "blackList"
    },
    "mode": "string",
    "name": "string",
    "password": "string",
    "port": "string",
    "product_type": "string",
    "region": "string",
    "restore_info": {
      "backup_id": "string",
      "restore_time": 0,
      "source_instance_id": "string"
    },
    "security_group_id": "string",
    "ssl_option": "string",
    "subnet_id": "string",
    "vpc_id": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDBforNoSQL CreateInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 202) fields:

```text
  availability_zone
    string    **Definition**
    AZ ID, which is the same as the request parameter
    **Range**
    N/A
  backup_strategy.keep_days
    string    **Definition**
    Backup retention days
    **Range**
    0-35.
    - If this parameter is set to 0, the automated backup policy is not set.
    - If this parameter is not transferred, the automated backup policy is enabled by default. Backup files are stored for 7 days by default.
  backup_strategy.start_time
    string    **Definition**
    Backup time window. Automated backups will be created during the backup time window.
    **Range**
    The value cannot be empty. It must be a valid value in the hh:mm-HH:MM format. The current time is specified in UTC.
    - The HH value must be 1 greater than the hh value.
    - The values of mm and MM must be the same and must be set to any of the following: 00 or 30.
    - If this parameter is not specified, the default backup time period is 00:00–01:00.
    - Example value: 23:00–00:00
  charge_info.charge_mode
    string    **Definition**
    Billing mode
    **Range**
    The value cannot be empty. It must be a valid value in the hh:mm-HH:MM format. The current time is specified in UTC.
    - prePaid: yearly/monthly
    - postPaid: pay-per-use
  charge_info.is_auto_pay
    string    **Definition**
    Whether the order will be automatically paid after yearly/monthly instances are created. This parameter does not affect the payment mode of automatic renewal.
    **Range**
    - true: An order is automatically paid from the account.
    - false: An order needs to be manually paid. This payment method is used by default.
  charge_info.is_auto_renew
    string    **Definition**
    Whether automatic renewal is enabled for yearly/monthly instances. The renewal period is the same as the original period, and the order will be automatically paid during the renewal.
    **Range**
    - true: The subscription is automatically renewed.
    - false: The subscription is not automatically renewed. The default value is false.
  charge_info.period_num
    string    **Definition**
    Subscription period. This parameter is valid and mandatory only when charge_mode is set to prePaid.
    **Range**
    - If period_type is set to month, the parameter value ranges from 1 to 9.
    - If period_type is set to year, the parameter value ranges from 1 to 3.
  charge_info.period_type
    string    **Definition**
    Subscription type
    **Range**
    - month: monthly
    - year: yearly
  created
    string    **Definition**
    Creation time, which is in the yyyy-mm-dd hh:mm:ss format
    **Range**
    N/A
  datastore.storage_engine
    string    **Definition**
    Storage engine
    **Range**
    - rocksDB: A GeminiDB Cassandra instance supports RocksDB.
    - rocksDB: A GeminiDB Mongo instance supports RocksDB.
    - rocksDB: A GeminiDB Influx instance supports RocksDB.
    - rocksDB: A GeminiDB Redis instance supports RocksDB.
  datastore.type
    string    **Definition**
    Database type
    **Range**
    - GeminiDB Cassandra, GeminiDB Mongo, GeminiDB Influx, and GeminiDB Redis instances are supported.
    - If you set this parameter to cassandra, GeminiDB Cassandra instances will be created.
    - If you set this parameter to mongodb, GeminiDB Mongo instances will be created.
    - If you set this parameter to influxdb, GeminiDB Influx instances will be created.
    - If you set this parameter to redis, GeminiDB Redis instances will be created.
    - If you set this parameter to dynamodb, GeminiDB DynamoDB-Compatible instances will be created.
    - If you set this parameter to hbase, GeminiDB HBase instances will be created.
  datastore.version
    string    **Definition**
    Database version
    **Range**
    - 3.11: GeminiDB Cassandra instance 3.11
    - 4.0: GeminiDB Mongo instance 4.0
    - 1.8: GeminiDB Influx instance 1.8 with classic storage
    - 1.7: GeminiDB Influx cluster (performance-enhanced) instance 1.7 with cloud native storage
    - 1.8: GeminiDB Influx cluster (performance-enhanced) instance 1.8 with classic storage
    - 5.0: GeminiDB Redis instance 5.0
    - For a GeminiDB DynamoDB-Compatible instance, the value is null.
    - For a GeminiDB HBase instance, the value is null.
  dedicated_resource_id
    string    **Definition**
    Dedicated resource ID. This field is returned only for instances created on dedicated resources.
    **Range**
    N/A
  enterprise_project_id
    string    **Definition**
    Enterprise project ID. 0 indicates the default enterprise project.
    **Range**
    N/A
  flavor.[N].num
    string    **Definition**
    Node quantity
    **Range**
    - Each GeminiDB Cassandra instance can contain 3 to 60 nodes.
    - Each GeminiDB Mongo replica set 4.0 can contain 3 nodes.
    - Each GeminiDB Influx instance can contain 3 to 16 nodes.
    - Each GeminiDB Redis instance can contain 3 to 12 nodes.
  flavor.[N].size
    string    **Definition**
    Disk size, which must be an integer, in GB
    For GeminiDB Cassandra, GeminiDB Mongo, and GeminiDB Influx instances, the minimum storage space is 100 GB, and the maximum limit depends on instance specifications. The maximum and minimum storage space of a GeminiDB Redis instance depends on node quantity and specifications of the instance.
    **Range**
    - For details about GeminiDB Cassandra instances, see Instance Specifications.
    - For details about GeminiDB Mongo instances, see Instance Specifications.
    - For details about GeminiDB Influx instances, see Instance Specifications.
    - For details about GeminiDB Redis instances, see Instance Specifications.
  flavor.[N].spec_code
    string    **Definition**
    Resource specification code
    For the code, see the value of response parameter spec_code in Querying Instance Specifications.
    **Range**
    N/A
  flavor.[N].storage
    string    **Definition**
    Disk type
    **Range**
    ULTRAHIGH: SSD
  id
    string    **Definition**
    Instance ID
    **Range**
    N/A
  job_id
    string    **Definition**
    ID of the workflow for creating an instance. This parameter is returned only when a pay-per-use instance is created.
    **Range**
    N/A
  mode
    string    **Definition**
    Instance type, which is the same as the request parameter
    **Range**
    N/A
  name
    string    **Definition**
    Instance name, which is the same as the request parameter
    **Range**
    N/A
  order_id
    string    **Definition**
    ID of an order for creating an instance. This parameter is returned only for a yearly/monthly instance.
    **Range**
    N/A
  region
    string    **Definition**
    Region ID, which is the same as the request parameter
    **Range**
    N/A
  security_group_id
    string    **Definition**
    Security group ID, which is the same as the request parameter
    **Range**
    N/A
  ssl_option
    string    **Definition**
    Whether SSL is enabled. This parameter functions the same as the request parameter.
    **Range**
    N/A
  status
    string    **Definition**
    Instance status
    **Range**
    N/A
  subnet_id
    string    **Definition**
    Subnet ID, which is the same as the request parameter
    **Range**
    N/A
  vpc_id
    string    **Definition**
    VPC ID, which is the same as the request parameter
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "availability_zone": "bbb",
  "backup_strategy": {
    "keep_days": "8",
    "start_time": "08:15-09:15"
  },
  "created": "2019-01-16 09:34:36",
  "datastore": {
    "storage_engine": "rocksDB",
    "type": "cassandra",
    "version": "3.11"
  },
  "disk_encryption_id": "2gfdsh-844a-4023-a776-fc5c5fb71fb4",
  "enterprise_project_id": "0",
  "flavor": [
    {
      "num": 3,
      "size": 500,
      "spec_code": "geminidb.cassandra.4xlarge.4",
      "storage": "ULTRAHIGH"
    }
  ],
  "id": "39b6a1a278844ac48119d86512e0000bin06",
  "job_id": "c010abd0-48cf-4fa8-8cbc-090f093eaa2f",
  "mode": "Cluster",
  "name": "test-cassandra-01",
  "region": "aaa",
  "security_group_id": "2a1f7fc8-3307-42a7-aa6f-42c8b9b8f8c5",
  "ssl_option": "1",
  "status": "creating",
  "subnet_id": "0e2eda62-1d42-4d64-a9d1-4e9aa9cd994f",
  "vpc_id": "490a4a08-ef4b-44c5-94be-3051ef9e4fce"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
