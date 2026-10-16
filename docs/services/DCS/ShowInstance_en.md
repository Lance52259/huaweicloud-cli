# ShowInstance

This API is used to query the details about a specified DCS instance.

- Service: DCS (DCS)
- API Version: v2
- Request: `GET /v2/{{project_id}}/instances/{{instance_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
```

## Examples

```bash
hcloud DCS ShowInstance --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  vpc_name
    string    VPC name.
  charging_mode
    integer    Billing mode. Options: **0**: pay-per-use; **1**: yearly/monthly.
  vpc_id
    string    VPC ID
  user_name
    string    Username.
  created_at
    string    Time when the instance is created. Format: 2017-03-31T12:24:46.297Z
  description
    string    Instance description.
  security_group_id
    string    Security group ID.
  security_group_name
    string    Security group name.
  max_memory
    integer    Total memory size in MB.
  used_memory
    integer    Used memory size in MB.
  capacity
    integer    DCS instance cache capacity in GB.
  capacity_minor
    string    Cache capacity of a small-scale, single-node DCS instance.
  maintain_begin
    string    UTC Time when the maintenance time window starts. The format is HH:mm:ss.
  maintain_end
    string    UTC Time when the maintenance time window ends. The format is HH:mm:ss.
  engine
    string    DCS instance engine.
  no_password_access
    string    Whether the instance can be accessed without a password.
     - **true**: The instance can be accessed without a password.
     - **false**: The instance can be accessed only after password authentication.
  ip
    string    IP address for connecting to the DCS instance. For a cluster instance, multiple IP addresses are returned and separated by commas (,). For example, 192.168.0.1,192.168.0.2.
  instance_backup_policy.backup_policy_id
    string    Backup policy ID
  instance_backup_policy.created_at
    string    Creation time. Format: 2022-04-11t09:45:24.790z
  instance_backup_policy.updated_at
    string    Update time. Format: 2022-04-12t02:22:03.269z
  instance_backup_policy.policy.backup_type
    string    Backup type.
     - **auto**: automatic backup
     - **manual**: manual backup
  instance_backup_policy.policy.save_days
    integer    This parameter is mandatory when **backup_type** is set to **auto**.
     Retention period, in days. The value ranges from 1 to 7.
  instance_backup_policy.policy.periodical_backup_plan.timezone_offset
    string    Time zone in which backup is performed. Range: GMT –12:00 to GMT +12:00. If this parameter is left blank, the current time zone of the DCS-Server VM is used by default.
  instance_backup_policy.policy.periodical_backup_plan.backup_at.[N]
    array<integer>    Day in a week on which backup starts. The value ranges from **1** to **7**, where **1** indicates Monday, and **7** indicates Sunday.
  instance_backup_policy.policy.periodical_backup_plan.period_type
    string    Interval at which backup is performed, which supports only **weekly** currently.
  instance_backup_policy.policy.periodical_backup_plan.begin_at
    string    Time at which backup starts. **00:00-01:00** indicates that the backup starts at 00:00.
  instance_backup_policy.tenant_id
    string    Tenant ID
  az_codes.[N]
    array<string>    AZ where the instance is in. The AZ code is returned.
  available_zones.[N]
    array<string>    实例所在的可用区id。返回"可用区ID"
  access_user
    string    Username used for accessing a DCS instance with password authentication.
  instance_id
    string    Instance ID.
  port
    integer    Port of the DCS instance.
  user_id
    string    User ID.
  name
    string    Instance name.
  spec_code
    string    Product flavor.
  subnet_id
    string    Subnet ID.
  subnet_name
    string    Subnet name.
  subnet_cidr
    string    Subnet CIDR block.
  engine_version
    string    Cache version.
  order_id
    string    Order ID.
  status
    string    DCS instance status. For details, see [DCS Instance Statuses] (https://support.huaweicloud.com/en-us/api-dcs/dcs-api-0312047.html).
  domain_name
    string    Domain name of the instance.
  readonly_domain_name
    string    The read-only domain name of the instance. Only the active and standby instances have this field.
  enable_publicip
    boolean    Whether to enable public network access for the DCS Redis instance.
     - **true**: enable
     - **false**: disable
  publicip_id
    string    ID of the EIP bound to the DCS Redis instance.
     The value of this parameter is **null** if public access is disabled.
  publicip_address
    string    EIP bound to the DCS Redis instance.
     The value of this parameter is **null** if public access is disabled.
  enable_ssl
    boolean    Whether to enable SSL for public access to a DCS Redis instance.
     - **true**: enable
     - **false**: disable
  service_upgrade
    boolean    Whether the instance has an upgrade task.
     - **true**: yes
     - **false**: no
  service_task_id
    string    Upgrade task ID.
     - If the value of **service_upgrade** is set to **true**, the value of this parameter is the ID of the upgrade task.
     - If the value of **service_upgrade** is set to **false**, the value of this parameter is empty.
  enterprise_project_id
    string    Enterprise project ID.
  backend_addrs
    string    Backend address of a cluster instance.
  features.support_acl
    boolean    Whether ACL is supported
    - true
    - false
  features.support_transparent_client_ip
    boolean    Whether the instance supports client IP transparent transmission
    - true
    - false
  features.support_ssl
    boolean    Whether SSL is supported
    - true
    - false
  features.support_audit_log
    boolean    Whether SSL is supported audit log
    - true: 是
    - false: 否
  domain_name_info.support_public_resolve
    boolean    Whether to enable public domain name resolution.
    - true
    - false
  domain_name_info.is_latest_rules
    boolean    Whether the current domain name is up-to-date.
    - true
    - false
  domain_name_info.zone_name
    string    The regional suffix of the domain name.
  domain_name_info.history_domain_names.[N].domain_name
    string    Instance history domain name.
  domain_name_info.history_domain_names.[N].is_readonly
    boolean    Read only domain name
    - true：是
    - false：否
  transparent_client_ip_enable
    boolean    Whether to enable client IP transparent transmission.
  sub_status
    string    Real example state.
  tags.[N].key
    string    Tag key.
     - This field cannot be left blank.
     - The key value of a resource must be unique.
     - The tag key can contain a maximum of 36 characters.
     - The tag key must be unique and cannot be empty.
  tags.[N].value
    string    Tag value.
     - This parameter is mandatory when **action** is set to **create** and is optional when **action** is set to **delete**.
     - The tag value can contain a maximum of 43 characters.
  cpu_type
    string    Instance CPU type, usually x86_ 64 or aarch64
  enterprise_project_name
    string    Enterprise project name.
  update_at
    string    Update time, for example, 2022-07-06t09:32:16.502z
  product_type
    string    Version type: community version, enterprise version
  storage_type
    string    Storage type: memory storage
  launched_at
    string    Start time, for example, 2022-07-06t09:32:16.502z
  cache_mode
    string    Cache type: single machine type, active / standby type, active / standby read / write separation, proxy cluster type, native cluster type
  support_slow_log_flag
    string    Whether slow log is supported
  db_number
    integer    Number of databases
  replica_count
    integer    Number of copies
  sharding_count
    integer    Number of cluster instance slices
  bandwidth_info.begin_time
    integer    Start time of temporary capacity expansion
  bandwidth_info.end_time
    integer    End time of temporary capacity expansion
  bandwidth_info.current_time
    integer    current time
  bandwidth_info.bandwidth
    integer    Current bandwidth in GB
  bandwidth_info.next_expand_time
    integer    Next capacity expansion time
  bandwidth_info.expand_count
    integer    Number of extensions
  bandwidth_info.expand_effect_time
    integer    Temporary extension interval
  bandwidth_info.expand_interval_time
    integer    Interval between next capacity expansion
  bandwidth_info.max_expand_count
    integer    Maximum number of extensions
  bandwidth_info.task_running
    boolean    Whether the task is running
  bandwidth_info.assured_bandwidth
    integer    assured bandwidth
  bandwidth_info.max_bandwidth_for_node
    integer    single node max bandwidth
  cloud_service_type_code
    string    Cloud service type code.
  cloud_resource_type_code
    string    Cloud resource type code.
  inquery_spec_code
    string    Inquery spec code.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "access_user": null,
  "available_zones": [
    "d539378ec1314c85b76fefa3f7071458"
  ],
  "az_codes": [
    "cn-north-4a"
  ],
  "capacity": 64,
  "capacity_minor": null,
  "charging_mode": 0,
  "created_at": "2018-12-11T07:24:18.149Z",
  "description": null,
  "domain_name": "redis-979e9a6-dcs-125d.dcs.huaweicloud.com",
  "enable_publicip": false,
  "enable_ssl": false,
  "engine": "Redis",
  "engine_version": "3.0.7",
  "enterprise_project_id": "0",
  "enterprise_project_name": "default",
  "instance_backup_policy": null,
  "instance_id": "979e9a6b-e2f5-4b5d-8e98-fea495ea27a1",
  "ip": "192.168.1.48",
  "maintain_begin": "02:00:00",
  "maintain_end": "06:00:00",
  "max_memory": 65536,
  "name": "dcs-125d",
  "no_password_access": "true",
  "order_id": null,
  "port": 6379,
  "publicip_address": null,
  "publicip_id": null,
  "security_group_id": "ecefdad9-c8be-42aa-9d5d-9ab46a221240",
  "security_group_name": "sg--test-hanwang",
  "service_task_id": null,
  "service_upgrade": false,
  "spec_code": "dcs.cluster",
  "status": "RUNNING",
  "subnet_cidr": "192.168.1.0/24",
  "subnet_id": "9b32218f-6389-485a-912e-076fe9df6fa7",
  "subnet_name": "subnet-7e46",
  "used_memory": 33,
  "user_id": "9bfac09d9bcd4eb7bb1465a7bcff815b",
  "user_name": "r00209145",
  "vpc_id": "d1e8008d-8182-4c86-a142-1ae9349bdc64",
  "vpc_name": "vpc-807d"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
