# ShowServerGroup

Queries specified server groups.

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `GET /v1/{{project_id}}/app-server-groups/{{server_group_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --server_group_id
    required    string    path    Unique ID of a server group.
```

## Examples

```bash
hcloud WorkspaceApp ShowServerGroup --cli-profile=profileName --project_id=value --server_group_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Unique ID of a server group.
  name
    string    ECS group name.
  description
    string    Server Group Description.
  image_id
    string    Specifies the ID of the image associated with the ECS group, which is used to create ECSs in the corresponding group.
  os_type
    string    System type. Currently, only Windows is supported.
    * `Linux` -
    * `Windows` -
    * `Other` -
  product_id
    string    Product ID.
  subnet_id
    string    Specifies the subnet ID of the NIC.
  system_disk_type
    string    Disk type. For details about how to obtain available disk types, see parameter **ListVolumeType**. Options:
    **ESSD**: Extreme SSD
    **SSD**: Ultra-high I/O
    **GPSSD**: General-purpose SSD
    **SAS**: High I/O
    **SATA**: Common I/O
  system_disk_size
    integer    Disk capacity in GB.
  is_vdi
    boolean    Indicates whether the VDI single-session mode is used.
  extra_session_type
    string    Paid session type:
    **GPU**: GPU session
    **CPU**: common CPU session
  extra_session_size
    integer    Number of Paid Sessions.
  app_type
    string    Server Group Application Type
    * `SESSION_DESKTOP_APP` - Session desktop app
    * `COMMON_APP` - Common app.
  create_time
    string    Time when the server group is created.
  update_time
    string    Server Group Update Time.
  storage_mount_policy
    string    Mounting policy of the NAS directory on the application streaming server when a user accesses applications on the server.
    **USER**: mounts only personal directories
    **SHARE**: mounts only shared directories
    **ANY**: no restriction on the mounted directory (Both personal and shared NAS directories are automatically mounted.)
  enterprise_project_id
    string    Enterprise project ID. The value **0** indicates the default enterprise project ID.
  primary_server_group_ids.[N]
    array<string>    Primary server group IDs.
  secondary_server_group_ids.[N]
    array<string>    Standby server group IDs.
  server_group_status
    boolean    Whether the server is enabled. **true** indicates yes and **false** indicates no.
  site_type
    string    Site type. The options are **CENTER** and **IES**.
  site_id
    string    Site ID.
  id
    string    Unique ID of a server group.
  name
    string    ECS group name.
  description
    string    Server Group Description.
  image_id
    string    Specifies the ID of the image associated with the ECS group, which is used to create ECSs in the corresponding group.
  os_type
    string    System type. Currently, only Windows is supported.
    * `Linux` -
    * `Windows` -
    * `Other` -
  product_id
    string    Product ID.
  subnet_id
    string    Specifies the subnet ID of the NIC.
  system_disk_type
    string    Disk type. For details about how to obtain available disk types, see parameter **ListVolumeType**. Options:
    **ESSD**: Extreme SSD
    **SSD**: Ultra-high I/O
    **GPSSD**: General-purpose SSD
    **SAS**: High I/O
    **SATA**: Common I/O
  system_disk_size
    integer    Disk capacity in GB.
  is_vdi
    boolean    Indicates whether the VDI single-session mode is used.
  extra_session_type
    string    Paid session type:
    **GPU**: GPU session
    **CPU**: common CPU session
  extra_session_size
    integer    Number of Paid Sessions.
  app_type
    string    Server Group Application Type
    * `SESSION_DESKTOP_APP` - Session desktop app
    * `COMMON_APP` - Common app.
  create_time
    string    Time when the server group is created.
  update_time
    string    Server Group Update Time.
  storage_mount_policy
    string    Mounting policy of the NAS directory on the application streaming server when a user accesses applications on the server.
    **USER**: mounts only personal directories
    **SHARE**: mounts only shared directories
    **ANY**: no restriction on the mounted directory (Both personal and shared NAS directories are automatically mounted.)
  enterprise_project_id
    string    Enterprise project ID. The value **0** indicates the default enterprise project ID.
  primary_server_group_ids.[N]
    array<string>    Primary server group IDs.
  secondary_server_group_ids.[N]
    array<string>    Standby server group IDs.
  server_group_status
    boolean    Whether the server is enabled. **true** indicates yes and **false** indicates no.
  site_type
    string    Site type. The options are **CENTER** and **IES**.
  site_id
    string    Site ID.
  app_server_flavor_count
    integer    Total Number of Servers.
  app_server_count
    integer    Total Number of Servers.
  app_group_count
    integer    Total number of associated application groups.
  image_name
    string    Image Name.
  product_info.product_id
    string    Product ID.
  product_info.flavor_id
    string    Specification ID.
  product_info.type
    string    Product types.
    - **BASE**: basic product package. The package image does not contain other commercial software products except the OS. Only this type of package can be used for private images.
    - **ADVANCED**: advanced product package. The package image contains some commercial software products.
  product_info.architecture
    string    Product architecture. Currently, only x86 is supported.
    - x86
    - arm
  product_info.cpu
    string    CPU.
  product_info.cpu_desc
    string    CPU description.
  product_info.memory
    string    Memory size, in MB.
  product_info.is_gpu
    boolean    Whether the specifications are of the GPU type.
  product_info.system_disk_type
    string    System disk type.
    - **SSD**: ultra-high I/O disk.
    - **SAS**: high I/O disk.
  product_info.system_disk_size
    string    System disk size.
  product_info.gpu_desc
    string    GPU description.
  product_info.descriptions
    string    Product description.
  product_info.charge_mode
    string    Package ID.
    - **1**: yearly/monthly.
    - **0**: pay-per-use.
  product_info.contain_data_disk
    boolean    Whether data disks are included in the package billing.
  product_info.resource_type
    string    Resource type.
    - **hws.resource.type.workspace.volume**: Workspace desktop disk.
    - **hws.resource.type.workspace.desktop**: Workspace desktop.
    - **hws.resource.type.workspace.appstream**: Workspace Application Streaming.
    - **hws.resource.type.workspace.appstreamsession**: Workspace Application Streaming multi-session.
  product_info.cloud_service_type
    string    Cloud service type.
    - hws.service.type.vdi
    - hws.service.type.marketplace
  product_info.volume_product_type
    string    Disk type.
    - workspace
  product_info.sessions
    integer    Maximum number of sessions supported by a package by default.
  product_info.status
    string    Status of a product package in sales mode. The value is obtained from **cond:operation:status** of ECS.
    If this parameter is not set, its default value is **normal**.
    * **normal**: in normal commercial use.
    * **abandon**: offline (not displayed).
    * **sellout**: sold out.
    * **obt**: under OBT.
    * **obt_sellout**: under OBT but sold out.
    * **promotion**: recommended (equivalent to **normal**, also for commercial use).
  product_info.cond_operation_az
    string    Status of the product package in an AZ. This parameter is used together with **status**.
    > - This parameter takes effect AZ-wide. If an AZ is not configured in this parameter, the value of the parameter **status** is used by default. Otherwise, this parameter is used.
    > - Format: **az(*xx*)**. The value in parentheses is the flavor status of the AZ. If the parentheses are left blank, the configuration is invalid.
    > - For example, a package is in commercial use in AZ 0 and AZ 3, sold out in AZ 1, in OBT in AZ 2, and out of service in other AZs. Then, configure parameters as follows:
    >   - **status**: **abandon**
    >   - **cond_operation_az**: **az0(normal), az1(sellout), az2(obt), az3(normal)**
    > -  Note: This parameter is mandatory if the flavor status in an AZ is different from the configured status.
  product_info.sub_product_list.[N]
    array<string>    Subproduct of a dedicated host.
  product_info.domain_ids.[N]
    array<string>    Dedicated **domainId** of the product.
  product_info.package_type
    string    Package type.
    - **general**: general package.
    - **dedicated**: dedicated host package.
  product_info.expire_time
    string    Expiration time of the product package. The product will be gradually brought offline after the expiration time.
  product_info.support_gpu_type
    string    GPU types supported by the product package.
    - A30
    - A40
    - A100
    - RTX5000
  subnet_name
    string    Subnet name.
  scaling_policy.enable
    boolean    Indicates whether to enable the policy. The policy is enabled by default.
    true: yes
    false: disabled.
  scaling_policy.max_scaling_amount
    integer    Maximum number of servers whose capacity can be expanded.
  scaling_policy.single_expansion_count
    integer    Maximum number of servers whose capacity can be expanded at a time.
  scaling_policy.scaling_policy_by_session.session_usage_threshold
    integer    Total session usage of a group (capacity expansion after the threshold is reached).
  scaling_policy.scaling_policy_by_session.shrink_after_session_idle_minutes
    integer    Releases instances that have no session connection within a specified period.
  scaling_policy.scaling_policy_by_resource.cpu_usage_threshold
    integer    Total CPU usage of a group (scale-out is performed when the threshold is reached).
  scaling_policy.scaling_policy_by_resource.mem_usage_threshold
    integer    Total memory usage of a group (scale-out is performed when the threshold is reached).
  scaling_policy.scaling_policy_by_resource.gpu_usage_threshold
    integer    Total GPU usage of a group (scale-out is performed when the threshold is reached).
  tags.[N].key
    string    Key. The value can contain a maximum of 128 Unicode characters.
    1. It can contain UTF-8 letters, digits, spaces, and the following characters: _ . : = + - @
    2. The value cannot start or end with a space.
  tags.[N].value
    string    Value. Each value can contain a maximum of 255 Unicode characters.
    The value can contain UTF-8 letters, digits, spaces, or the following special characters: _ . : = + - @
  ou_name
    string    Default Organization Name.
  flavors.[N].id
    string    Specifies the flavor ID of the server.
  flavors.[N].links.[N].rel
    string    Shortcut link marker name.
  flavors.[N].links.[N].hrel
    string    Specifies the corresponding shortcut link.
  project_name
    string    Project Name.
  image_min_disk
    integer    Specifies the minimum memory (MB) required for running the image. The default value is 0.
  route_policy.max_session
    integer    Maximum number of sessions on a single server.
  route_policy.cpu_threshold
    integer    CPU usage threshold, in percentage.
  route_policy.gpu_threshold
    integer    GPU usage threshold, in percentage.
  route_policy.mem_threshold
    integer    Memory usage threshold, in percentage.
  image_product_id
    string    Specifies the product ID of the image.
  image_type
    string    Image type.
    - **gold**: KooGallery images
    - **private**: private images
  ip_virtual.enable
    boolean    Specifies whether to enable the virtual IP address function.
    If the virtual IP address function is enabled, extra IP addresses are occupied. Therefore, plan the number of network IP addresses properly.
    Constraints:
    * Only Windows images are supported.
    * The function switch can be set only when a server group is created. The function switch cannot be updated.
    * Only networks that support dynamic IP address allocation using DHCP are supported.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "app_group_count": "1",
  "app_server_count": "1",
  "app_server_flavor_count": "1",
  "app_type": "SESSION_DESKTOP_APP",
  "create_time": "2022-03-07T10:40:43.858Z",
  "description": "Software Development Application Server Team of XXX Company",
  "enterprise_project_id": "0",
  "extra_session_size": 1,
  "extra_session_type": "CPU",
  "flavors": [
    {
      "id": "asdfjkl-2131f-xxx-123123",
      "links": [
        {
          "hrel": "",
          "rel": ""
        }
      ]
    }
  ],
  "id": "1",
  "image_id": "a6ea73e0-9f4b-11ec-b909-0242ac120002",
  "image_min_disk": "10",
  "image_name": "Huawei cloud EulerOs 1.0 64bit",
  "image_product_id": "string",
  "image_type": "string",
  "ip_virtual": {
    "enable": false
  },
  "is_vdi": false,
  "name": "Server group for process development application",
  "os_type": "windows",
  "ou_name": "wksappusers",
  "primary_server_group_ids": [
    "string"
  ],
  "product_id": "workspace.x86.general.xlarge2",
  "product_info": {
    "architecture": "x86",
    "charge_mode": 1,
    "cloud_service_type": "hws.service.type.xxxxx",
    "cond_operation_az": "cn-north-5a(normal),cn-north-5b(abandon),cn-north-5c(sellout)",
    "contain_data_disk": false,
    "cpu": 2,
    "cpu_desc": "Application Streaming General-Purpose | 4 vCPUs | 8 GB memory",
    "descriptions": "GPU graphics-accelerated DG4 | 32-core 128 GB memory 32 GB GPU memory | P02",
    "domain_ids": [
      "xxx",
      "xxxx"
    ],
    "expire_time": "2022-03-07T10:40:43Z",
    "flavor_id": "c3.large.4",
    "gpu_desc": "GPU graphics acceleration",
    "is_gpu": false,
    "memory": 4096,
    "package_type": "general",
    "product_id": "workspace.appstream.general.2xlarge.4",
    "resource_type": "hws.resource.type.xxxx.vm",
    "sessions": 2,
    "status": "string",
    "sub_product_list": [
      "xxx",
      "xxxx"
    ],
    "support_gpu_type": "A40",
    "system_disk_size": 80,
    "system_disk_type": "SAS",
    "type": "BASE",
    "volume_product_type": "workspace"
  },
  "project_name": "default",
  "route_policy": {
    "cpu_threshold": 85,
    "max_session": 2,
    "mem_threshold": 85
  },
  "scaling_policy": {
    "enable": true,
    "max_scaling_amount": 10,
    "scaling_policy_by_resource": {
      "gpu_usage_threshold": 55,
      "mem_usage_threshold": 60
    },
    "scaling_policy_by_session": {
      "session_usage_threshold": 85,
      "shrink_after_session_idle_minutes": 60
    },
    "single_expansion_count": 1
  },
  "secondary_server_group_ids": [
    "string"
  ],
  "server_group_status": false,
  "site_id": "ae985216-83fa-46b6-ab03-a36dcb3dd05a",
  "site_type": "CENTER",
  "storage_mount_policy": "ANY",
  "subnet_id": "0ddf778f-c0fe-4717-9251-001caee7c95e",
  "subnet_name": "string",
  "system_disk_size": 10,
  "system_disk_type": "SSD",
  "tags": [
    {
      "key": "demo01",
      "value": "01"
    }
  ],
  "update_time": "2022-03-07T10:40:43.858Z"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
