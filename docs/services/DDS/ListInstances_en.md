# ListInstances

This API is used to query DB instances and details based on specified conditions.

- Service: DDS (DDS)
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
    optional    string    query    Specifies the database type. The value is DDS-Community.
  --id
    optional    string    query    Specifies the instance ID, which can be obtained by calling the API for querying instances and details. If you do not have an instance, you can call the API used for creating an instance.
  --limit
    optional    integer    query    Specifies the maximum allowed number of DB instances.
    The value ranges from 1 to 100. If this parameter is not transferred, the first 100 DB instances are queried by default.
  --mode
    optional    string    query    Specifies the instance type.
    - Sharding indicates the cluster instance.
    - ReplicaSet indicate the replica set instance.
    - Single indicates the single node instance.
  --name
    optional    string    query    Querying DB Instances
    If you use asterisk (*) at the beginning of the name, fuzzy search results are returned. Otherwise, the exact results are returned.
    - The asterisk (*) is a reserved character in the system and cannot be used alone.
  --offset
    optional    integer    query    Specifies the index position. The query starts from the next instance creation time indexed by this parameter under a specified project. If offset is set to N, the resource query starts from the N+1 piece of data.
    The value must be greater than or equal to 0. If this parameter is not transferred, offset is set to 0 by default, indicating that the query starts from the latest created DB instance.
  --subnet_id
    optional    string    query    Specifies the network ID of the subnet.
  --tags
    optional    string    query    Query based on the instance tag key and value.
    {key} indicates the tag key, and {value} indicates the tag value. A maximum of 20 key-value pairs are supported. The key cannot be empty or duplicate, but the value can be empty.
    To query instances with multiple tag keys and values, separate key-value pairs with commas (,).
  --vpc_id
    optional    string    query    Specifies the VPC ID.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DDS ListInstances --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DDS ListInstances --skeleton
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
    "tags": "value",
    "vpc_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DDS ListInstances --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  instances.[N].id
    string    Indicates the DB instance information.
  instances.[N].name
    string    Indicates the DB instance name.
  instances.[N].remark
    string    Indicates the DB instance remark.
  instances.[N].status
    string    Indicates the DB instance status.
    Valid value:
    - normal: indicates that the instance is running properly.
    - abnormal: indicates that the instance is abnormal.
    - creating: indicates that the instance is being created.
    - frozen: indicates that the instance is frozen.
    - data_disk_full: indicates that the instance disk is full.
    - createfail: indicates that the instance failed to be created.
    - enlargefail: indicates that nodes failed to be added to the instance.
  instances.[N].port
    string    Indicates the database port number. The port range is 2100 to 9500.
  instances.[N].mode
    string    Indicates the instance type, which is the same as the request parameter.
  instances.[N].region
    string    Indicates the region where the DB instance is deployed.
  instances.[N].datastore.type
    string    Indicates the DB engine.
  instances.[N].datastore.version
    string    Indicates the database version.
  instances.[N].datastore.patch_available
    boolean    whether there is a patch available for upgrading the instance. If true is returned, the instance can be upgraded using a patch.
  instances.[N].datastore.whole_version
    string    The complete version number of the database.
  instances.[N].engine
    string    Indicates the storage engine. The value is wiredTiger.
  instances.[N].created
    string    Indicates the DB instance creation time.
  instances.[N].updated
    string    Indicates the time when a DB instance is updated.
  instances.[N].db_user_name
    string    Indicates the default username. The value is rwuser.
  instances.[N].ssl
    integer    Indicates that SSL is enabled or not.
    - 1: indicate that SSL is enabled.
    - 0: indicate that SSL is disabled.
  instances.[N].vpc_id
    string    Indicates the VPC ID.
  instances.[N].subnet_id
    string    Indicates the network ID of the subnet.
  instances.[N].security_group_id
    string    Indicates the security group ID.
  instances.[N].backup_strategy.start_time
    string    Indicates the backup time window. Automated backups will be triggered during the backup time window. The current time is the UTC time.
  instances.[N].backup_strategy.keep_days
    integer    Indicates the number of days to retain the generated backup files. The value range is from 0 to 732.
  instances.[N].pay_mode
    string    Indicates the billing mode.
    - 0: indicates the pay-per-use billing mode.
    - 1: indicates the yearly/monthly billing mode.
  instances.[N].maintenance_window
    string    Indicates the maintenance time window.
  instances.[N].groups.[N].type
    string    Indicates the node type.
    Valid value:
    - shard
    - config
    - mongos
    - replica
    - single
  instances.[N].groups.[N].id
    string    Indicates the group ID. This parameter is valid only when the node type is shard or config.
  instances.[N].groups.[N].name
    string    Indicates the group name. This parameter is valid only when the node type is shard or config.
  instances.[N].groups.[N].status
    string    Indicates the group status. This parameter is valid only when the node type is shard or config.
  instances.[N].groups.[N].volume.size
    string    Indicates the disk size. Unit: GB
  instances.[N].groups.[N].volume.used
    string    Indicates the disk usage. Unit: GB
  instances.[N].groups.[N].nodes.[N].id
    string    Indicates the node ID.
  instances.[N].groups.[N].nodes.[N].name
    string    Indicates the node name.
  instances.[N].groups.[N].nodes.[N].status
    string    Indicates the node status.
  instances.[N].groups.[N].nodes.[N].role
    string    Indicates the node role.
    Valid value:
    - master: This value is returned for the mongos node.
    - Primary: This value is returned for the primary shard and config nodes, the primary node of a replica set, and a single node.
    - Secondary: This value is returned for the secondary shard and config nodes, and the secondary node of a replica set.
    - Hidden: This value is returned for the hidden shard and config nodes, and the hidden node of a replica set.
    - unknown. This value is returned when the node is abnormal.
  instances.[N].groups.[N].nodes.[N].private_ip
    string    Indicates the private IP address of a node.By default, this parameter is valid only for mongos nodes, replica set instances, and single node instances. The value exists only after ECSs are created successfully. Otherwise, the value is "".
  instances.[N].groups.[N].nodes.[N].public_ip
    string    Indicates the EIP that has been bound. The value is "". This parameter is valid only for mongos nodes of cluster instances, primary nodes and secondary nodes of replica set instances, and single node instances.
  instances.[N].groups.[N].nodes.[N].spec_code
    string    Indicates the resource specification code.
  instances.[N].groups.[N].nodes.[N].availability_zone
    string    Indicates the AZ.
  instances.[N].groups.[N].nodes.[N].nat_gateway_id
    string    ID of the public NAT gateway. You can call the API for Querying Public NAT Gateways to obtain the value.
  instances.[N].groups.[N].nodes.[N].external_service_port
    integer    Port of the EIP for providing services for external systems. The value ranges from 1 to 65535.
  instances.[N].disk_encryption_id
    string    Indicates the disk encryption key ID.
  instances.[N].enterprise_project_id
    string    Indicates the enterprise project ID. If the value is 0, the resource belongs to the default enterprise project.
  instances.[N].time_zone
    string    Indicates the time zone.
  instances.[N].dss_pool_id
    string    Indicates the DSS storage pool ID of the DeC user.
  instances.[N].actions.[N]
    array<string>    Indicates the operation that is executed on the DB instance.
  instances.[N].order_id
    string    Indicates the order ID.
  instances.[N].tags.[N].key
    string    Indicates the tag key.
  instances.[N].tags.[N].value
    string    Indicates the tag value.
  total_count
    integer    Indicates the total number of queried records.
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
      "backup_strategy": {
        "keep_days": 7,
        "start_time": "16:00-17:00"
      },
      "created": "2019-01-17T07:05:52",
      "datastore": {
        "type": "DDS-Community",
        "version": "3.4"
      },
      "db_user_name": "rwuser",
      "dss_pool_id": "f5f84ed7-6f19-4bd4-99d7-b450ad6cc4dd",
      "engine": "wiredTiger",
      "enterprise_project_id": "0",
      "groups": {
        "nodes": [
          {
            "availability_zone": "bbb",
            "id": "233eaac9c6f245c0bb9c2d21eea12d1bno02",
            "name": "dds-efa6_replica_node_2",
            "private_ip": "192.168.0.174",
            "public_ip": "",
            "role": "Primary",
            "spec_code": "dds.s2.medium.4.shard",
            "status": "normal"
          },
          {
            "availability_zone": "bbb",
            "id": "d57d76d6320a4a7b86db82c317550c4ano02",
            "name": "dds-efa6_replica_node_1",
            "private_ip": "192.168.0.39",
            "public_ip": "",
            "role": "Hidden",
            "spec_code": "dds.s2.medium.4.shard",
            "status": "normal"
          },
          {
            "availability_zone": "bbb",
            "id": "f46b0a1cf4d9400e9fd7af17f8742d37no02",
            "name": "dds-efa6_replica_node_3",
            "private_ip": "192.168.0.176",
            "public_ip": "",
            "role": "Secondary",
            "spec_code": "dds.s2.medium.4.shard",
            "status": "normal"
          }
        ],
        "type": "replica",
        "volume": {
          "size": 10,
          "used": 0.33
        }
      },
      "id": "8436a91546294036b75931e879882200in02",
      "maintenance_window": "02:00-06:00",
      "mode": "ReplicaSet",
      "name": "dds-efa6",
      "pay_mode": 0,
      "port": 8635,
      "region": "aaa",
      "remark": "test",
      "security_group_id": "7aa51dbf-5b63-40db-9724-dad3c4828b58",
      "ssl": 1,
      "status": "normal",
      "subnet_id": "f1df08c5-71d1-406a-aff0-de435a51007b",
      "tags": [
        {
          "key": "dds001",
          "value": "dds001"
        }
      ],
      "time_zone": "",
      "updated": "2019-01-17T07:05:47",
      "vpc_id": "674e9b42-cd8d-4d25-a2e6-5abcc565b961"
    },
    {
      "actions": [
        "CREATE"
      ],
      "backup_strategy": {
        "keep_days": 7,
        "start_time": "17:00-18:00"
      },
      "created": "2019-01-17T07:04:39",
      "datastore": {
        "type": "DDS-Community",
        "version": "3.4"
      },
      "db_user_name": "rwuser",
      "engine": "wiredTiger",
      "enterprise_project_id": "0",
      "groups": {
        "nodes": [
          {
            "availability_zone": "bbb",
            "id": "bd4dccbd53ae48d5bd3046bebf715079no02",
            "name": "dds-5699_single_node_1",
            "private_ip": "192.168.0.9",
            "public_ip": "",
            "role": "Primary",
            "spec_code": "dds.mongodb.c6.medium.4.single",
            "status": "normal"
          }
        ],
        "type": "single",
        "volume": {
          "size": 10,
          "used": 0.33
        }
      },
      "id": "d77905385f114217b75ae7d6ab9a7588in02",
      "maintenance_window": "02:00-06:00",
      "mode": "Single",
      "name": "dds-5699",
      "pay_mode": 0,
      "port": 8635,
      "region": "aaa",
      "remark": "测试",
      "security_group_id": "7aa51dbf-5b63-40db-9724-dad3c4828b58",
      "ssl": 1,
      "status": "normal",
      "subnet_id": "f1df08c5-71d1-406a-aff0-de435a51007b",
      "tags": [
        {
          "key": "dds001",
          "value": "dds001"
        }
      ],
      "time_zone": "",
      "updated": "2019-01-17T07:04:33",
      "vpc_id": "674e9b42-cd8d-4d25-a2e6-5abcc565b961"
    },
    {
      "actions": [
        "CREATE"
      ],
      "backup_strategy": {
        "keep_days": 7,
        "start_time": "19:00-20:00"
      },
      "created": "2019-01-17T07:04:37",
      "datastore": {
        "patch_available": false,
        "type": "DDS-Community",
        "version": "3.4"
      },
      "db_user_name": "rwuser",
      "engine": "wiredTiger",
      "enterprise_project_id": "0",
      "groups": [
        {
          "nodes": [
            {
              "availability_zone": "bbb",
              "id": "a742c13a284949adad177672e8a0f01cno02",
              "name": "dds-32f4_mongos_node_1",
              "private_ip": "192.168.0.56",
              "public_ip": "",
              "role": "Primary",
              "spec_code": "dds.mongodb.c6.medium.4.mongos",
              "status": "normal"
            },
            {
              "availability_zone": "bbb",
              "id": "d4f66666b1d64ab28719da0526341c7eno02",
              "name": "dds-32f4_mongos_node_2",
              "private_ip": "192.168.0.185",
              "public_ip": "",
              "role": "Primary",
              "spec_code": "dds.mongodb.c6.medium.4.mongos",
              "status": "normal"
            }
          ],
          "type": "mongos"
        },
        {
          "nodes": [
            {
              "availability_zone": "bbb",
              "id": "0e9abaebe5974b63a5b221de6ee34cfeno02",
              "name": "dds-32f4_shard_2_node_3",
              "role": "Primary",
              "spec_code": "dds.mongodb.c6.medium.4.shard",
              "status": "normal"
            },
            {
              "availability_zone": "bbb",
              "id": "1d7f4c5476c04cc187f920925c2b601fno02",
              "name": "dds-32f4_shard_2_node_2",
              "role": "Hidden",
              "spec_code": "dds.mongodb.c6.medium.4.shard",
              "status": "normal"
            },
            {
              "availability_zone": "bbb",
              "id": "3dd2cce03da54fc08f10651cbfea778dno02",
              "name": "dds-32f4_shard_2_node_1",
              "role": "Secondary",
              "spec_code": "dds.mongodb.c6.medium.4.shard",
              "status": "normal"
            }
          ],
          "type": "shard",
          "volume": {
            "size": 10,
            "used": 0.33
          }
        },
        {
          "nodes": [
            {
              "availability_zone": "bbb",
              "id": "7422f7331b714ac39aa647a1ec968d33no02",
              "name": "dds-32f4_config_node_2",
              "role": "Primary",
              "spec_code": "dds.mongodb.c6.large.2.config",
              "status": "normal"
            },
            {
              "availability_zone": "bbb",
              "id": "9e3b343151044eda91ddb8a42ae5cbefno02",
              "name": "dds-32f4_config_node_3",
              "role": "Hidden",
              "spec_code": "dds.mongodb.c6.large.2.config",
              "status": "normal"
            },
            {
              "availability_zone": "bbb",
              "id": "c0053ca460ac4889841ffb14a886ec54no02",
              "name": "dds-32f4_config_node_1",
              "role": "Secondary",
              "spec_code": "dds.mongodb.c6.large.2.config",
              "status": "normal"
            }
          ],
          "type": "config",
          "volume": {
            "size": 10,
            "used": 0.33
          }
        }
      ],
      "id": "9136fd2a9fcd405ea4674276ce36dae8in02",
      "maintenance_window": "02:00-06:00",
      "mode": "Sharding",
      "name": "dds-32f4",
      "pay_mode": 0,
      "port": 8635,
      "region": "aaa",
      "remark": 123,
      "security_group_id": "7aa51dbf-5b63-40db-9724-dad3c4828b58",
      "ssl": 1,
      "status": "normal",
      "subnet_id": "f1df08c5-71d1-406a-aff0-de435a51007b",
      "tags": [
        {
          "key": "dds001",
          "value": "dds001"
        }
      ],
      "time_zone": "",
      "updated": "2019-01-17T07:04:31",
      "vpc_id": "674e9b42-cd8d-4d25-a2e6-5abcc565b961"
    }
  ],
  "total_count": 3
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
