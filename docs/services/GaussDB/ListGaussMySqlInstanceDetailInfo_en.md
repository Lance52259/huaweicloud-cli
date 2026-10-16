# ListGaussMySqlInstanceDetailInfo

This API is used to query details of instances in batches.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/details`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language. The default language is English.
  --instance_ids
    required    string    query    Instance ID. A maximum of 20 instance IDs can be entered at a time. Separate them with commas (,).
```

## Examples

```bash
hcloud GaussDB ListGaussMySqlInstanceDetailInfo --cli-profile=profileName --project_id=value --instance_ids=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  instances.[N].id
    string    Instance ID.
  instances.[N].name
    string    Instance name.
  instances.[N].project_id
    string    Project ID of a tenant in a region.
  instances.[N].status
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
  instances.[N].port
    string    Database port number.
  instances.[N].alias
    string    Instance remarks.
  instances.[N].type
    string    Instance type. The value is **Cluster**.
  instances.[N].charge_info.charge_mode
    string    Billing mode.
  instances.[N].charge_info.order_id
    string    Order ID.
  instances.[N].node_count
    integer    The number of nodes.
  instances.[N].datastore.type
    string    DB engine. Currently, only gaussdb-mysql is supported.
  instances.[N].datastore.version
    string    Compatible open-source DB version. A three-number open-source version is returned.
  instances.[N].datastore.kernel_version
    string    Database kernel version.
  instances.[N].backup_used_space
    number    Used backup space in GB.
  instances.[N].created
    string    Creation time. The format is yyyy-mm-ddThh:mm:ssZ.
    
    **T** is the separator between the calendar and the hourly notation of time. **Z** indicates the time zone offset. For example, if the time zone offset is one hour, "+0100" is displayed.
    
    The value is empty unless the instance creation is complete.
  instances.[N].updated
    string    Update time. The format is the same as that of the **created** field. The value is empty unless the instance creation is complete.
  instances.[N].private_write_ips.[N]
    array<string>    Private IP address for write of the instance.
  instances.[N].private_dns_names.[N]
    array<string>    Private domain names of a DB instance. After a DB instance is created, you need to manually apply for a private domain name, or the private domain name is left blank.
  instances.[N].public_ips
    string    Public IP addresses of instances.
  instances.[N].db_user_name
    string    Default username.
  instances.[N].vpc_id
    string    VPC ID.
  instances.[N].subnet_id
    string    Network ID of the subnet.
  instances.[N].security_group_id
    string    Security group ID.
  instances.[N].configuration_id
    string    ID of the parameter template used for creating a DB instance or ID of the latest parameter template that is applied to a DB instance.
  instances.[N].backup_strategy.start_time
    string    Automated backup start time. The automated backup will be triggered within one hour after the time specified by this parameter. 
    
    The value cannot be empty. It must be a valid value in the "hh:mm-HH:MM" format. The current time is in the UTC format. 
    
    The **HH** value must be 1 greater than the **hh** value. 
    The values of **mm** and **MM** must be the same and must be set to **00**.
  instances.[N].backup_strategy.keep_days
    string    Automated backup retention days. Range: 1–732
  instances.[N].nodes.[N].id
    string    Instance ID.
  instances.[N].nodes.[N].name
    string    Node name.
  instances.[N].nodes.[N].type
    string    Node type. The value can be **master** or **slave**.
  instances.[N].nodes.[N].status
    string    Node status.
  instances.[N].nodes.[N].port
    integer    Database port number.
  instances.[N].nodes.[N].private_read_ips.[N]
    array<string>    Private address of a node for read.
  instances.[N].nodes.[N].volume.type
    string    Disk type.
  instances.[N].nodes.[N].volume.used
    string    Used disk size in GB.
  instances.[N].nodes.[N].volume.size
    integer    Storage space you purchased for a yearly/monthly DB instance, in GB.
  instances.[N].nodes.[N].az_code
    string    AZ.
  instances.[N].nodes.[N].region_code
    string    Region where the instance is deployed.
  instances.[N].nodes.[N].created
    string    Creation time. The format is yyyy-mm-ddThh:mm:ssZ.
    
    **T** is the separator between the calendar and the hourly notation of time. **Z** indicates the time zone offset. For example, if the time zone offset is one hour, "+0100" is displayed. The value is empty unless the instance creation is complete.
  instances.[N].nodes.[N].updated
    string    Update time. The format is the same as that of the **created** field. The value is empty unless the instance creation is complete.
  instances.[N].nodes.[N].flavor_id
    string    Specification ID.
  instances.[N].nodes.[N].flavor_ref
    string    Specification code.
  instances.[N].nodes.[N].max_connections
    string    Maximum number of connections allowed.
  instances.[N].nodes.[N].vcpus
    string    Number of vCPUs.
  instances.[N].nodes.[N].ram
    string    Memory size in GB.
  instances.[N].nodes.[N].need_restart
    boolean    Whether to reboot the DB instance for the modifications to take effect.
  instances.[N].nodes.[N].priority
    integer    Failover priority.
  instances.[N].enterprise_project_id
    string    Enterprise project ID.
  instances.[N].time_zone
    string    Time zone.
  instances.[N].az_mode
    string    AZ type. The value can be **single** or **multi**.
  instances.[N].master_az_code
    string    Primary AZ.
  instances.[N].maintenance_window
    string    Maintenance window in the UTC format.
  instances.[N].tags.[N].key
    string    Tag key. It can contain up to 36 Unicode characters. 
    The value cannot be an empty string, a space, or left blank. 
    Character set: A-Z, a-z, 0-9, hyphens (-), underscores (_), and Unicode characters (\u4E00-\u9FFF).
  instances.[N].tags.[N].value
    string    Tag value. It can contain up to 43 Unicode characters. 
    It can be an empty string. 
    Character set: A-Z, a-z, 0-9, periods (.), hyphens (-), underscores (_), and Unicode characters (\u4E00-\u9FFF).
  instances.[N].dedicated_resource_id
    string    Dedicated resource pool ID. This parameter is returned only when the DB instance belongs to a dedicated resource pool.
  instances.[N].proxies.[N].pool_id
    string    Proxy instance ID.
  instances.[N].proxies.[N].name
    string    Proxy instance name.
  instances.[N].proxies.[N].address
    string    Proxy read/write splitting address.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "instances": [
    {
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
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
