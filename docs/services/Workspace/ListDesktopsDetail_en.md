# ListDesktopsDetail

Queries the desktop details list.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/desktops/detail`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --agent_version
    optional    string    query    Agent version.
  --availability_zone
    optional    string    query    Queries AZs.
  --charge_mode
    optional    string    query    Billing mode. The value can be **0** (monthly) or **1** (pay-per-use).
  --computer_name
    optional    string    query    Computer name.
  --computer_names
    optional    array<string>    query    List of desktop names.
  --desktop_id
    optional    array<string>    query    Desktop ID.
  --desktop_ip
    optional    string    query    Desktop IP address.
  --desktop_type
    optional    string    query    Desktop type. If this parameter is left empty, all desktops are queried.
    - **DEDICATED**: common desktops, including exclusive desktops and dedicated desktops.
    - **POOLED**: pooled desktop, that is, desktop in a desktop pool.
  --domain_status
    optional    integer    query    Domain joining status. |-
    **1**: normal.
    **2**: out-of-domain.
    **3**: not reported.
  --enterprise_project_id
    optional    string    query    Enterprise project ID.
  --image_id
    optional    string    query    Image ID.
  --in_maintenance_mode
    optional    boolean    query    Filters by maintenance mode.
  --is_share_desktop
    optional    boolean    query    Whether the desktop is a collaborative desktop.
  --is_support_internet
    optional    boolean    query    Whether network access is supported.
  --limit
    optional    integer    query    Pagination query. The value ranges from 0 to 500 and defaults to 500.
  --offset
    optional    integer    query    Start position for pagination query. The value starts from 0.
  --pool_id
    optional    string    query    Desktop pool ID. Use commas (,) to separate multiple desktop pool IDs.
  --sort_field
    optional    string    query    Sorting field name, which must be used together with the sort_type field.
    - created: indicates the creation time.
    - computer_name: desktop name.
  --sort_type
    optional    string    query    Sorting type. The default value is ascending. This parameter must be used together with sort_field.
    - ASC ascending order.
    - DESC: descending order.
  --status
    optional    string    query    Desktop status.
    
    - **ACTIVE**: running
    - **SHUTOFF**: shut down
    - **ERROR**: abnormal
    - **HIBERNATED**: hibernated
  --subnet_id
    optional    string    query    Subnet ID of the desktop.
  --tag
    optional    string    query    Desktop tag. Examples are as follows:
    
    - key1=value1
    - key1=value1,key2=value2
  --user_attached
    optional    boolean    query    Whether a desktop is assigned to a user.
  --user_id
    optional    string    query    User ID.
  --user_name
    optional    string    query    Specifies the user to which the desktop belongs. This parameter is invalid when user_names is transferred.
  --user_names
    optional    array<string>    query    Specifies the user to which the desktop belongs. A maximum of 100 users can be filtered in batches.
  --without_any_tag
    optional    boolean    query    Whether to filter desktops without tags. If this parameter is set to **true**, only desktops without any tags are returned.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace ListDesktopsDetail --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace ListDesktopsDetail --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "agent_version": "value",
    "availability_zone": "value",
    "charge_mode": "value",
    "computer_name": "value",
    "computer_names": [
      "value1"
    ],
    "desktop_id": [
      "value1"
    ],
    "desktop_ip": "value",
    "desktop_type": "value",
    "domain_status": 1,
    "enterprise_project_id": "value",
    "image_id": "value",
    "in_maintenance_mode": true,
    "is_share_desktop": true,
    "is_support_internet": true,
    "limit": 1,
    "offset": 1,
    "pool_id": "value",
    "sort_field": "value",
    "sort_type": "value",
    "status": "value",
    "subnet_id": "value",
    "tag": "value",
    "user_attached": true,
    "user_id": "value",
    "user_name": "value",
    "user_names": [
      "value1"
    ],
    "without_any_tag": true
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace ListDesktopsDetail --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  desktops.[N].desktop_id
    string    Desktop ID.
  desktops.[N].computer_name
    string    Desktop name.
  desktops.[N].os_host_name
    string    Computer name in the OS.
  desktops.[N].addresses.{*}.[N].addr
    string    IP address.
  desktops.[N].addresses.{*}.[N].version
    string    IP address type. The value can be **4** (IPv4) or **6** (IPv6).
  desktops.[N].addresses.{*}.[N].OS-EXT-IPS-MAC:mac_addr
    string    MAC address.
  desktops.[N].addresses.{*}.[N].OS-EXT-IPS:type
    string    IP address assignment method.
    -fixed: a private IP address
    -floating: a floating IP address
  desktops.[N].ip_addresses.[N]
    array<string>    IP addresses.
  desktops.[N].ipv4
    string    IPv4 address of the computer in the OS.
  desktops.[N].ipv6
    string    IPv6 address of the computer in the OS.
  desktops.[N].user_list.[N]
    array<string>    User list.
  desktops.[N].user_group_list.[N]
    array<string>    User group list.
  desktops.[N].desktop_type
    string    Desktop type.
    
    - **DEDICATED**: dedicated desktop
    - **SHARED**: multi-user desktop
    - **POOLED**: pooled desktop
  desktops.[N].metadata.{*}
    string    Desktop metadata.
    
    [- **charging_mode**: billing mode of the package. **0** indicates yearly/monthly billing, and **1** indicates pay-per-use billing.] (tag:HWS)
    - **image_name**: name of the image used to create a desktop
    - **image_cloud_service_type**: cloud service type of the image
    - **image_resource_type**: resource type of the image
    - **image_spec_code**: image specification code
    - **image_bill_resource_id**: billed resource ID of the image
    - **metering.image_id**: image ID
    - **metering.resourcespeccode**: desktop resource code
    - **metering.resourcetype**: desktop resource type
    - **os_bit**: number of bits of the OS. The value can be **32** or **64**.
    - **os_type**: OS type. The value can be **Linux**, **Windows**, or **Others**.
    - **desktop_os_version**: OS version
  desktops.[N].flavor.id
    string    Flavor ID of the desktop.
  desktops.[N].flavor.links.[N].rel
    string    Shortcut link marker name.
  desktops.[N].flavor.links.[N].hrel
    string    Corresponding shortcut link.
  desktops.[N].status
    string    Desktop status.
  desktops.[N].task_status
    string    Task status.
    
    - **scheduling**: Resources are being scheduled.
    - **block_device_mapping**: The disk is being prepared.
    - **networking**: The network is being prepared.
    - **spawning**: The task is being created internally.
    - **rebooting**: The system is being restarted.
    - **reboot_pending**: The task of system restart is being delivered.
    - **reboot_started**: The system is being restarted internally.
    - **rebooting_hard**: The system is being force restarted.
    - **reboot_pending_hard**: The task of force restart is being delivered.
    - **reboot_started_hard**: The system is being force restarted internally.
    - **rebuilding**: The system is being rebuilt.
    - **rebuild_block_device_mapping**: The system is being rebuilt and disks are being prepared.
    - **rebuild_spawning**: The system is being rebuilt internally.
    - **migrating**: Live migration is being performed.
    - **resize_prep**: The specifications are to be adjusted.
    - **resize_migrating**: The specifications are being adjusted and the migration is in progress.
    - **resize_migrated**: The specifications are being adjusted and the migration has been completed.
    - **resize_finish**: The specifications have been adjusted.
    - **resize_reverting**: The specification adjustment is being rolled back.
    - **powering-off**: The system is being powered off.
    - **powering-on**: The system is being powered on.
    - **deleting**: Deleting...
    - **deleteFailed**: Deletion failed.
    - **updating**: Updating...
    - **desktopNetworkChanging**: The network is being switched.
  desktops.[N].domain_status
    integer    Domain joining status. |-
    **1**: normal.
    **2**: out-of-domain.
    **3**: not reported.
  desktops.[N].in_maintenance_mode
    boolean    Whether the desktop is in maintenance mode. The options are **true** (yes) and **false** (no).
  desktops.[N].created
    string    Time when a desktop is created.
  desktops.[N].security_groups.[N].id
    string    Security group ID.
  desktops.[N].security_groups.[N].name
    string    Security group name.
  desktops.[N].login_status
    string    Login status of a desktop.
    
    - UNREGISTER: The desktop is not registered. After the desktop is started, it is automatically registered. After the desktop is shut down, it is unregistered.
    - REGISTERED: The desktop has been registered and is waiting for user connections.
    - CONNECTED: A user has logged in to a desktop and is using it.
    - DISCONNECTED: The desktop is disconnected from the client because the client window is closed or the networking between the client and desktop is interrupted.
  desktops.[N].user_name
    string    User to whom the desktop belongs.
  desktops.[N].attach_user_infos.[N].user_id
    string    If **type** is set to **USER**, enter the user ID. If **type** is set to **GROUP**, enter the user group ID. The backend service checks whether the group ID exists.
  desktops.[N].attach_user_infos.[N].user_name
    string    Name of the object assigned with a desktop. If **type** is set to **USER**, enter the username. If **type** is set to **GROUP**, enter the user group name.
    - If **type** is set to **USER**, the value is the username of the desktop user. After the desktop is assigned, the user can log in to the desktop. Only letters, digits, hyphens (-), and underscores (_) are allowed. When the domain type is **LITE_AD**, the value contains 1 to 20 characters starting with a letter. When the domain type is **LOCAL_AD**, the value contains 1 to 64 characters starting with a letter or digit. A Windows desktop username can contain a maximum of 20 characters, and a Linux desktop username can contain a maximum of 64 characters. The backend service checks whether the username exists. The username cannot be the same as the desktop name.
    - If **type** is set to **GROUP**, the value can contain only letters, digits, hyphens (-), and underscores (_).
  desktops.[N].attach_user_infos.[N].domain
    string    Domain to which the user belongs.
  desktops.[N].attach_user_infos.[N].user_group
    string    Specifies the user group to which the desktop user belongs.
    - sudo: Linux administrator group.
    - default: default Linux user group.
    - administrators: Windows administrator group. Administrators have full access to the desktop and can make any required changes except for forbidden operations.
    - users: standard Windows user group. Standard users can use most software programs and change system settings that do not affect other users.
  desktops.[N].attach_user_infos.[N].type
    string    Object type. The default value is **USER**. The options are:
    - **USER**: user
    - **GROUP**: user group
  desktops.[N].product_id
    string    Product ID.
  desktops.[N].share_resource_sku
    string    Desktop collaboration resource SKU code.
  desktops.[N].root_volume.kms_id
    string    Key that is transferred when the disk is encrypted.
  desktops.[N].root_volume.type
    string    Desktop data disk type, which must be the same as the disk type provided by the system.
    
    - SAS: High I/O
    - SSD: Ultra-high I/O
  desktops.[N].root_volume.size
    integer    Disk capacity in GB.
  desktops.[N].root_volume.iops
    integer    Number of read/write operations performed by an EVS disk per second.
  desktops.[N].root_volume.throughput
    integer    Amount of data read from and written to an EVS disk per second.
  desktops.[N].root_volume.device
    string    Directory to which the disk is mounted.
  desktops.[N].root_volume.id
    string    Unique ID of the disk.
  desktops.[N].root_volume.volume_id
    string    Disk ID.
  desktops.[N].root_volume.bill_resource_id
    string    Billing resource ID of the disk.
  desktops.[N].root_volume.desktop_pool_disk_id
    string    Disk ID of a desktop pool.
  desktops.[N].root_volume.create_time
    string    Time when the disk was created.
  desktops.[N].root_volume.display_name
    string    Disk name.
  desktops.[N].root_volume.resource_spec_code
    string    Specifications.
  desktops.[N].data_volumes.[N].kms_id
    string    Key that is transferred when the disk is encrypted.
  desktops.[N].data_volumes.[N].type
    string    Desktop data disk type, which must be the same as the disk type provided by the system.
    
    - SAS: High I/O
    - SSD: Ultra-high I/O
  desktops.[N].data_volumes.[N].size
    integer    Disk capacity in GB.
  desktops.[N].data_volumes.[N].iops
    integer    Number of read/write operations performed by an EVS disk per second.
  desktops.[N].data_volumes.[N].throughput
    integer    Amount of data read from and written to an EVS disk per second.
  desktops.[N].data_volumes.[N].device
    string    Directory to which the disk is mounted.
  desktops.[N].data_volumes.[N].id
    string    Unique ID of the disk.
  desktops.[N].data_volumes.[N].volume_id
    string    Disk ID.
  desktops.[N].data_volumes.[N].bill_resource_id
    string    Billing resource ID of the disk.
  desktops.[N].data_volumes.[N].desktop_pool_disk_id
    string    Disk ID of a desktop pool.
  desktops.[N].data_volumes.[N].create_time
    string    Time when the disk was created.
  desktops.[N].data_volumes.[N].display_name
    string    Disk name.
  desktops.[N].data_volumes.[N].resource_spec_code
    string    Specifications.
  desktops.[N].user_group
    string    User group to which the desktop user belongs.
    
    - sudo: Linux administrator group.
    - default: Default Linux user group.
    - administrators: Windows administrator group. Administrators have full access to the desktop and can make any required changes except for forbidden operations.
    - users: standard Windows user group. Standard users can use most software programs and change system settings that do not affect other users.
  desktops.[N].availability_zone
    string    AZ.
  desktops.[N].site_type
    string    Site type.
  desktops.[N].site_name
    string    Site name.
  desktops.[N].product.product_id
    string    Product ID.
  desktops.[N].product.flavor_id
    string    Specifications ID.
  desktops.[N].product.type
    string    Product type.
    
    - BASE: basic product package. OS is the only commercial software product in the package. Only this type of package can be used for private images.
  desktops.[N].product.cpu
    string    CPU.
  desktops.[N].product.memory
    string    Memory.
  desktops.[N].product.descriptions
    string    Product description.
  desktops.[N].product.charge_mode
    string    Billing type of the package. 1 indicates yearly/monthly billing, and 0 indicates pay-per-use billing.
  desktops.[N].product.architecture
    string    Product architecture.
  desktops.[N].product.is_gpu
    boolean    Whether the specifications are of the GPU type.
  desktops.[N].product.package_type
    string    Package type.
    - **ultimate**: ultimate edition
    - **enterprise**: enterprise edition
    - **general**: general office edition
    - **workstation**: cloud workstation edition
    - **dedicated**: dedicated edition
    - **solver**: solver edition
    - **agile**: agile office edition
  desktops.[N].product.system_disk_type
    string    System disk type.
  desktops.[N].product.system_disk_size
    string    System disk size.
  desktops.[N].product.contain_data_disk
    boolean    Whether data disks are included in the package billing. **off** indicates no.
  desktops.[N].product.resource_type
    string    Resource type.
  desktops.[N].product.cloud_service_type
    string    Cloud service type.
  desktops.[N].product.volume_product_type
    string    Disk type.
  desktops.[N].product.status
    string    The status can be **normal** (by default, on sale), **sellout** (sold out), and **abandon** (unavailable).
  desktops.[N].ou_name
    string    Name of the OU to which the desktop is added during desktop creation.
  desktops.[N].os_version
    string    OS version.
  desktops.[N].sid
    string    SID.
  desktops.[N].order_id
    string    Order ID of a yearly/monthly product.
  desktops.[N].tags.[N].key
    string    Key of a tag, which cannot be empty and can contain a maximum of 128 Unicode characters. A key can contain letters, digits, spaces, and special characters (_.:=+-@), but cannot start or end with a space or start with **_sys_**.
  desktops.[N].tags.[N].value
    string    Value of a tag, which can contain a maximum of 43 Unicode characters. A value can contain letters, digits, spaces, and special characters (_.:=+-@), but cannot start or end with a space.
  desktops.[N].is_support_internet
    boolean    Whether to enable the Internet access. The options are **true** (yes) and **false** (no).
  desktops.[N].internet_mode
    string    Network access mode.
    - NAT: indicates the NAT Internet access mode
    - EIP: indicates the EIP Internet access mode
    - BOTH: Both the Internet and EIP access modes are supported.
  desktops.[N].internet_mode_list.[N]
    array<string>    Network access methods of desktops.
    - **NAT**: network access using NAT
    - **EIP**: network access using an EIP
  desktops.[N].is_attaching_eip
    boolean    Specifies whether an EIP is being bound to the desktop.
  desktops.[N].attach_state
    string    Allocation status.
    - ATTACHED: allocated.
    - UNATTACH: Unassigned indicates that the session is not associated.
    - DEATTACHED: The VM has been unassigned.
    - ATTACHING: The VM is being allocated.
    - DEATTACHING: The VM is being unassigned.
    - ATTACHFAIL: The allocation fails.
    - DEATTACHFAIL: The VM fails to be unassigned.
    - WAITING: waiting to be assigned. This state describes the intermediate state from batch assignment (unassignment) to transfer to assignment (unassignment). In addition, this state facilitates the independence of a single association process.
    - ATTACH_FAIL_CAN_ATTACH_AGAIN: The VM fails to be assigned and can be associated again.
    - DEATTACH_FAIL_CAN_DEATTACH_AGAIN: The VM fails to be unassigned and can be unassigned again.
  desktops.[N].enterprise_project_id
    string    Enterprise project ID.
  desktops.[N].subnet_id
    string    Subnet ID of the desktop.
  desktops.[N].bill_resource_id
    string    Billing resource ID of the desktop.
  desktops.[N].process
    integer    Desktop task progress. The value ranges from 0 to 100, or is **null**. **null** indicates that there is no task on the desktop. The value from 0 to 100 indicates the task progress percentage.
  desktops.[N].root_resource_id
    string    Root resource ID of the desktop instance.
  desktops.[N].hour_package_info.root_order_id
    string    Root order ID of the hourly-billed package.
  desktops.[N].hour_package_info.package_resource_id
    string    Resource ID of the hourly-billed package.
  desktops.[N].hour_package_info.package_instance_id
    string    Instance ID of the hourly-billed package.
  desktops.[N].hour_package_info.package_spec_code
    string    specCode of the hourly-billed package.
  desktops.[N].hour_package_info.combined_product_type_code
    string    resourceTypeCode of the offering portfolio.
  desktops.[N].hour_package_info.use_up_policy
    string    Hourly-billed package exhaustion policy. **SHUTDOWN_OR_HIBERNATE**: automatic shutdown or hibernation; **PAY_PER_USE**: pay-per-use billing
  desktops.[N].hour_package_info.package_duration
    integer    Total duration of the hourly-billed package.
  desktops.[N].hour_package_info.use_duration
    integer    Used duration of the hourly-billed package.
  desktops.[N].is_freeze
    boolean    Frozen or not.
  desktops.[N].isolated
    boolean    Isolation status of a dynamic pooled desktop. **false** indicates that the desktop is not isolated, and **true** indicates that the desktop is isolated.
  desktops.[N].domain
    string    Domain assigned to the desktop.
  desktops.[N].agent_version
    string    Agent version.
  total_count
    integer    Total number of desktops.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "desktops": [
    {
      "addresses": {
        "016842ec-3d5e-41bd-8ef6-6b34acbec67e": [
          {
            "OS-EXT-IPS-MAC:mac_addr": "fa:16:3e:98:4a:ed",
            "OS-EXT-IPS:type": "fixed",
            "addr": "172.26.204.111",
            "version": "4"
          }
        ],
        "3596ca3f-0ea0-48ff-8010-3c87e72d9726": [
          {
            "OS-EXT-IPS-MAC:mac_addr": "fa:16:3e:36:b9:a8",
            "OS-EXT-IPS:type": "fixed",
            "addr": "172.16.147.130",
            "version": "4"
          }
        ]
      },
      "agent_version": "26.3.0.0",
      "attach_state": "UNATTACH",
      "availability_zone": "cn-north-7b",
      "bill_resource_id": "cb783682-323a-43fa-9f70-3e87eeed5524",
      "computer_name": "tkms-test",
      "created": "2025-05-23T08:18:18.920Z",
      "data_volumes": [
        {
          "bill_resource_id": "fe83ce9c-1556-41e3-a0c5-c9f978a3e0e8",
          "create_time": "2025-05-23T08:18:09.220Z",
          "device": "/dev/vdb",
          "display_name": "tkms-test-volume-0001",
          "id": "7602c15137ae11f0ade6fa163e5a5e29",
          "resource_spec_code": "workspace.volume.high",
          "size": 10,
          "type": "SAS",
          "volume_id": "fe83ce9c-1556-41e3-a0c5-c9f978a3e0e8"
        }
      ],
      "desktop_id": "cb783682-323a-43fa-9f70-3e87eeed5524",
      "desktop_type": "DEDICATED",
      "enterprise_project_id": "0",
      "flavor": {
        "id": "p1.2xlarge.8",
        "links": []
      },
      "in_maintenance_mode": false,
      "internet_mode_list": [
        "EIP"
      ],
      "ip_addresses": [
        "172.16.147.130",
        "172.26.204.111"
      ],
      "ipv4": "172.16.147.130",
      "ipv6": "",
      "is_attaching_eip": false,
      "is_support_internet": true,
      "login_status": "REGISTERED",
      "metadata": {
        "charging_mode": "0",
        "desktop_os_version": "Version2009(OS Build 19041.1288)",
        "image_bill_resource_id": "cb783682-323a-43fa-9f70-3e87eeed5524.workspace",
        "image_cloud_service_type": "hws.service.type.marketplace",
        "image_name": "WKS_WIN1064_UserImage",
        "image_resource_type": "hws.resource.type.marketplace",
        "image_spec_code": "07d70afd-968b-4d2e-aa06-0afb30eacbca",
        "metering.image_id": "cc3bbc0b-9441-461b-b80b-48c52f3aed08",
        "metering.resourcespeccode": "p1.2xlarge.8.win",
        "metering.resourcetype": "1",
        "os_bit": "64",
        "os_type": "Windows"
      },
      "os_host_name": "tkms-test",
      "os_version": "Version2009(OS Build 19041.1288)",
      "product": {
        "architecture": "x86",
        "charge_mode": "1",
        "cloud_service_type": "hws.service.type.vdi",
        "contain_data_disk": false,
        "cpu": "8",
        "descriptions": "Ultimate | 8 vCPUs | 32 GB memory",
        "flavor_id": "p1.2xlarge.8",
        "is_gpu": false,
        "memory": "32768",
        "package_type": "ultimate",
        "product_id": "workspace.x86.ultimate.2xlarge4",
        "resource_type": "hws.resource.type.workspace.desktop",
        "status": "normal",
        "system_disk_size": "140",
        "system_disk_type": "SAS",
        "type": "BASE",
        "volume_product_type": "workspace"
      },
      "product_id": "workspace.x86.ultimate.2xlarge4",
      "root_volume": {
        "bill_resource_id": "01643d58-af97-46f8-86c5-5c04cc2f23b4",
        "create_time": "2025-05-23T08:18:09.213Z",
        "device": "/dev/vda",
        "display_name": "tkms-test-volume-0000",
        "id": "76019ba137ae11f0ade6fa163e5a5e29",
        "resource_spec_code": "workspace.volume.high",
        "size": 80,
        "type": "SAS",
        "volume_id": "01643d58-af97-46f8-86c5-5c04cc2f23b4"
      },
      "sid": "103fd06b-0b51-4a38-b322-ef48bf3010c6",
      "site_name": "Huawei Cloud Central Site",
      "site_type": "CENTER",
      "status": "ACTIVE",
      "subnet_id": "c7f30df4-f3ac-4807-9599-18950b05455f",
      "tags": [],
      "task_status": "",
      "user_group_list": [],
      "user_list": []
    }
  ],
  "total_count": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
