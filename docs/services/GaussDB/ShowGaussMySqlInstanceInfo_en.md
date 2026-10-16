# ShowGaussMySqlInstanceInfo

This API is used to query instance details.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language.
  --instance_id
    required    string    path    Instance ID.
```

## Examples

```bash
hcloud GaussDB ShowGaussMySqlInstanceInfo --cli-profile=profileName --project_id=value --instance_id=value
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
  instance.status
    string    Instance status.
    
    Value:
    - **BUILD**: The instance is being created.
    - **ACTIVE**: The instance is running properly.
    - **FAILED**: The instance failed to be created.
    - **FROZEN**: The instance is frozen.
    - **MODIFYING**: The instance is being scaled up.
    - **REBOOTING**: The instance is being rebooted.
    - **RESTORING**: The instance is being restored.
    - **SWITCHOVER**: The instance is being switched over.
    - **MIGRATING**: The instance is being migrated.
    - **BACKING UP**: The instance is being backed up.
    - **MODIFYING DATABASE PORT**: The database port is being changed.
    - **STORAGE FULL**: The instance storage is full.
  instance.port
    string    Database port number.
  instance.alias
    string    Instance remarks.
  instance.type
    string    Instance type. The value is **Cluster**.
  instance.charge_info.charge_mode
    string    Billing mode.
  instance.charge_info.order_id
    string    Order ID.
  instance.node_count
    integer    The number of nodes.
  instance.datastore.type
    string    DB engine. Currently, only gaussdb-mysql is supported.
  instance.datastore.version
    string    Compatible open-source DB version. A three-number open-source version is returned.
  instance.datastore.kernel_version
    string    Database kernel version.
  instance.backup_used_space
    number    Used backup space in GB.
  instance.created
    string    Creation time. The format is yyyy-mm-ddThh:mm:ssZ.
    
    **T** is the separator between the calendar and the hourly notation of time. **Z** indicates the time zone offset. For example, if the time zone offset is one hour, "+0100" is displayed.
    
    The value is empty unless the instance creation is complete.
  instance.updated
    string    Update time. The format is the same as that of the **created** field. The value is empty unless the instance creation is complete.
  instance.private_write_ips.[N]
    array<string>    Private IP address for write of the instance.
  instance.private_dns_names.[N]
    array<string>    Private domain names of a DB instance. After a DB instance is created, you need to manually apply for a private domain name, or the private domain name is left blank.
  instance.public_ips
    string    Public IP addresses of instances.
  instance.db_user_name
    string    Default username.
  instance.vpc_id
    string    VPC ID.
  instance.subnet_id
    string    Network ID of the subnet.
  instance.security_group_id
    string    Security group ID.
  instance.configuration_id
    string    ID of the parameter template used for creating a DB instance or ID of the latest parameter template that is applied to a DB instance.
  instance.backup_strategy.start_time
    string    Automated backup start time. The automated backup will be triggered within one hour after the time specified by this parameter. 
    
    The value cannot be empty. It must be a valid value in the "hh:mm-HH:MM" format. The current time is in the UTC format. 
    
    The **HH** value must be 1 greater than the **hh** value. 
    The values of **mm** and **MM** must be the same and must be set to **00**.
  instance.backup_strategy.keep_days
    string    Automated backup retention days. Range: 1–732
  instance.nodes.[N].id
    string    Instance ID.
  instance.nodes.[N].name
    string    Node name.
  instance.nodes.[N].type
    string    Node type. The value can be **master** or **slave**.
  instance.nodes.[N].status
    string    Node status.
  instance.nodes.[N].port
    integer    Database port number.
  instance.nodes.[N].private_read_ips.[N]
    array<string>    Private address of a node for read.
  instance.nodes.[N].volume.type
    string    Disk type.
  instance.nodes.[N].volume.used
    string    Used disk size in GB.
  instance.nodes.[N].volume.size
    integer    Storage space you purchased for a yearly/monthly DB instance, in GB.
  instance.nodes.[N].az_code
    string    AZ.
  instance.nodes.[N].region_code
    string    Region where the instance is deployed.
  instance.nodes.[N].created
    string    Creation time. The format is yyyy-mm-ddThh:mm:ssZ.
    
    **T** is the separator between the calendar and the hourly notation of time. **Z** indicates the time zone offset. For example, if the time zone offset is one hour, "+0100" is displayed. The value is empty unless the instance creation is complete.
  instance.nodes.[N].updated
    string    Update time. The format is the same as that of the **created** field. The value is empty unless the instance creation is complete.
  instance.nodes.[N].flavor_id
    string    Specification ID.
  instance.nodes.[N].flavor_ref
    string    Specification code.
  instance.nodes.[N].max_connections
    string    Maximum number of connections allowed.
  instance.nodes.[N].vcpus
    string    Number of vCPUs.
  instance.nodes.[N].ram
    string    Memory size in GB.
  instance.nodes.[N].need_restart
    boolean    Whether to reboot the DB instance for the modifications to take effect.
  instance.nodes.[N].priority
    integer    Failover priority.
  instance.enterprise_project_id
    string    Enterprise project ID.
  instance.time_zone
    string    Time zone.
  instance.az_mode
    string    AZ type. The value can be **single** or **multi**.
  instance.master_az_code
    string    Primary AZ.
  instance.maintenance_window
    string    Maintenance window in the UTC format.
  instance.tags.[N].key
    string    Tag key. It can contain up to 36 Unicode characters. 
    The value cannot be an empty string, a space, or left blank. 
    Character set: A-Z, a-z, 0-9, hyphens (-), underscores (_), and Unicode characters (\u4E00-\u9FFF).
  instance.tags.[N].value
    string    Tag value. It can contain up to 43 Unicode characters. 
    It can be an empty string. 
    Character set: A-Z, a-z, 0-9, periods (.), hyphens (-), underscores (_), and Unicode characters (\u4E00-\u9FFF).
  instance.dedicated_resource_id
    string    Dedicated resource pool ID. This parameter is returned only when the DB instance belongs to a dedicated resource pool.
  instance.proxies.[N].pool_id
    string    Proxy instance ID.
  instance.proxies.[N].name
    string    Proxy instance name.
  instance.proxies.[N].address
    string    Proxy read/write splitting address.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "instance": {
    "alias": "",
    "az_mode": "single",
    "backup_strategy": {
      "keep_days": 7,
      "start_time": "19:00-20:00"
    },
    "backup_used_space": 0.24,
    "charge_info": {
      "charge_mode": "postPaid",
      "order_id": ""
    },
    "configuration_id": "53570e0de54e40c5a15f331aa5sd2176pr07",
    "created": "2022-07-14T16:26:58+0800",
    "datastore": {
      "kernel_version": "2.0.29.1",
      "type": "gaussdb-mysql",
      "version": "8.0.22"
    },
    "db_user_name": "root",
    "dedicated_resource_id": "",
    "enterprise_project_id": 0,
    "id": "d738399de028480fabb2b8120d4e01a4in07",
    "maintenance_window": "18:00-22:00",
    "master_az_code": "az1",
    "name": "gaussdb-mysql-instance01",
    "node_count": 2,
    "nodes": [
      {
        "az_code": "az1xahz",
        "created": "2022-07-14T16:26:58+0800",
        "flavor_id": "3169caaf-6c2f-41d5-aadd-c8fc3d83597e",
        "flavor_ref": "gaussdb.mysql.xlarge.arm.2.ha",
        "id": "799a0f2fa49a4151bf9f7063c1fbba36no07",
        "max_connections": 1500,
        "name": "gauss-d616-lb07_node01",
        "need_restart": false,
        "port": 3306,
        "priority": 1,
        "private_read_ips": [
          "192.168.0.163"
        ],
        "ram": 4,
        "region_code": "cn-xianhz-1",
        "status": "ACTIVE",
        "type": "master",
        "updated": "2022-07-18T09:24:18+0800",
        "vcpus": 1,
        "volume": {
          "type": "POOL",
          "used": 0.07
        }
      },
      {
        "az_code": "az1xahz",
        "created": "2022-07-14T16:26:58+0800",
        "flavor_id": "3169caaf-6c2f-41d5-aadd-c8fc3d83597e",
        "flavor_ref": "gaussdb.mysql.xlarge.arm.2.ha",
        "id": "799a0f2fa49a4151bf9f7063c1fbba35no07",
        "max_connections": 1500,
        "name": "gauss-d616-lb07_node02",
        "need_restart": false,
        "port": 3306,
        "priority": 1,
        "private_read_ips": [
          "192.168.0.162"
        ],
        "ram": 4,
        "region_code": "cn-xianhz-1",
        "status": "ACTIVE",
        "type": "slave",
        "updated": "2022-07-18T09:36:18+0800",
        "vcpus": 1,
        "volume": {
          "type": "POOL",
          "used": 0.07
        }
      }
    ],
    "port": 3306,
    "private_dns_names": [
      "436aaafb689c4250a9a5bb33cb271e8cin07.internal.cn-xianhz-1.gaussdbformysql.myhuaweicloud.com"
    ],
    "private_write_ips": [
      "192.168.0.142"
    ],
    "project_id": "3cedfc54-b105-4652-a4e0-847b11576628",
    "proxies": [
      {
        "address": "192.168.10.76",
        "name": "proxy-name",
        "pool_id": "dab1cfc5150c4d1ca0e8c6596bfc0d8cpo01"
      }
    ],
    "public_ips": "10.154.219.187",
    "security_group_id": "fc577a1a-f202-424a-977f-24faec3fdd55",
    "status": "ACTIVE",
    "subnet_id": "c1cfa53c-65d3-431e-8552-326bf310c7ad",
    "tags": [],
    "time_zone": "UTC+08:00",
    "type": "Cluster",
    "updated": "2022-07-18T14:20:33+0800",
    "vpc_id": "3cedfc54-b105-4652-a4e0-847b11576b58"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
