# CreateServerGroup

Creates a server group.
> - A server group is a set of servers of the same configurations. The servers are created using the same image and they are running the same applications. When a user opens a cloud application, an available server is scheduled to be connected.

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `POST /v1/{{project_id}}/app-server-groups`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --image_id
    required    string    body    Specifies the ID of the image associated with the ECS group, which is used to create ECSs in the corresponding group.
  --image_type
    required    string    body    Image Type
    * `gold` - Marketplace image
    * `public` - Public image
    * `private` - Private image
    * `shared` - Shared image
    * `other` - Others.
  --name
    required    string    body    Server group name. Requirements:
    1. Contains letters, digits, underscores (_), and hyphens (-). Spaces are not allowed.
    2. Contains 1 to 64 characters.
  --os_type
    required    string    body    System type. Currently, only Windows is supported.
    * `Linux` -
    * `Windows` -
    * `Other` -
  --product_id
    required    string    body    Product ID.
    > - For details about how to obtain the value, see ListProduct: "GET /v1/{*project_id*}/product".
  --subnet_id
    required    string    body    Specifies the subnet ID of the NIC.
  --system_disk_size
    required    integer    body    Disk capacity in GB.
  --system_disk_type
    required    string    body    Disk type. For details about how to obtain available disk types, see parameter **ListVolumeType**. Options:
    **ESSD**: Extreme SSD
    **SSD**: Ultra-high I/O
    **GPSSD**: General-purpose SSD
    **SAS**: High I/O
    **SATA**: Common I/O
  --vpc_id
    required    string    body    VPC ID.
  --app_type
    optional    string    body    Server Group Application Type
    * `SESSION_DESKTOP_APP` - Session desktop app
    * `COMMON_APP` - Common app.
  --availability_zone
    optional    string    body    The availability zone in which the volume will be created.
    > - Create the service in the specified AZ. If this parameter is not specified, the random AZ is used.
    For details about how to obtain the value, see ListAvailabilityZone: "GET /v1/{project_id}/availability-zone".
  --cluster_id
    optional    string    body    ID of the storage pool used by the ECS system disk.
  --description
    optional    string    body    Server Group Description.
  --enterprise_project_id
    optional    string    body    Enterprise project ID. This parameter is required only for enterprise projects. (If this parameter is left empty or set to **0**, the default enterprise project is used.)
  --extra_session_size
    optional    integer    body    Number of paid sessions.
  --extra_session_type
    optional    string    body    Paid session type:
    **GPU**: GPU session
    **CPU**: common CPU session
  --flavor_id
    optional    string    body    Specification ID.
  --image_product_id
    optional    string    body    Specifies the image product ID of the server group. This parameter is mandatory when the image is a Marketplace image.
  --ip_virtual.enable
    optional    boolean    body    Specifies whether to enable the virtual IP address function.
    If the virtual IP address function is enabled, extra IP addresses are occupied. Therefore, plan the number of network IP addresses properly.
    Constraints:
    * Only Windows images are supported.
    * The function switch can be set only when a server group is created. The function switch cannot be updated.
    * Only networks that support dynamic IP address allocation using DHCP are supported.
  --is_vdi
    optional    boolean    body    Indicates whether the VDI single-session mode is used.
  --ou_name
    optional    string    body    Default Organization Name.
  --primary_server_group_id
    optional    string    body    ID of the primary server group. If the primary server group is bound, the created server group is the standby server group.
  --route_policy.cpu_threshold
    optional    integer    body    CPU usage threshold, in percentage.
  --route_policy.gpu_threshold
    optional    integer    body    GPU usage threshold, in percentage.
  --route_policy.max_session
    optional    integer    body    Maximum number of sessions on a single server.
  --route_policy.mem_threshold
    optional    integer    body    Memory usage threshold, in percentage.
  --server_group_status
    optional    boolean    body    Whether to enable the server group.
    - **true**: enabled
    - **false**: disabled
  --tags.[N].key
    optional    string    body    Key. The value can contain a maximum of 128 Unicode characters.
    1. It can contain UTF-8 letters, digits, spaces, and the following characters: _ . : = + - @
    2. The value cannot start or end with a space.
  --tags.[N].value
    optional    string    body    Value. Each value can contain a maximum of 255 Unicode characters.
    The value can contain UTF-8 letters, digits, spaces, or the following special characters: _ . : = + - @
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WorkspaceApp CreateServerGroup --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WorkspaceApp CreateServerGroup --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "app_type": "SESSION_DESKTOP_APP",
    "availability_zone": "cn-north-5a",
    "cluster_id": "0ddf778f-c0fe-4717-9251-001caee7c95e",
    "description": "Software Development Application Server Team of XXX Company",
    "enterprise_project_id": "xxx-xxx-xx-x-x-xx",
    "extra_session_size": 2,
    "extra_session_type": "CPU",
    "flavor_id": "c3.large.4",
    "image_id": "a6ea73e0-9f4b-11ec-b909-0242ac120002",
    "image_product_id": "a6ea73e0-9f4b-11ec-b909-0242ac120002",
    "image_type": "private",
    "ip_virtual": {
      "enable": false
    },
    "is_vdi": false,
    "name": "Process Development Application Server Group",
    "os_type": "windows",
    "ou_name": "wksappusers",
    "primary_server_group_id": "xxx-xxx-xx-x-x-xx",
    "product_id": "workspace.x86.general.xlarge2",
    "route_policy": {
      "cpu_threshold": 85,
      "gpu_threshold": 85,
      "max_session": 2,
      "mem_threshold": 85
    },
    "server_group_status": false,
    "subnet_id": "0ddf778f-c0fe-4717-9251-001caee7c95e",
    "system_disk_size": 10,
    "system_disk_type": "SSD",
    "tags": [
      {
        "key": "demo01",
        "value": "01"
      }
    ],
    "vpc_id": "0ddf778f-c0fe-4717-9251-001caee7c95e"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud WorkspaceApp CreateServerGroup --cli-profile=profileName --cli-jsonInput=request.json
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
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "app_type": "COMMON_APP",
  "create_time": "2023-06-06T14:14:36.416Z",
  "description": "",
  "extra_session_size": 1,
  "extra_session_type": "GPU",
  "id": "bc05da52-89df-45ba-8146-13fe3ce7c45a",
  "image_id": "0fd6c925-6349-49d6-8788-48263b129854",
  "is_vdi": false,
  "name": "ApiExpirezSr5_20230606221433888186",
  "os_type": "Windows",
  "ou_name": "",
  "product_id": "workspace.appstream.general.xlarge.2",
  "subnet_id": "a5842cb4-5718-4b0a-8b27-3a3e9c74f977",
  "system_disk_size": 60,
  "system_disk_type": "SATA",
  "update_time": "2023-06-06T14:14:36.416Z"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
