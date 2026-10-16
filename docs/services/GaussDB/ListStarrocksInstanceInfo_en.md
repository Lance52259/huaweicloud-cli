# ListStarrocksInstanceInfo

This API is used to query a StarRocks instance.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/starrocks/{{starrocks_instance_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type. Default value: **en-us**.
    Value:
    - **en-us**
    - **zh-cn**
  --instance_id
    required    string    path    TaurusDB instance ID, which is compliant with the UUID format.
  --starrocks_instance_id
    required    string    path    StarRocks instance ID, which is compliant with the UUID format.
```

## Examples

```bash
hcloud GaussDB ListStarrocksInstanceInfo --cli-profile=profileName --project_id=value --instance_id=value --starrocks_instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  instances.[N].id
    string    Instance ID, which is compliant with the UUID format.
  instances.[N].name
    string    Instance name.
  instances.[N].project_id
    string    Project ID of a tenant in a region.
  instances.[N].public_ip
    string    Public IP address.
  instances.[N].data_vip
    string    Data IP address of the frontend node. Use commas (,) to separate multiple IP addresses.
  instances.[N].can_enable_public_access
    boolean    Whether the instance can be accessed from a public network.
  instances.[N].current_backup_node_id
    string    ID of the backup node.
  instances.[N].cluster_mode
    string    Deployment mode.
  instances.[N].status
    string    Instance status.
  instances.[N].is_frozen
    integer    Whether the instance is frozen.
  instances.[N].frozen_time
    integer    Frozen time.
  instances.[N].db_user
    string    Default username.
  instances.[N].bak_period
    string    Backup cycle.
  instances.[N].bak_keep_day
    integer    Backup retention days.
  instances.[N].bak_expected_start_time
    integer    Estimated backup start time.
  instances.[N].data_store_version_id
    string    Database version ID.
  instances.[N].data_store_version
    string    Database version.
  instances.[N].data_store_type
    string    DB engine.
  instances.[N].create_at
    integer    Time when the instance was created
  instances.[N].update_at
    integer    Time when the instance was updated.
  instances.[N].delete_at
    integer    Time when an instance was deleted.
  instances.[N].db_port
    string    Database port.
  instances.[N].param_group
    string    Parameter template.
  instances.[N].actions.[N].id
    string    Instance or node action ID.
  instances.[N].actions.[N].action
    string    Instance or node action name.
  instances.[N].actions.[N].object_id
    string    Object ID of the instance or node action.
  instances.[N].actions.[N].type
    string    Instance or node action type.
  instances.[N].actions.[N].job_id
    string    Task ID of the instance or node action.
  instances.[N].actions.[N].status
    string    Instance or node action status.
  instances.[N].actions.[N].created_at
    integer    Time when the instance or node action was created.
  instances.[N].actions.[N].updated_at
    integer    Time when the instance or node action was updated.
  instances.[N].create_fail_error_code
    string    Error code for an instance creation failure.
  instances.[N].users_sync_switch_on
    boolean    **Definition**
    
    Status of the account synchronization switch.
    
    **Range**
    
    - **true**: enabled
    - **false**: disabled
  instances.[N].groups.[N].id
    string    Group ID.
  instances.[N].groups.[N].name
    string    Group name.
  instances.[N].groups.[N].nodes.[N].id
    string    Instance node ID.
  instances.[N].groups.[N].nodes.[N].name
    string    Instance node name.
  instances.[N].groups.[N].nodes.[N].type
    string    Instance node type.
  instances.[N].groups.[N].nodes.[N].status
    string    Node status.
    
    Value:
    
    - **creating**: The node is being created.
    
    - **normal**: The node is normal.
    
    - **abnormal**: The node is abnormal.
    
    - **createfail**: The node failed to be created.
  instances.[N].groups.[N].nodes.[N].period
    string    Instance node subscription period.
  instances.[N].groups.[N].nodes.[N].volume.type
    string    Storage type of the instance node.
  instances.[N].groups.[N].nodes.[N].volume.size
    string    Storage space of the instance node.
  instances.[N].groups.[N].nodes.[N].cpu
    string    vCPUs of the instance node.
  instances.[N].groups.[N].nodes.[N].mem
    string    Memory size (GB) of the instance node.
  instances.[N].groups.[N].nodes.[N].datastore.id
    string    Database ID.
  instances.[N].groups.[N].nodes.[N].datastore.type
    string    Database type.
  instances.[N].groups.[N].nodes.[N].datastore.version
    string    Database version.
  instances.[N].groups.[N].nodes.[N].actions.[N].id
    string    Instance or node action ID.
  instances.[N].groups.[N].nodes.[N].actions.[N].action
    string    Instance or node action name.
  instances.[N].groups.[N].nodes.[N].actions.[N].object_id
    string    Object ID of the instance or node action.
  instances.[N].groups.[N].nodes.[N].actions.[N].type
    string    Instance or node action type.
  instances.[N].groups.[N].nodes.[N].actions.[N].job_id
    string    Task ID of the instance or node action.
  instances.[N].groups.[N].nodes.[N].actions.[N].status
    string    Instance or node action status.
  instances.[N].groups.[N].nodes.[N].actions.[N].created_at
    integer    Time when the instance or node action was created.
  instances.[N].groups.[N].nodes.[N].actions.[N].updated_at
    integer    Time when the instance or node action was updated.
  instances.[N].groups.[N].nodes.[N].priority
    integer    Node priority.
  instances.[N].groups.[N].nodes.[N].frozen_flag
    integer    Frozen flag.
  instances.[N].groups.[N].nodes.[N].db_port
    integer    Database port. The default value is **3306**.
  instances.[N].groups.[N].nodes.[N].pay_model
    string    Payment method.
  instances.[N].groups.[N].nodes.[N].order_id
    string    Order ID.
  instances.[N].groups.[N].nodes.[N].traffic_ip
    string    Data IP address.
  instances.[N].groups.[N].nodes.[N].traffic_ipv6
    string    Data IPv6 address.
  instances.[N].groups.[N].nodes.[N].az_code
    string    AZ code.
  instances.[N].groups.[N].nodes.[N].az_description
    string    AZ description.
  instances.[N].groups.[N].nodes.[N].az_type
    string    AZ type.
  instances.[N].groups.[N].nodes.[N].region_code
    string    Region where an instance is deployed.
  instances.[N].groups.[N].nodes.[N].create_at
    integer    Time when a node was created.
  instances.[N].groups.[N].nodes.[N].update_at
    integer    Time when a node was updated.
  instances.[N].groups.[N].nodes.[N].flavor_id
    string    Node specification ID.
  instances.[N].groups.[N].nodes.[N].flavor_ref
    string    Node specification code.
  instances.[N].groups.[N].nodes.[N].iass_flavor_ref
    string    IaaS specification code.
  instances.[N].groups.[N].nodes.[N].max_connections
    string    Maximum number of public network connections.
  instances.[N].groups.[N].nodes.[N].vpc_id
    string    VPC ID.
  instances.[N].groups.[N].nodes.[N].subnet_id
    string    Subnet ID.
  instances.[N].groups.[N].nodes.[N].need_restart
    boolean    Whether a reboot is required for parameter updates.
  instances.[N].groups.[N].nodes.[N].sg_id
    string    Security group.
  instances.[N].groups.[N].nodes.[N].param_group.{*}.id
    string    Parameter template ID.
  instances.[N].groups.[N].nodes.[N].param_group.{*}.name
    string    Parameter template name.
  instances.[N].groups.[N].group_type_name
    string    Instance group type name.
  instances.[N].groups.[N].group_node_type
    string    Type of the node in the instance group.
  instances.[N].ops_window.period
    string    Time window period.
  instances.[N].ops_window.start_time
    string    Start time of the time window.
  instances.[N].ops_window.end_time
    string    End time of the time window.
  instances.[N].tags_info.tags.[N].key
    string    Tag key. The value contains a maximum of 36 unicode characters. It cannot be an empty string, a space, or left blank.
    
    Only uppercase letters, lowercase letters, digits, hyphens (-), and underscores (_) are allowed.
  instances.[N].tags_info.tags.[N].value
    string    Tag value. The value contains a maximum of 43 Unicode characters. It can be an empty string.
    
    Only uppercase letters, lowercase letters, digits, periods (.), hyphens (-), and underscores (_) are allowed.
  instances.[N].tags_info.sys_tags.[N].key
    string    Tag key. The value contains a maximum of 36 unicode characters. It cannot be an empty string, a space, or left blank.
    
    Only uppercase letters, lowercase letters, digits, hyphens (-), and underscores (_) are allowed.
  instances.[N].tags_info.sys_tags.[N].value
    string    Tag value. The value contains a maximum of 43 Unicode characters. It can be an empty string.
    
    Only uppercase letters, lowercase letters, digits, periods (.), hyphens (-), and underscores (_) are allowed.
  instances.[N].time_zone
    string    Time zone.
  instances.[N].backup_used_space
    string    Used backup space.
  instances.[N].az_mode
    string    AZ type.
    
    Value:
    
    - **single**: single AZ
    - **multi**: multiple AZs
  instances.[N].enterprise_project_id
    string    Enterprise project ID.
  instances.[N].port_info.mysql_port
    integer    MySQL port. The default value is **3306**.
  instances.[N].fe_node_volume_code
    string    Storage type of the frontend node.
  instances.[N].be_node_volume_code
    string    Storage type of the backend node.
  instances.[N].fe_node_volume_size
    string    Storage space of the frontend node.
  instances.[N].be_node_volume_size
    string    Storage space of the backend node.
  instances.[N].support_data_replication
    boolean    Whether replicas are supported.
  instances.[N].new_version_available
    boolean    Whether there is a new DB version available.
  instances.[N].ssl_option
    boolean    Whether to enable SSL.
  instances.[N].dedicated_resource_id
    string    Dedicated resource pool ID. This parameter is only returned when the instance belongs to a dedicated resource pool.
  instances.[N].pay_model
    string    Payment method.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "instances": [
    {
      "actions": [],
      "az_mode": "single",
      "backup_used_space": null,
      "bak_expected_start_time": null,
      "bak_keep_day": null,
      "bak_period": null,
      "be_node_volume_code": "gaussdb.sr.evs.ultrahighio",
      "be_node_volume_size": "50000000000",
      "can_enable_public_access": false,
      "cluster_mode": "Cluster",
      "create_at": 1711421838049,
      "create_fail_error_code": "500000",
      "current_backup_node_id": null,
      "data_store_type": "star-rocks",
      "data_store_version": "3.1.6.0",
      "data_store_version_id": "38197973-8895-36ed-b853-52daeefb6d3a",
      "data_vip": "10.0.0.156,10.0.0.179,10.0.0.199,10.0.0.152",
      "db_port": "3306",
      "db_user": null,
      "dedicated_resource_id": null,
      "delete_at": null,
      "enterprise_project_id": "0",
      "fe_node_volume_code": "gaussdb.sr.evs.ultrahighio",
      "fe_node_volume_size": "50000000000",
      "frozen_time": null,
      "groups": [
        {
          "group_node_type": "fe",
          "group_type_name": "starrocks",
          "id": "73a7c579381041e1867e9facdf11ca7egr17",
          "name": "htap-7ef5_fe_shard01",
          "nodes": [
            {
              "actions": [],
              "az_code": "cn-southwest-244d",
              "az_description": "az4",
              "az_type": "Center",
              "cpu": "4",
              "create_at": 1711421838049,
              "datastore": {
                "id": "38197973-8895-36ed-b853-52daeefb6d3a",
                "type": "star-rocks",
                "version": "3.1.6.0"
              },
              "db_port": 3306,
              "flavor_id": "afef3bfd-ac7c-32e1-ba44-c388acbb196a",
              "flavor_ref": "gaussdb.sr-fe.xlarge.x86.4",
              "frozen_flag": 0,
              "iass_flavor_ref": "c6.xlarge.4",
              "id": "21f14a5974a540f2afb541eaf6e90107no17",
              "max_connections": "0",
              "mem": "16",
              "name": "htap-7ef5_fe_shard01_node04",
              "need_restart": false,
              "order_id": null,
              "param_group": null,
              "pay_model": "0",
              "period": "null",
              "priority": 1,
              "region_code": "cn-southwest-244",
              "sg_id": "967a0ac2-3cae-4e57-a49a-d0f6ff07dcc1",
              "status": "normal",
              "subnet_id": "2ce0bc80-bfc5-4d5e-9b78-a7f91572e03b",
              "traffic_ip": "10.0.0.156",
              "traffic_ipv6": "",
              "type": "fe-follower",
              "update_at": 1711422776266,
              "volume": {
                "iops": null,
                "size": "50000000000",
                "type": "SSD",
                "used": null
              },
              "vpc_id": "d5a1a29b-1476-490f-9682-c1a59593e7b0"
            },
            {
              "actions": [],
              "az_code": "cn-southwest-244d",
              "az_description": "az4",
              "az_type": "Center",
              "cpu": "4",
              "create_at": 1711421838049,
              "datastore": {
                "id": "38197973-8895-36ed-b853-52daeefb6d3a",
                "type": "star-rocks",
                "version": "3.1.6.0"
              },
              "db_port": 3306,
              "flavor_id": "afef3bfd-ac7c-32e1-ba44-c388acbb196a",
              "flavor_ref": "gaussdb.sr-fe.xlarge.x86.4",
              "frozen_flag": 0,
              "iass_flavor_ref": "c6.xlarge.4",
              "id": "60c7b1dda3c14366b9e6314de0be905bno17",
              "max_connections": "0",
              "mem": "16",
              "name": "htap-7ef5_fe_shard01_node03",
              "need_restart": false,
              "order_id": null,
              "param_group": null,
              "pay_model": "0",
              "period": "null",
              "priority": 1,
              "region_code": "cn-southwest-244",
              "sg_id": "967a0ac2-3cae-4e57-a49a-d0f6ff07dcc1",
              "status": "normal",
              "subnet_id": "2ce0bc80-bfc5-4d5e-9b78-a7f91572e03b",
              "traffic_ip": "10.0.0.179",
              "traffic_ipv6": "",
              "traffic_vip": "",
              "traffic_vipv6": "",
              "type": "fe-follower",
              "update_at": 1711421838049,
              "volume": {
                "iops": null,
                "size": "50000000000",
                "type": "SSD",
                "used": null
              },
              "vpc_id": "d5a1a29b-1476-490f-9682-c1a59593e7b0"
            },
            {
              "actions": [],
              "az_code": "cn-southwest-244d",
              "az_description": "az4",
              "az_type": "Center",
              "cpu": "4",
              "create_at": 1711421838049,
              "datastore": {
                "id": "38197973-8895-36ed-b853-52daeefb6d3a",
                "type": "star-rocks",
                "version": "3.1.6.0"
              },
              "db_port": 3306,
              "flavor_id": "afef3bfd-ac7c-32e1-ba44-c388acbb196a",
              "flavor_ref": "gaussdb.sr-fe.xlarge.x86.4",
              "frozen_flag": 0,
              "iass_flavor_ref": "c6.xlarge.4",
              "id": "c786d7b2593645ffac4544a3107943b4no17",
              "max_connections": "0",
              "mem": "16",
              "name": "htap-7ef5_fe_shard01_node02",
              "need_restart": false,
              "order_id": null,
              "param_group": null,
              "pay_model": "0",
              "period": "null",
              "priority": 1,
              "region_code": "cn-southwest-244",
              "sg_id": "967a0ac2-3cae-4e57-a49a-d0f6ff07dcc1",
              "status": "normal",
              "subnet_id": "2ce0bc80-bfc5-4d5e-9b78-a7f91572e03b",
              "traffic_ip": "10.0.0.199",
              "traffic_ipv6": "",
              "traffic_vip": "",
              "traffic_vipv6": "",
              "type": "fe-follower",
              "update_at": 1711421838049,
              "volume": {
                "iops": null,
                "size": "50000000000",
                "type": "SSD",
                "used": null
              },
              "vpc_id": "d5a1a29b-1476-490f-9682-c1a59593e7b0"
            },
            {
              "actions": [],
              "az_code": "cn-southwest-244d",
              "az_description": "az4",
              "az_type": "Center",
              "cpu": "4",
              "create_at": 1711421838049,
              "datastore": {
                "id": "38197973-8895-36ed-b853-52daeefb6d3a",
                "type": "star-rocks",
                "version": "3.1.6.0"
              },
              "db_port": 3306,
              "flavor_id": "afef3bfd-ac7c-32e1-ba44-c388acbb196a",
              "flavor_ref": "gaussdb.sr-fe.xlarge.x86.4",
              "frozen_flag": 0,
              "iass_flavor_ref": "c6.xlarge.4",
              "id": "ffb9f510f9934b0384789a2a4652d3e0no17",
              "max_connections": "0",
              "mem": "16",
              "name": "htap-7ef5_fe_shard01_node01",
              "need_restart": false,
              "order_id": null,
              "param_group": null,
              "pay_model": "0",
              "period": "null",
              "priority": 1,
              "region_code": "cn-southwest-244",
              "sg_id": "967a0ac2-3cae-4e57-a49a-d0f6ff07dcc1",
              "status": "abnormal",
              "subnet_id": "2ce0bc80-bfc5-4d5e-9b78-a7f91572e03b",
              "traffic_ip": "10.0.0.152",
              "traffic_ipv6": "",
              "type": "fe-leader",
              "update_at": 1711422932204,
              "volume": {
                "iops": null,
                "size": "50000000000",
                "type": "SSD",
                "used": null
              },
              "vpc_id": "d5a1a29b-1476-490f-9682-c1a59593e7b0"
            }
          ]
        },
        {
          "group_node_type": "be",
          "group_type_name": "starrocks",
          "id": "bf50855824c9485f9368845dfb4457dcgr17",
          "name": "htap-7ef5_be_shard01",
          "nodes": [
            {
              "actions": [],
              "az_code": "cn-southwest-244d",
              "az_description": "az4",
              "az_type": "Center",
              "cpu": "4",
              "create_at": 1711421838049,
              "datastore": {
                "id": "38197973-8895-36ed-b853-52daeefb6d3a",
                "type": "star-rocks",
                "version": "3.1.6.0"
              },
              "db_port": 3306,
              "flavor_id": "de565db8-0a96-37ea-9388-61167624712c",
              "flavor_ref": "gaussdb.sr-be.xlarge.x86.4",
              "frozen_flag": 0,
              "iass_flavor_ref": "c6.xlarge.4",
              "id": "98e7f36d39fb4d9ca7c92c8c1fa4991ano17",
              "max_connections": "0",
              "mem": "16",
              "name": "htap-7ef5_be_shard01_node02",
              "need_restart": false,
              "order_id": null,
              "param_group": null,
              "pay_model": "0",
              "period": "null",
              "priority": 1,
              "region_code": "cn-southwest-244",
              "sg_id": "967a0ac2-3cae-4e57-a49a-d0f6ff07dcc1",
              "status": "normal",
              "subnet_id": "2ce0bc80-bfc5-4d5e-9b78-a7f91572e03b",
              "traffic_ip": "10.0.0.202",
              "traffic_ipv6": "",
              "traffic_vip": "",
              "traffic_vipv6": "",
              "type": "be",
              "update_at": 1711422835209,
              "volume": {
                "iops": null,
                "size": "50000000000",
                "type": "SSD",
                "used": null
              },
              "vpc_id": "d5a1a29b-1476-490f-9682-c1a59593e7b0"
            },
            {
              "actions": [],
              "az_code": "cn-southwest-244d",
              "az_description": "az4",
              "az_type": "Center",
              "cpu": "4",
              "create_at": 1711421838049,
              "datastore": {
                "id": "38197973-8895-36ed-b853-52daeefb6d3a",
                "type": "star-rocks",
                "version": "3.1.6.0"
              },
              "db_port": 3306,
              "flavor_id": "de565db8-0a96-37ea-9388-61167624712c",
              "flavor_ref": "gaussdb.sr-be.xlarge.x86.4",
              "frozen_flag": 0,
              "iass_flavor_ref": "c6.xlarge.4",
              "id": "be254b607c5e4f3d97c4d7886043e5bcno17",
              "max_connections": "0",
              "mem": "16",
              "name": "htap-7ef5_be_shard01_node03",
              "need_restart": false,
              "order_id": null,
              "param_group": null,
              "pay_model": "0",
              "period": "null",
              "priority": 1,
              "region_code": "cn-southwest-244",
              "sg_id": "967a0ac2-3cae-4e57-a49a-d0f6ff07dcc1",
              "status": "normal",
              "subnet_id": "2ce0bc80-bfc5-4d5e-9b78-a7f91572e03b",
              "traffic_ip": "10.0.0.115",
              "traffic_ipv6": "",
              "traffic_vip": "",
              "traffic_vipv6": "",
              "type": "be",
              "update_at": 1711421838049,
              "volume": {
                "iops": null,
                "size": "50000000000",
                "type": "SSD",
                "used": null
              },
              "vpc_id": "d5a1a29b-1476-490f-9682-c1a59593e7b0"
            },
            {
              "actions": [],
              "az_code": "cn-southwest-244d",
              "az_description": "az4",
              "az_type": "Center",
              "cpu": "4",
              "create_at": 1711421838049,
              "datastore": {
                "id": "38197973-8895-36ed-b853-52daeefb6d3a",
                "type": "star-rocks",
                "version": "3.1.6.0"
              },
              "db_port": 3306,
              "flavor_id": "de565db8-0a96-37ea-9388-61167624712c",
              "flavor_ref": "gaussdb.sr-be.xlarge.x86.4",
              "frozen_flag": 0,
              "iass_flavor_ref": "c6.xlarge.4",
              "id": "c8899a3a68184de6a7fd140028392b27no17",
              "max_connections": "0",
              "mem": "16",
              "name": "htap-7ef5_be_shard01_node01",
              "need_restart": false,
              "order_id": null,
              "param_group": null,
              "pay_model": "0",
              "period": "null",
              "priority": 1,
              "region_code": "cn-southwest-244",
              "sg_id": "967a0ac2-3cae-4e57-a49a-d0f6ff07dcc1",
              "status": "normal",
              "subnet_id": "2ce0bc80-bfc5-4d5e-9b78-a7f91572e03b",
              "traffic_ip": "10.0.0.17",
              "traffic_ipv6": "",
              "traffic_vip": "",
              "traffic_vipv6": "",
              "type": "be",
              "update_at": 1711421838049,
              "volume": {
                "iops": null,
                "size": "50000000000",
                "type": "SSD",
                "used": null
              },
              "vpc_id": "d5a1a29b-1476-490f-9682-c1a59593e7b0"
            }
          ]
        }
      ],
      "id": "b6280c323ce449f2ad02af74e21f3dc5in17",
      "is_frozen": 0,
      "name": "htap-7ef5",
      "new_version_available": false,
      "ops_window": {
        "end_time": "22:00",
        "period": null,
        "start_time": "18:00"
      },
      "param_group": null,
      "pay_model": "0",
      "port_info": {
        "mysql_port": 3306
      },
      "project_id": "23a50154cf494ec9ad6883979a12db0a",
      "public_ip": "",
      "ssl_option": false,
      "status": "abnormal",
      "support_data_replication": true,
      "tags_info": {
        "sys_tags": [
          {
            "key": "_sys_enterprise_project_id",
            "value": "0"
          }
        ],
        "tags": []
      },
      "time_zone": "UTC+08:00",
      "update_at": 1711423400451,
      "users_sync_switch_on": false
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DBS.200082",
  "error_msg": "The available IP addresses in the selected subnet are insufficient."
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "DBS.200082",
  "error_msg": "The available IP addresses in the selected subnet are insufficient."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
