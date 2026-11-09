# ListInstances

This API is used to query DB instances based on specified conditions.

- Service: GaussDBforNoSQL (GaussDBforNoSQL)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --datastore_type
    optional    string    query    **Definition**
    Database type
    **Constraints**
    N/A
    **Range**
    - cassandra, indicating that GeminiDB Cassandra instances are queried.
    - mongodb, indicating that GeminiDB Mongo instances are queried.
    - influxdb, indicating that GeminiDB Influx instances are queried.
    - redis, indicating that GeminiDB Redis instances are queried.
    **Default Value**
    If this parameter is not transferred, all types of instances are queried.
  --id
    optional    string    query    **Definition**
    Instance ID
    **Constraints**
    If you enter an instance ID starting with an asterisk (*), fuzzy search results are returned. If you enter a valid instance ID, an exact result is returned.
    **Range**
    N/A
    **Default Value**
    N/A
  --limit
    optional    integer    query    **Definition**
    Maximum number of instances that can be queried.
    **Constraints**
    N/A
    **Range**
    1 to 100
    **Default Value**
    If this parameter is not transferred, the first 100 instances are queried by default.
  --mode
    optional    string    query    **Definition**
    Instance type
    **Constraints**
    N/A
    **Range**
    - Cluster: GeminiDB Cassandra, GeminiDB Influx, or proxy cluster GeminiDB Redis instance with classic storage
    - CloudNativeCluster: GeminiDB Cassandra, Influx, or Redis cluster instance with cloud native storage
    - RedisCluster: Redis Cluster GeminiDB Redis instance with classic storage
    - Replication: primary/standby GeminiDB Redis instance with classic storage
    - InfluxdbSingle: single-node GeminiDB Influx instance with classic storage
    - EnhancedCluster: GeminiDB Influx cluster (performance-enhanced) instance with classic storage
    - ReplicaSet: GeminiDB Mongo instance in a replica set
    - The system ignores this parameter if datastore_type is not transferred.
    **Default Value**
    N/A
  --name
    optional    string    query    **Definition**
    Instance name
    **Constraints**
    If you enter an instance name starting with an asterisk (*), fuzzy search results are returned. If you enter a valid instance name, an exact result is returned.
    **Range**
    N/A
    **Default Value**
    N/A
  --offset
    optional    integer    query    **Definition**
    Index position. The query starts from the next instance creation time indexed by this parameter under a specified project. If offset is set to N, the resource query starts from the N+1 piece of data.
    **Constraints**
    N/A
    **Range**
    The value must be no less than 0.
    **Default Value**
    If this parameter is not transferred, the index offset is 0 by default, indicating that the query starts from the latest created instance.
  --subnet_id
    optional    string    query    **Definition**
    Subnet ID. You can obtain the subnet ID with either of the following methods:
    - Method 1: Log in to the VPC console, click a subnet under the VPC, and find the network ID on the subnet details page.
    - Method 2: Query the subnet ID using the VPC API. For details, see Querying Subnets.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --vpc_id
    optional    string    query    **Definition**
    VPC ID. You can obtain the value with either of the following methods:
    - Method 1: Log in to the VPC console and find the VPC ID on the VPC details page.
    - Method 2: Query the VPC ID using the VPC API. For details, see Querying VPCs.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforNoSQL ListInstances --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforNoSQL ListInstances --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "datastore_type": "value",
    "id": "value",
    "limit": 1,
    "mode": "value",
    "name": "value",
    "offset": 1,
    "subnet_id": "value",
    "vpc_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDBforNoSQL ListInstances --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  instances.[N].actions.[N]
    array<string>    **Definition**
    Operation that is executed on the instance. Example values:
    - CREATE
    - REBOOT
    - RESTORE
    **Range**
    N/A
  instances.[N].availability_zone
    string    **Definition**
    AZ
    **Range**
    N/A
  instances.[N].backup_space_usage.backup_usage
    integer    **Definition**
    Backup storage usage volume
    **Range**
    N/A
  instances.[N].backup_strategy.keep_days
    integer    **Definition**
    Backup retention days
    **Range**
    N/A
  instances.[N].backup_strategy.start_time
    string    **Definition**
    Backup time window. Automated backup will be triggered during the backup time window. The current time is the UTC time.
    **Range**
    N/A
  instances.[N].ccm_cert_info.cert_id
    string    **Definition**
    Certificate ID
    **Range**
    Obtain the certificate ID by calling the API for querying CCM certificates.
  instances.[N].ccm_cert_info.cert_type
    string    **Definition**
    Certificate type
    **Range**
    - PCA: CCM PCA certificate
    - SSL: CCM SSL certificate
  instances.[N].created
    string    **Definition**
    Instance creation time
    **Range**
    N/A
  instances.[N].datastore.patch_available
    boolean    **Definition**
    Whether the current instance can be patched
    **Range**
    - true: A database can be upgraded through a patching API.
    - false: A database cannot be upgraded through a patching API.
  instances.[N].datastore.type
    string    **Definition**
    Database API
    **Range**
    cassandra: GeminiDB Cassandra instance
    mongodb: GeminiDB Mongo instance
    influxdb: GeminiDB Influx instance
    redis: GeminiDB Redis instance
  instances.[N].datastore.version
    string    **Definition**
    Database version
    **Range**
    N/A
  instances.[N].datastore.whole_version
    string    **Definition**
    Whole version of a GeminiDB Cassandra and Redis instance
    **Range**
    N/A
  instances.[N].db_user_name
    string    **Definition**
    Default username
    **Range**
    N/A
  instances.[N].dedicated_resource_id
    string    **Definition**
    Dedicated resource ID. This parameter is returned only when the instance belongs to a dedicated resource pool.
    **Range**
    N/A
  instances.[N].disk_encryption_id
    string    **Definition**
    Key ID used for disk encryption
    **Range**
    N/A
  instances.[N].dr_instance_id
    string    **Definition**
    DR instance ID
    **Range**
    N/A
  instances.[N].dual_active_info.destination_instance_id
    string    **Definition**
    ID of the peer instance in the active-active pair
    **Range**
    N/A
  instances.[N].dual_active_info.destination_instance_name
    string    **Definition**
    Name of the peer instance in the active-active pair
    **Range**
    N/A
  instances.[N].dual_active_info.destination_instance_node_num
    integer    **Definition**
    Number of nodes in the peer instance in the active-active pair
    **Range**
    N/A
  instances.[N].dual_active_info.destination_instance_spec_code
    string    **Definition**
    Specifications of the peer instance in the active-active pair
    **Range**
    N/A
  instances.[N].dual_active_info.destination_region
    string    **Definition**
    Peer region of the active-active pair
    **Range**
    N/A
  instances.[N].dual_active_info.role
    string    **Definition**
    Active-active role
    **Range**
    N/A
  instances.[N].dual_active_info.status
    string    **Definition**
    Active-active status
    **Range**
    - normal: The active-active status is normal.
    - abnormal: The active-active status is abnormal.
  instances.[N].engine
    string    **Definition**
    Storage engine
    **Range**
    rocksDB
  instances.[N].enterprise_project_id
    string    **Definition**
    Enterprise project ID
    **Range**
    0: default enterprise project
  instances.[N].groups.[N].id
    string    **Definition**
    Group ID
    **Range**
    N/A
  instances.[N].groups.[N].nodes.[N].availability_zone
    string    **Definition**
    AZ
    **Range**
    N/A
  instances.[N].groups.[N].nodes.[N].id
    string    **Definition**
    Node ID
    **Range**
    N/A
  instances.[N].groups.[N].nodes.[N].name
    string    **Definition**
    Node name
    **Range**
    N/A
  instances.[N].groups.[N].nodes.[N].private_ip
    string    **Definition**
    Private IP address of a node
    **Constraints**
    This parameter value is available after an ECS is created. Otherwise, the value is "".
    **Range**
    N/A
  instances.[N].groups.[N].nodes.[N].public_ip
    string    **Definition**
    Bound EIP
    **Constraints**
    This parameter is valid only for nodes bound with EIPs.
    **Range**
    N/A
  instances.[N].groups.[N].nodes.[N].role
    string    **Definition**
    Node role
    **Constraints**
    This parameter is available only for GeminiDB MongoAPI replica set instances.
    **Range**
    N/A
  instances.[N].groups.[N].nodes.[N].spec_code
    string    **Definition**
    Resource specification code. For the code, see the value of parameter flavors.spec_code in Querying Instance Specifications.
    **Range**
    N/A
  instances.[N].groups.[N].nodes.[N].status
    string    **Definition**
    Node status
    **Range**
    - normal: A node is normal.
    - abnormal: A node is abnormal.
    - creating: A node is being created.
    - createfail: A node failed to be created.
    - deleted: A node is deleted.
    - resizefailed: Node specifications failed to be changed.
    - enlargefail: Nodes failed to be added.
  instances.[N].groups.[N].nodes.[N].subnet_id
    string    **Definition**
    ID of the subnet where the instance node is deployed
    **Range**
    N/A
  instances.[N].groups.[N].nodes.[N].support_reduce
    boolean    **Definition**
    Whether instance nodes can be deleted
    **Range**
    - true: Instance nodes can be deleted.
    - false: Instance nodes cannot be deleted.
  instances.[N].groups.[N].status
    string    **Definition**
    Group status
    **Range**
    - normal: A group is normal.
    - abnormal: A group is abnormal.
    - creating: A group is being created.
    - createfail: A group failed to be created.
    - deleted: A group is deleted.
    - resizefailed: The group specifications failed to be modified.
    - enlargefail: A group failed to be scaled out.
  instances.[N].groups.[N].volume.gift_size
    string    **Definition**
    Free storage (GB)
    **Range**
    N/A
  instances.[N].groups.[N].volume.size
    string    **Definition**
    Storage (GB)
    **Range**
    N/A
  instances.[N].groups.[N].volume.used
    string    **Definition**
    Used storage (GB)
    **Range**
    N/A
  instances.[N].id
    string    **Definition**
    Instance ID
    **Range**
    N/A
  instances.[N].lb_ip_address
    string    **Definition**
    Load balancer IP address
    **Range**
    N/A
  instances.[N].lb_port
    string    **Definition**
    Load balancer port
    **Range**
    N/A
  instances.[N].maintenance_window
    string    **Definition**
    Maintenance time window
    **Range**
    N/A
  instances.[N].mode
    string    **Definition**
    Instance type
    **Range**
    This parameter is the same as the corresponding request parameter.
  instances.[N].name
    string    **Definition**
    Instance name
    **Range**
    N/A
  instances.[N].pay_mode
    string    **Definition**
    Billing mode
    **Range**
    - 0: The instance is billed on a pay-per-use basis.
    - 1: The instance is billed on a yearly/monthly basis.
  instances.[N].port
    string    **Definition**
    Database port
    **Range**
    N/A
  instances.[N].product_type
    string    **Definition**
    Product type used for GeminiDB Redis instances with cloud native storage
    **Range**
    - Standard
    - Capacity
    - Performance
  instances.[N].region
    string    **Definition**
    Region where an instance is deployed
    **Range**
    N/A
  instances.[N].security_group_id
    string    **Definition**
    Security group ID
    **Range**
    N/A
  instances.[N].ssl
    string    **Definition**
    Indicates that SSL is enabled or not.
    **Constraints**
    - 1: indicate that SSL is enabled.
    - 0: indicate that SSL is disabled.
    **Range**
    N/A
    **Default Value**
    N/A
  instances.[N].status
    string    **Definition**
    Instance status
    **Range**
    - normal: An instance is available.
    - abnormal: An instance is abnormal.
    - creating: An instance is being created.
    - frozen: An instance is frozen.
    - data_disk_full: An instance disk is full.
    - createfail: An instance failed to be created.
    - enlargefail: Instance nodes failed to be added.
  instances.[N].subnet_id
    string    **Definition**
    Subnet ID
    **Range**
    One GeminiDB Cassandra instance may use multiple subnets. For the subnet ID, see Table 10.
  instances.[N].time_zone
    string    **Definition**
    Time zone
    **Range**
    N/A
  instances.[N].updated
    string    **Definition**
    Time when an instance is updated
    **Range**
    N/A
  instances.[N].vpc_id
    string    **Definition**
    VPC ID
    **Range**
    N/A
  total_count
    integer    **Definition**
    Total number of records.
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "instances": [
    {
      "actions": [
        "CREATE"
      ],
      "availability_zone": "cn-north-4a,cn-north-4b,cn-north-4c",
      "backup_strategy": {
        "keep_days": 7,
        "start_time": "16:00-17:00"
      },
      "created": "2019-01-17T07:05:52",
      "datastore": {
        "patch_available": false,
        "type": "cassandra",
        "version": "3.11",
        "whole_version": "3.11.3"
      },
      "db_user_name": "rwuser",
      "engine": "rocksDB",
      "enterprise_project_id": "0",
      "groups": {
        "id": "0b0ff12541794e1084f6827e424be2d6gr06",
        "nodes": [
          {
            "availability_zone": "cn-north-4c",
            "id": "233eaac9c6f245c0bb9c2d21eea12d1bno06",
            "name": "nosql-efa6_priam_node_1",
            "private_ip": "192.168.0.174",
            "spec_code": "geminidb.cassandra.xlarge.4",
            "status": "normal",
            "subnet_id": "f1df08c5-71d1-406a-aff0-de435a51007b",
            "support_reduce": false
          },
          {
            "availability_zone": "cn-north-4b",
            "id": "d57d76d6320a4a7b86db82c317550c4ano06",
            "name": "nosql-efa6_priam_node_2",
            "private_ip": "192.168.0.175",
            "spec_code": "geminidb.cassandra.xlarge.4",
            "status": "normal",
            "subnet_id": "f1df08c5-71d1-406a-aff0-de435a51007b",
            "support_reduce": false
          },
          {
            "availability_zone": "cn-north-4a",
            "id": "f46b0a1cf4d9400e9fd7af17f8742d37no06",
            "name": "nosql-efa6_priam_node_3",
            "private_ip": "192.168.0.176",
            "spec_code": "geminidb.cassandra.xlarge.4",
            "status": "normal",
            "subnet_id": "f1df08c5-71d1-406a-aff0-de435a51007b",
            "support_reduce": true
          }
        ],
        "status": "creating",
        "volume": {
          "size": 10,
          "used": 0.33
        }
      },
      "id": "8436a91546294036b75931e879882200in06",
      "lb_ip_address": "192.168.11.145",
      "lb_port": "8635",
      "maintenance_window": "02:00-06:00",
      "mode": "Cluster",
      "name": "nosql-efa6",
      "pay_mode": 0,
      "port": "8635",
      "region": "aaa",
      "security_group_id": "7aa51dbf-5b63-40db-9724-dad3c4828b58",
      "ssl": 1,
      "status": "normal",
      "subnet_id": "f1df08c5-71d1-406a-aff0-de435a51007b",
      "time_zone": "",
      "updated": "2019-01-17T07:05:47",
      "vpc_id": "674e9b42-cd8d-4d25-a2e6-5abcc565b961"
    }
  ],
  "total_count": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
