# ListDesktopPools

Query desktop pools.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/desktop-pools`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --enterprise_project_id
    optional    string    query    Enterprise project ID.
  --in_maintenance_mode
    optional    boolean    query    Filters by maintenance status.
  --limit
    optional    integer    query    Pagination query. The value ranges from 0 to 1000 and defaults to **1000**.
  --name
    optional    string    query    Desktop pool name.
  --offset
    optional    integer    query    Where the pagination query starts. The value starts from **0**.
  --type
    optional    string    query    Desktop pool type. The options are **DYNAMIC** (dynamic pool) and **STATIC** (static pool).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace ListDesktopPools --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace ListDesktopPools --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "in_maintenance_mode": true,
    "limit": 1,
    "name": "value",
    "offset": 1,
    "type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace ListDesktopPools --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_count
    integer    Total number.
  desktop_pools.[N].id
    string    Specifies the desktop pool ID.
  desktop_pools.[N].name
    string    Desktop pool name.
  desktop_pools.[N].type
    string    Desktop pool type. DYNAMIC: dynamic pool; STATIC: static pool.
  desktop_pools.[N].description
    string    Desktop pool description.
  desktop_pools.[N].created_time
    string    Specifies the creation time in UTC format, for example, 2022-05-11T11:45:42.000Z.
  desktop_pools.[N].charging_mode
    string    Specifies the billing mode. The value can be **0** (monthly) or **1** (pay-per-use).
  desktop_pools.[N].desktop_count
    integer    Total number of desktops in the desktop pool.
  desktop_pools.[N].desktop_used
    integer    Number of desktops bound to users in the desktop pool.
  desktop_pools.[N].availability_zone
    string    AZ.
  desktop_pools.[N].subnet_id
    string    Subnet ID (This parameter is deprecated. If there are multiple subnet IDs, only the first one is used.)
  desktop_pools.[N].subnet_ids.[N]
    array<string>    List of desktop pool subnet IDs.
  desktop_pools.[N].product.product_id
    string    Product ID.
  desktop_pools.[N].product.flavor_id
    string    Specifications ID.
  desktop_pools.[N].product.type
    string    Product type.
    
    - BASE: basic product package. OS is the only commercial software product in the package. Only this type of package can be used for private images.
  desktop_pools.[N].product.cpu
    string    CPU.
  desktop_pools.[N].product.memory
    string    Memory.
  desktop_pools.[N].product.descriptions
    string    Product description.
  desktop_pools.[N].product.charge_mode
    string    Billing type of the package. 1 indicates yearly/monthly billing, and 0 indicates pay-per-use billing.
  desktop_pools.[N].product.architecture
    string    Product architecture.
  desktop_pools.[N].product.is_gpu
    boolean    Whether the specifications are of the GPU type.
  desktop_pools.[N].product.package_type
    string    Package type.
    - **ultimate**: ultimate edition
    - **enterprise**: enterprise edition
    - **general**: general office edition
    - **workstation**: cloud workstation edition
    - **dedicated**: dedicated edition
    - **solver**: solver edition
    - **agile**: agile office edition
  desktop_pools.[N].product.system_disk_type
    string    System disk type.
  desktop_pools.[N].product.system_disk_size
    string    System disk size.
  desktop_pools.[N].product.contain_data_disk
    boolean    Whether data disks are included in the package billing. **off** indicates no.
  desktop_pools.[N].product.resource_type
    string    Resource type.
  desktop_pools.[N].product.cloud_service_type
    string    Cloud service type.
  desktop_pools.[N].product.volume_product_type
    string    Disk type.
  desktop_pools.[N].product.status
    string    The status can be **normal** (by default, on sale), **sellout** (sold out), and **abandon** (unavailable).
  desktop_pools.[N].image_id
    string    Image ID.
  desktop_pools.[N].image_name
    string    Image name.
  desktop_pools.[N].image_os_type
    string    Specifies the image OS type.
  desktop_pools.[N].image_os_version
    string    Specifies the image OS version.
  desktop_pools.[N].image_os_platform
    string    Image OS platform.
  desktop_pools.[N].image_product_code
    string    productCode (specCode) of an image.
  desktop_pools.[N].image_cloud_service_type
    string    Cloud service type of the image.
  desktop_pools.[N].image_resource_type
    string    Resource type of the image.
  desktop_pools.[N].root_volume.id
    string    Specifies the IDs of the disks to be operated in batches.
  desktop_pools.[N].root_volume.type
    string    Desktop data disk type, which must be the same as the disk type provided by the system.
    - SAS: High I/O;
    - SSD: Ultra-high I/O
  desktop_pools.[N].root_volume.size
    integer    Disk capacity in GB.
  desktop_pools.[N].root_volume.iops
    integer    Number of read/write operations performed by an EVS disk per second.
  desktop_pools.[N].root_volume.throughput
    integer    Amount of data read from and written to an EVS disk per second.
  desktop_pools.[N].root_volume.resource_spec_code
    string    Specifications.
  desktop_pools.[N].root_volume.kms_id
    string    KMS key ID.
  desktop_pools.[N].data_volumes.[N].id
    string    Specifies the IDs of the disks to be operated in batches.
  desktop_pools.[N].data_volumes.[N].type
    string    Desktop data disk type, which must be the same as the disk type provided by the system.
    - SAS: High I/O;
    - SSD: Ultra-high I/O
  desktop_pools.[N].data_volumes.[N].size
    integer    Disk capacity in GB.
  desktop_pools.[N].data_volumes.[N].iops
    integer    Number of read/write operations performed by an EVS disk per second.
  desktop_pools.[N].data_volumes.[N].throughput
    integer    Amount of data read from and written to an EVS disk per second.
  desktop_pools.[N].data_volumes.[N].resource_spec_code
    string    Specifications.
  desktop_pools.[N].data_volumes.[N].kms_id
    string    KMS key ID.
  desktop_pools.[N].security_groups.[N].id
    string    Security group ID.
  desktop_pools.[N].security_groups.[N].name
    string    Security group name.
  desktop_pools.[N].disconnected_retention_period
    integer    Number of minutes within which the binding relationship between a user and a desktop is retained when the dynamic pool desktop is disconnected. After the binding relationship times out, the user is automatically unbound.
  desktop_pools.[N].enable_autoscale
    boolean    Specifies whether to enable auto scaling for the desktop pool. The value **false** indicates that auto scaling is disabled, and the value **true** indicates that auto scaling is enabled.
  desktop_pools.[N].autoscale_policy.autoscale_type
    string    Auto scaling type. The options are as follows: ACCESS_CREATED: created during access; AUTO_CREATED: auto scaling.
  desktop_pools.[N].autoscale_policy.max_auto_created
    integer    Maximum number of desktops that can be automatically created.
  desktop_pools.[N].autoscale_policy.min_idle
    integer    Number of reserved idle desktops.
  desktop_pools.[N].autoscale_policy.once_auto_created
    integer    Number of desktops that can be automatically created at a time. (deprecated)
  desktop_pools.[N].autoscale_policy.min_retention
    integer    Minimum number of desktops.
  desktop_pools.[N].autoscale_policy.idle_retention_duration
    integer    Idle desktop reservation duration, in minutes.
  desktop_pools.[N].autoscale_policy.auto_isolation_enable
    boolean    Automatic fault isolation switch.
  desktop_pools.[N].autoscale_policy.auto_isolation_max_num
    integer    Maximum number of desktops that can be automatically isolated. The default value is **1000**.
  desktop_pools.[N].user_reset_policy.enable
    boolean    Switch.
  desktop_pools.[N].user_reset_policy.reset_count_per_day
    integer    Number of automatic retries per day. The number of resets is updated at 00:00 every day.
  desktop_pools.[N].status
    string    Desktop pool status.
    - STEADY: Steady
    - TEMPORARY: Temporary
    - EXIST_FROZEN: Frozen desktops exist.
    - UNKNOWN: Unknown status
  desktop_pools.[N].enterprise_project_id
    string    Enterprise project ID.
  desktop_pools.[N].in_maintenance_mode
    boolean    Whether a desktop pool is in administrator maintenance mode.
  desktop_pools.[N].desktop_name_policy_id
    string    Policy ID, which is used to specify the desktop name generation policy.
  desktop_pools.[N].tags.[N].key
    string    Key of a tag, which cannot be empty and can contain a maximum of 128 Unicode characters. A key can contain letters, digits, spaces, and special characters (_.:=+-@), but cannot start or end with a space or start with **_sys_**.
  desktop_pools.[N].tags.[N].value
    string    Value of a tag, which can contain a maximum of 43 Unicode characters. A value can contain letters, digits, spaces, and special characters (_.:=+-@), but cannot start or end with a space.
  desktop_pools.[N].ou_name
    string    OU name.
  desktop_pools.[N].vpc_id
    string    VPC ID.
  desktop_pools.[N].isolation_num
    integer    Number of desktops that cannot be connected. It is used to query desktop pool details.
  desktop_pools.[N].domain
    string    Domain assigned to the desktop pool.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "desktop_pools": [
    {
      "availability_zone": "cn-north-4a",
      "charging_mode": "1",
      "created_time": "2023-01-04T07:10:56.696Z",
      "data_volumes": [
        {
          "id": "1ac3c662-1c97-4309-abbf-cca3db9f05e2",
          "size": 10,
          "type": "SAS"
        }
      ],
      "description": "",
      "desktop_count": 1,
      "desktop_used": 0,
      "id": "ca689892-25f2-4c68-88cb-56be3565f3f5",
      "image_id": "97575518-50c9-45f1-85a1-884c6efeaec2",
      "image_name": "WKS_WIN1064_UserImage",
      "image_os_platform": "Windows",
      "image_os_type": "Windows",
      "image_os_version": "Windows 10 64bit",
      "name": "POOL1",
      "ou_name": "",
      "product": {
        "architecture": "x86",
        "charge_mode": "1",
        "cloud_service_type": "hws.service.type.vdi",
        "contain_data_disk": false,
        "cpu": "2",
        "descriptions": "Ultimate | 2 vCPUs | 4 GB memory",
        "flavor_id": "s6.large.2",
        "is_gpu": false,
        "memory": "4096",
        "package_type": "ultimate",
        "product_id": "workspace.x86.ultimate.large2",
        "resource_type": "hws.resource.type.workspace.desktop",
        "status": "normal",
        "system_disk_size": "80",
        "system_disk_type": "SAS",
        "type": "BASE",
        "volume_product_type": "workspace"
      },
      "root_volume": {
        "id": "ce665b9f-1dd3-4698-893c-08e9b8f70ac5",
        "size": 80,
        "type": "SAS"
      },
      "subnet_id": "6bf585f4-5ccf-4e50-93a4-1b1069ed53c3",
      "subnet_ids": [
        "6bf585f4-5ccf-4e50-93a4-1b1069ed53c3"
      ],
      "tags": [],
      "type": "STATIC",
      "vpc_id": "fe30128b-9184-4b05-9395-b3dedb1a1d41"
    },
    {
      "availability_zone": "cn-north-4a",
      "charging_mode": "0",
      "created_time": "2023-01-04T07:10:53.554Z",
      "data_volumes": [
        {
          "id": "7wka9662-1c97-4309-ab0f-cca3db9f05e2",
          "size": 80,
          "type": "SAS"
        },
        {
          "id": "1ac3c662-9si8-4309-9wkp-cca3db9f2jwl",
          "size": 80,
          "type": "SAS"
        }
      ],
      "desktop_count": 2,
      "desktop_used": 1,
      "id": "2c2be3fb-0013-48d5-a081-0731f3473997",
      "name": "POOL2",
      "ou_name": "ouName",
      "product": {
        "architecture": "x86",
        "charge_mode": "1",
        "cloud_service_type": "hws.service.type.vdi",
        "contain_data_disk": false,
        "cpu": "2",
        "descriptions": "Ultimate | 2 vCPUs | 4 GB memory",
        "flavor_id": "s6.large.2",
        "is_gpu": false,
        "memory": "4096",
        "package_type": "ultimate",
        "product_id": "workspace.x86.ultimate.large2",
        "resource_type": "hws.resource.type.workspace.desktop",
        "status": "normal",
        "sub_product_list": [],
        "system_disk_size": "80",
        "system_disk_type": "SAS",
        "type": "BASE",
        "volume_product_type": "workspace"
      },
      "root_volume": {
        "id": "lmo05b9f-28ok-4698-893c-9s0ij8f70ac5",
        "size": 80,
        "type": "SAS"
      },
      "subnet_id": "w9iks7f4-5ccf-4e50-93a4-1b10w9k853c3",
      "subnet_ids": [
        "w9iks7f4-5ccf-4e50-93a4-1b10w9k853c3",
        "27uw8k94-109l-w9sm-77s9-20wlw9k8009j"
      ],
      "tags": [
        {
          "key": "test",
          "value": "testValue"
        }
      ],
      "type": "DEDICATED",
      "vpc_id": "w7shb382-9184-w8ub-9395-126hw71a1d41"
    }
  ],
  "total_count": 2
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
