# ShowDesktopPoolDetail

Query details about a specified desktop pool by ID.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/desktop-pools/{{pool_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --pool_id
    required    string    path    Specifies the desktop pool ID.
```

## Examples

```bash
hcloud Workspace ShowDesktopPoolDetail --cli-profile=profileName --project_id=value --pool_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Specifies the desktop pool ID.
  name
    string    Desktop pool name.
  type
    string    Desktop pool type. DYNAMIC: dynamic pool; STATIC: static pool.
  description
    string    Desktop pool description.
  created_time
    string    Specifies the creation time in UTC format, for example, 2022-05-11T11:45:42.000Z.
  charging_mode
    string    Specifies the billing mode. The value can be **0** (monthly) or **1** (pay-per-use).
  desktop_count
    integer    Total number of desktops in the desktop pool.
  desktop_used
    integer    Number of desktops bound to users in the desktop pool.
  availability_zone
    string    AZ.
  subnet_id
    string    Subnet ID (This parameter is deprecated. If there are multiple subnet IDs, only the first one is used.)
  subnet_ids.[N]
    array<string>    List of desktop pool subnet IDs.
  product.product_id
    string    Product ID.
  product.flavor_id
    string    Specifications ID.
  product.type
    string    Product type.
    
    - BASE: basic product package. OS is the only commercial software product in the package. Only this type of package can be used for private images.
  product.cpu
    string    CPU.
  product.memory
    string    Memory.
  product.descriptions
    string    Product description.
  product.charge_mode
    string    Billing type of the package. 1 indicates yearly/monthly billing, and 0 indicates pay-per-use billing.
  product.architecture
    string    Product architecture.
  product.is_gpu
    boolean    Whether the specifications are of the GPU type.
  product.package_type
    string    Package type.
    - **ultimate**: ultimate edition
    - **enterprise**: enterprise edition
    - **general**: general office edition
    - **workstation**: cloud workstation edition
    - **dedicated**: dedicated edition
    - **solver**: solver edition
    - **agile**: agile office edition
  product.system_disk_type
    string    System disk type.
  product.system_disk_size
    string    System disk size.
  product.contain_data_disk
    boolean    Whether data disks are included in the package billing. **off** indicates no.
  product.resource_type
    string    Resource type.
  product.cloud_service_type
    string    Cloud service type.
  product.volume_product_type
    string    Disk type.
  product.status
    string    The status can be **normal** (by default, on sale), **sellout** (sold out), and **abandon** (unavailable).
  image_id
    string    Image ID.
  image_name
    string    Image name.
  image_os_type
    string    Specifies the image OS type.
  image_os_version
    string    Specifies the image OS version.
  image_os_platform
    string    Image OS platform.
  image_product_code
    string    productCode (specCode) of an image.
  image_cloud_service_type
    string    Cloud service type of the image.
  image_resource_type
    string    Resource type of the image.
  root_volume.id
    string    Specifies the IDs of the disks to be operated in batches.
  root_volume.type
    string    Desktop data disk type, which must be the same as the disk type provided by the system.
    - SAS: High I/O;
    - SSD: Ultra-high I/O
  root_volume.size
    integer    Disk capacity in GB.
  root_volume.iops
    integer    Number of read/write operations performed by an EVS disk per second.
  root_volume.throughput
    integer    Amount of data read from and written to an EVS disk per second.
  root_volume.resource_spec_code
    string    Specifications.
  root_volume.kms_id
    string    KMS key ID.
  data_volumes.[N].id
    string    Specifies the IDs of the disks to be operated in batches.
  data_volumes.[N].type
    string    Desktop data disk type, which must be the same as the disk type provided by the system.
    - SAS: High I/O;
    - SSD: Ultra-high I/O
  data_volumes.[N].size
    integer    Disk capacity in GB.
  data_volumes.[N].iops
    integer    Number of read/write operations performed by an EVS disk per second.
  data_volumes.[N].throughput
    integer    Amount of data read from and written to an EVS disk per second.
  data_volumes.[N].resource_spec_code
    string    Specifications.
  data_volumes.[N].kms_id
    string    KMS key ID.
  security_groups.[N].id
    string    Security group ID.
  security_groups.[N].name
    string    Security group name.
  disconnected_retention_period
    integer    Number of minutes within which the binding relationship between a user and a desktop is retained when the dynamic pool desktop is disconnected. After the binding relationship times out, the user is automatically unbound.
  enable_autoscale
    boolean    Specifies whether to enable auto scaling for the desktop pool. The value **false** indicates that auto scaling is disabled, and the value **true** indicates that auto scaling is enabled.
  autoscale_policy.autoscale_type
    string    Auto scaling type. The options are as follows: ACCESS_CREATED: created during access; AUTO_CREATED: auto scaling.
  autoscale_policy.max_auto_created
    integer    Maximum number of desktops that can be automatically created.
  autoscale_policy.min_idle
    integer    Number of reserved idle desktops.
  autoscale_policy.once_auto_created
    integer    Number of desktops that can be automatically created at a time. (deprecated)
  autoscale_policy.min_retention
    integer    Minimum number of desktops.
  autoscale_policy.idle_retention_duration
    integer    Idle desktop reservation duration, in minutes.
  autoscale_policy.auto_isolation_enable
    boolean    Automatic fault isolation switch.
  autoscale_policy.auto_isolation_max_num
    integer    Maximum number of desktops that can be automatically isolated. The default value is **1000**.
  user_reset_policy.enable
    boolean    Switch.
  user_reset_policy.reset_count_per_day
    integer    Number of automatic retries per day. The number of resets is updated at 00:00 every day.
  status
    string    Desktop pool status.
    - STEADY: Steady
    - TEMPORARY: Temporary
    - EXIST_FROZEN: Frozen desktops exist.
    - UNKNOWN: Unknown status
  enterprise_project_id
    string    Enterprise project ID.
  in_maintenance_mode
    boolean    Whether a desktop pool is in administrator maintenance mode.
  desktop_name_policy_id
    string    Policy ID, which is used to specify the desktop name generation policy.
  tags.[N].key
    string    Key of a tag, which cannot be empty and can contain a maximum of 128 Unicode characters. A key can contain letters, digits, spaces, and special characters (_.:=+-@), but cannot start or end with a space or start with **_sys_**.
  tags.[N].value
    string    Value of a tag, which can contain a maximum of 43 Unicode characters. A value can contain letters, digits, spaces, and special characters (_.:=+-@), but cannot start or end with a space.
  ou_name
    string    OU name.
  vpc_id
    string    VPC ID.
  isolation_num
    integer    Number of desktops that cannot be connected. It is used to query desktop pool details.
  domain
    string    Domain assigned to the desktop pool.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "autoscale_policy": {
    "autoscale_type": "AUTO_CREATED",
    "max_auto_created": 1,
    "min_idle": 10,
    "once_auto_created": 1
  },
  "availability_zone": "cn-north-7c",
  "charging_mode": "1",
  "created_time": "2025-05-22T09:48:47Z",
  "data_volumes": [
    {
      "id": "305d3c76-199f-4407-8d82-2a42d970595e",
      "size": 10,
      "type": "SAS"
    },
    {
      "id": "9969022b-557d-4c1e-b22f-e7736ebe30af",
      "size": 10,
      "type": "SAS"
    }
  ],
  "description": "",
  "desktop_count": 10,
  "desktop_name_policy_id": "TEST",
  "desktop_used": 5,
  "disconnected_retention_period": 0,
  "enable_autoscale": true,
  "enterprise_project_id": "0",
  "id": "1ad74b36-0de7-45fe-aed3-6cb047d69e99",
  "image_id": "cc3bbc0b-9441-461b-b80b-48c52f3aed08",
  "image_name": "WKS_WIN1064_UserImage",
  "image_os_platform": "Windows",
  "image_os_type": "Windows",
  "image_os_version": "Windows 10 64bit",
  "in_maintenance_mode": false,
  "name": "yay-test",
  "ou_name": "string",
  "product": {
    "architecture": "x86",
    "charge_mode": "1",
    "cloud_service_type": "hws.service.type.vdi",
    "contain_data_disk": false,
    "cpu": "2",
    "descriptions": "Ultimate | 2 vCPUs | 4 GB memory",
    "flavor_id": "c7.large.2",
    "memory": "4096",
    "package_type": "ultimate",
    "product_id": "workspace.x86.ultimate.large2",
    "resource_type": "hws.resource.type.workspace.desktop",
    "status": "normal",
    "system_disk_size": "140",
    "system_disk_type": "SAS",
    "type": "BASE",
    "volume_product_type": "workspace"
  },
  "root_volume": {
    "id": "651d3724-fa85-420a-ab5f-ff531629747f",
    "size": 80,
    "type": "SAS"
  },
  "security_groups": [],
  "status": "STEADY",
  "subnet_id": "7bf986f4-5ccf-87ko-93a4-1b1089ed53c3",
  "subnet_ids": [
    "7bf986f4-5ccf-87ko-93a4-1b1089ed53c3",
    "1dfda99e-115b-973f-af0c-e1ae9b82106f"
  ],
  "tags": [
    {
      "key": "string",
      "value": "string"
    }
  ],
  "type": "STATIC",
  "vpc_id": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
