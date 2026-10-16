# ListClickHouseInstance

This API is used to query instance details.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/clickhouse/{{clickhouse_instance_id}}`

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
  --clickhouse_instance_id
    required    string    path    ClickHouse instance ID, which is compliant with the UUID format.
  --instance_id
    required    string    path    TaurusDB instance ID, which is compliant with the UUID format.
```

## Examples

```bash
hcloud GaussDB ListClickHouseInstance --cli-profile=profileName --project_id=value --clickhouse_instance_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  instance.id
    string    Instance ID.
  instance.name
    string    Instance name.
  instance.project_id
    string    Project ID of a tenant in a region.
  instance.public_ip
    string    Public IP address.
  instance.can_enable_public_access
    boolean    Whether the instance can be accessed from a public network.
  instance.current_backup_node_id
    string    ID of the backup node.
  instance.cluster_mode
    string    Deployment mode.
    Value:
    - **Single**: single-node
    - **Ha**: primary/standby
  instance.status
    string    Instance status.
  instance.is_frozen
    integer    Whether the instance is frozen.
    Value:
    - **0**: unfrozen
    - **1**: frozen
  instance.frozen_time
    string    Frozen time.
  instance.db_user
    string    Default user.
  instance.bak_period
    string    Backup cycle.
  instance.bak_keep_day
    integer    Backup retention days.
  instance.bak_expected_start_time
    string    Estimated backup start time.
  instance.datastore_version_id
    string    Database version ID.
  instance.datastore_version
    string    Database version.
  instance.datastore_type
    string    DB engine.
  instance.create_at
    integer    Time when the instance was created
  instance.update_at
    integer    Time when the instance was updated.
  instance.delete_at
    integer    Time when an instance was deleted.
  instance.db_port
    string    Database port. Value range: 0–65535.
  instance.param_group.id
    string    Parameter ID.
  instance.param_group.name
    string    Parameter name.
  instance.actions.[N].id
    string    Instance action ID.
  instance.actions.[N].action
    string    Instance action name.
  instance.actions.[N].object_id
    string    Object ID of the instance action.
  instance.actions.[N].type
    string    Instance action type.
  instance.actions.[N].job_id
    string    Task ID of the instance action.
  instance.actions.[N].status
    string    Instance action status.
  instance.actions.[N].created_at
    integer    Time when an instance action was created.
  instance.actions.[N].updated_at
    integer    Time when an instance action was updated.
  instance.create_fail_error_code
    string    Error code for an instance creation failure.
  instance.groups.[N].id
    string    Group ID.
  instance.groups.[N].name
    string    Group name.
  instance.groups.[N].group_type_name
    string    Instance group type name. Only **clickhouse** is supported.
  instance.groups.[N].nodes.[N].id
    string    Instance node ID.
  instance.groups.[N].nodes.[N].name
    string    Instance node name.
  instance.groups.[N].nodes.[N].type
    string    Instance node type.
    Value:
    - **master**: primary node
    - **slave**: read replica
  instance.groups.[N].nodes.[N].status
    string    Instance node status.
  instance.groups.[N].nodes.[N].period
    string    Instance node subscription period.
  instance.groups.[N].nodes.[N].volume.type
    string    Storage type of the instance node.
    Value:
    - **SSD**: ultra-high I/O
    **ESSD**: extreme SSD
  instance.groups.[N].nodes.[N].volume.size
    string    Storage space of the instance node.
  instance.groups.[N].nodes.[N].volume.used
    string    Used storage space of the instance node.
  instance.groups.[N].nodes.[N].volume.iops
    integer    Storage IOPS of the instance node.
  instance.groups.[N].nodes.[N].cpu
    string    vCPUs of the instance node.
  instance.groups.[N].nodes.[N].mem
    string    Memory size (GB) of the instance node.
  instance.groups.[N].nodes.[N].datastore.id
    string    Engine ID.
  instance.groups.[N].nodes.[N].datastore.type
    string    Engine type. Only **click-house** is supported.
  instance.groups.[N].nodes.[N].datastore.version
    string    Engine version.
  instance.groups.[N].nodes.[N].priority
    integer    Node priority.
  instance.groups.[N].nodes.[N].frozen_flag
    integer    Frozen flag.
    Value:
    - **0**: unfrozen
    - **1**: frozen
  instance.groups.[N].nodes.[N].db_port
    integer    Database port. Value range: 0–65535.
  instance.groups.[N].nodes.[N].pay_model
    string    Payment method.
    Value:
    - **0**: pay-per-use
    - **1**: yearly/monthly
  instance.groups.[N].nodes.[N].order_id
    string    Yearly/Monthly order ID.
  instance.groups.[N].nodes.[N].traffic_ip
    string    Data IP address of the node.
  instance.groups.[N].nodes.[N].traffic_ipv6
    string    Data IPv6 address of the node.
  instance.groups.[N].nodes.[N].traffic_vip
    string    Data virtual IP address of the node.
  instance.groups.[N].nodes.[N].traffic_vipv6
    string    Data virtual IPv6 address of the node.
  instance.groups.[N].nodes.[N].az_code
    string    AZ.
  instance.groups.[N].nodes.[N].az_description
    string    AZ description.
  instance.groups.[N].nodes.[N].az_type
    string    AZ type.
  instance.groups.[N].nodes.[N].region
    string    Region where the node is located.
  instance.groups.[N].nodes.[N].create_at
    integer    Time when a node was created.
  instance.groups.[N].nodes.[N].update_at
    integer    Time when a node was updated.
  instance.groups.[N].nodes.[N].flavor_id
    string    Node specification ID.
  instance.groups.[N].nodes.[N].flavor_ref
    string    Node specification code.
  instance.groups.[N].nodes.[N].iass_flavor_ref
    string    IaaS specification code.
  instance.groups.[N].nodes.[N].max_connections
    string    Maximum number of public network connections.
  instance.groups.[N].nodes.[N].vpc_id
    string    VPC ID.
  instance.groups.[N].nodes.[N].subnet_id
    string    Subnet ID.
  instance.groups.[N].nodes.[N].need_restart
    boolean    Whether a reboot is required for parameter updates.
  instance.groups.[N].nodes.[N].sg_id
    string    Security group.
  instance.ops_window.period
    string    Time window period.
  instance.ops_window.start_time
    string    Start time of the time window.
  instance.ops_window.end_time
    string    End time of the time window.
  instance.tags_info.tags.[N].key
    string    Tag key.
  instance.tags_info.tags.[N].value
    string    Tag value.
  instance.tags_info.sys_tags.[N].key
    string    Tag key.
  instance.tags_info.sys_tags.[N].value
    string    Tag value.
  instance.time_zone
    string    Time zone.
  instance.backup_used_space
    string    Used backup space.
  instance.az_mode
    string    AZ type.
    Value:
    - **single**: single AZ
    - **double**: multiple AZs
  instance.master_az_code
    string    Primary AZ.
  instance.enterprise_project_id
    string    Enterprise project ID.
  instance.port_info.tep_port
    integer    TEP port. Value range: 0–65535.
  instance.port_info.http_port
    integer    HTTP port. Value range: 0–65535.
  instance.port_info.mysql_port
    integer    MySQL port. Value range: 0–65535.
  instance.port_info.https_port
    integer    HTTPS port. Value range: 0–65535.
  instance.port_info.tep_secure_port
    integer    TEP security port. Value range: 0–65535.
  instance.volume_code
    string    Volume specification code.
  instance.support_data_replication
    boolean    Whether replicas are supported.
  instance.new_version_available
    boolean    Whether there is a new DB version available.
  instance.ssl_option
    boolean    Whether SSL is enabled.
  instance.dedicated_resource_id
    string    ID of a dedicated resource pool.
  instance.pay_model
    string    Payment method.
    Value:
    - **0**: pay-per-use
    - **1**: yearly/monthly
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "instance": {
    "actions": [],
    "az_mode": "single",
    "backup_used_space": null,
    "bak_expected_start_time": null,
    "bak_keep_day": null,
    "bak_period": null,
    "can_enable_public_access": false,
    "cluster_mode": "Single",
    "create_at": 1714099209183,
    "create_fail_error_code": "",
    "current_backup_node_id": null,
    "datastore_type": "click-house",
    "datastore_version": "1.23.3.24",
    "datastore_version_id": "6a9e233f-e7da-3e81-b12f-7a41a8689250",
    "db_port": "3306",
    "db_user": null,
    "dedicated_resource_id": null,
    "delete_at": null,
    "enterprise_project_id": null,
    "frozen_time": null,
    "groups": [
      {
        "group_type_name": "clickhouse",
        "id": "f3f95d4a837f42ee921760f3c7a0e730gr16",
        "name": "htap-1fb3_shard01",
        "nodes": [
          {
            "az_code": "cn-southwest-244b",
            "az_description": "AZ 2.",
            "az_type": "Center",
            "cpu": "4",
            "create_at": 1714099209183,
            "datastore": {
              "id": "6a9e233f-e7da-3e81-b12f-7a41a8689250",
              "type": "click-house",
              "version": "1.23.3.24"
            },
            "db_port": 3306,
            "flavor_id": "b44cfde6-d250-313c-8d7a-cd216f071658",
            "flavor_ref": "gaussdb.ch.xlarge.x86.4",
            "frozen_flag": 0,
            "iass_flavor_ref": "c3.xlarge.4",
            "id": "8f23427bf3764627bca1ee40e2364abfno16",
            "max_connections": "0",
            "mem": "16",
            "name": "htap-1fb3_shard01_node01",
            "need_restart": false,
            "order_id": "",
            "pay_model": "0",
            "period": "null",
            "priority": 1,
            "region": "cn-southwest-244",
            "sg_id": "",
            "status": "normal",
            "subnet_id": "072e022f-13aa-4c8f-8d64-492cfd123305",
            "traffic_ip": "192.168.0.55",
            "traffic_ipv6": "",
            "traffic_vip": "",
            "traffic_vipv6": "",
            "type": "master",
            "update_at": 1714099209183,
            "volume": {
              "size": "50000000000",
              "type": "SSD"
            },
            "vpc_id": "134c4042-1a1f-4cb8-8258-219a2f6c0d4d"
          }
        ]
      }
    ],
    "id": "f8d286fa7db44f51aed30ed7eb6da007in16",
    "is_frozen": 0,
    "master_az_code": null,
    "name": "htap-1fb3",
    "new_version_available": false,
    "ops_window": {
      "end_time": "22:00",
      "period": null,
      "start_time": "18:00"
    },
    "param_group": {
      "id": "1661d4eddd4444dd8447992e74fa3b3epr16",
      "name": "Default-clickhouse"
    },
    "pay_model": null,
    "port_info": {
      "http_port": 8123,
      "https_port": 8443,
      "mysql_port": 3306,
      "tep_port": 9000,
      "tep_secure_port": 9440
    },
    "project_id": "23a50154cf494ec9ad6883979a12db0a",
    "public_ip": "",
    "ssl_option": true,
    "status": "normal",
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
    "update_at": 1714099209781,
    "volume_code": "gaussdb.ch.evs.ultrahighio"
  }
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DBS.280292",
  "error_msg": "Invalid database username."
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "DBS.280292",
  "error_msg": "Invalid database username."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
