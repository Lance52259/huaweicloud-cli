# ShowDesktopDetail

Queries details about a specified desktop by ID.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/desktops/{{desktop_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --desktop_id
    required    string    path    Desktop ID.
```

## Examples

```bash
hcloud Workspace ShowDesktopDetail --cli-profile=profileName --project_id=value --desktop_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  desktop.desktop_id
    string    Desktop ID.
  desktop.computer_name
    string    Desktop name.
  desktop.os_host_name
    string    Computer name in the OS.
  desktop.addresses.{*}.[N].addr
    string    IP address.
  desktop.addresses.{*}.[N].version
    string    IP address type. The value can be **4** (IPv4) or **6** (IPv6).
  desktop.addresses.{*}.[N].OS-EXT-IPS-MAC:mac_addr
    string    MAC address.
  desktop.addresses.{*}.[N].OS-EXT-IPS:type
    string    IP address assignment method.
    -fixed: a private IP address
    -floating: a floating IP address
  desktop.ip_addresses.[N]
    array<string>    IP addresses.
  desktop.ipv4
    string    IPv4 address of the computer in the OS.
  desktop.ipv6
    string    IPv6 address of the computer in the OS.
  desktop.user_list.[N]
    array<string>    User list.
  desktop.user_group_list.[N]
    array<string>    User group list.
  desktop.desktop_type
    string    Desktop type.
    
    - **DEDICATED**: dedicated desktop
    - **SHARED**: multi-user desktop
    - **POOLED**: pooled desktop
  desktop.metadata.{*}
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
  desktop.flavor.id
    string    Flavor ID of the desktop.
  desktop.flavor.links.[N].rel
    string    Shortcut link marker name.
  desktop.flavor.links.[N].hrel
    string    Corresponding shortcut link.
  desktop.status
    string    Desktop status.
  desktop.task_status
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
  desktop.domain_status
    integer    Domain joining status. |-
    **1**: normal.
    **2**: out-of-domain.
    **3**: not reported.
  desktop.in_maintenance_mode
    boolean    Whether the desktop is in maintenance mode. The options are **true** (yes) and **false** (no).
  desktop.created
    string    Time when a desktop is created.
  desktop.security_groups.[N].id
    string    Security group ID.
  desktop.security_groups.[N].name
    string    Security group name.
  desktop.login_status
    string    Login status of a desktop.
    
    - UNREGISTER: The desktop is not registered. After the desktop is started, it is automatically registered. After the desktop is shut down, it is unregistered.
    - REGISTERED: The desktop has been registered and is waiting for user connections.
    - CONNECTED: A user has logged in to a desktop and is using it.
    - DISCONNECTED: The desktop is disconnected from the client because the client window is closed or the networking between the client and desktop is interrupted.
  desktop.user_name
    string    User to whom the desktop belongs.
  desktop.attach_user_infos.[N].user_id
    string    If **type** is set to **USER**, enter the user ID. If **type** is set to **GROUP**, enter the user group ID. The backend service checks whether the group ID exists.
  desktop.attach_user_infos.[N].user_name
    string    Name of the object assigned with a desktop. If **type** is set to **USER**, enter the username. If **type** is set to **GROUP**, enter the user group name.
    - If **type** is set to **USER**, the value is the username of the desktop user. After the desktop is assigned, the user can log in to the desktop. Only letters, digits, hyphens (-), and underscores (_) are allowed. When the domain type is **LITE_AD**, the value contains 1 to 20 characters starting with a letter. When the domain type is **LOCAL_AD**, the value contains 1 to 64 characters starting with a letter or digit. A Windows desktop username can contain a maximum of 20 characters, and a Linux desktop username can contain a maximum of 64 characters. The backend service checks whether the username exists. The username cannot be the same as the desktop name.
    - If **type** is set to **GROUP**, the value can contain only letters, digits, hyphens (-), and underscores (_).
  desktop.attach_user_infos.[N].domain
    string    Domain to which the user belongs.
  desktop.attach_user_infos.[N].user_group
    string    Specifies the user group to which the desktop user belongs.
    - sudo: Linux administrator group.
    - default: default Linux user group.
    - administrators: Windows administrator group. Administrators have full access to the desktop and can make any required changes except for forbidden operations.
    - users: standard Windows user group. Standard users can use most software programs and change system settings that do not affect other users.
  desktop.attach_user_infos.[N].type
    string    Object type. The default value is **USER**. The options are:
    - **USER**: user
    - **GROUP**: user group
  desktop.product_id
    string    Product ID.
  desktop.share_resource_sku
    string    Desktop collaboration resource SKU code.
  desktop.root_volume.kms_id
    string    Key that is transferred when the disk is encrypted.
  desktop.root_volume.type
    string    Desktop data disk type, which must be the same as the disk type provided by the system.
    
    - SAS: High I/O
    - SSD: Ultra-high I/O
  desktop.root_volume.size
    integer    Disk capacity in GB.
  desktop.root_volume.iops
    integer    Number of read/write operations performed by an EVS disk per second.
  desktop.root_volume.throughput
    integer    Amount of data read from and written to an EVS disk per second.
  desktop.root_volume.device
    string    Directory to which the disk is mounted.
  desktop.root_volume.id
    string    Unique ID of the disk.
  desktop.root_volume.volume_id
    string    Disk ID.
  desktop.root_volume.bill_resource_id
    string    Billing resource ID of the disk.
  desktop.root_volume.desktop_pool_disk_id
    string    Disk ID of a desktop pool.
  desktop.root_volume.create_time
    string    Time when the disk was created.
  desktop.root_volume.display_name
    string    Disk name.
  desktop.root_volume.resource_spec_code
    string    Specifications.
  desktop.data_volumes.[N].kms_id
    string    Key that is transferred when the disk is encrypted.
  desktop.data_volumes.[N].type
    string    Desktop data disk type, which must be the same as the disk type provided by the system.
    
    - SAS: High I/O
    - SSD: Ultra-high I/O
  desktop.data_volumes.[N].size
    integer    Disk capacity in GB.
  desktop.data_volumes.[N].iops
    integer    Number of read/write operations performed by an EVS disk per second.
  desktop.data_volumes.[N].throughput
    integer    Amount of data read from and written to an EVS disk per second.
  desktop.data_volumes.[N].device
    string    Directory to which the disk is mounted.
  desktop.data_volumes.[N].id
    string    Unique ID of the disk.
  desktop.data_volumes.[N].volume_id
    string    Disk ID.
  desktop.data_volumes.[N].bill_resource_id
    string    Billing resource ID of the disk.
  desktop.data_volumes.[N].desktop_pool_disk_id
    string    Disk ID of a desktop pool.
  desktop.data_volumes.[N].create_time
    string    Time when the disk was created.
  desktop.data_volumes.[N].display_name
    string    Disk name.
  desktop.data_volumes.[N].resource_spec_code
    string    Specifications.
  desktop.user_group
    string    User group to which the desktop user belongs.
    
    - sudo: Linux administrator group.
    - default: Default Linux user group.
    - administrators: Windows administrator group. Administrators have full access to the desktop and can make any required changes except for forbidden operations.
    - users: standard Windows user group. Standard users can use most software programs and change system settings that do not affect other users.
  desktop.availability_zone
    string    AZ.
  desktop.site_type
    string    Site type.
  desktop.site_name
    string    Site name.
  desktop.product.product_id
    string    Product ID.
  desktop.product.flavor_id
    string    Specifications ID.
  desktop.product.type
    string    Product type.
    
    - BASE: basic product package. OS is the only commercial software product in the package. Only this type of package can be used for private images.
  desktop.product.cpu
    string    CPU.
  desktop.product.memory
    string    Memory.
  desktop.product.descriptions
    string    Product description.
  desktop.product.charge_mode
    string    Billing type of the package. 1 indicates yearly/monthly billing, and 0 indicates pay-per-use billing.
  desktop.product.architecture
    string    Product architecture.
  desktop.product.is_gpu
    boolean    Whether the specifications are of the GPU type.
  desktop.product.package_type
    string    Package type.
    - **ultimate**: ultimate edition
    - **enterprise**: enterprise edition
    - **general**: general office edition
    - **workstation**: cloud workstation edition
    - **dedicated**: dedicated edition
    - **solver**: solver edition
    - **agile**: agile office edition
  desktop.product.system_disk_type
    string    System disk type.
  desktop.product.system_disk_size
    string    System disk size.
  desktop.product.contain_data_disk
    boolean    Whether data disks are included in the package billing. **off** indicates no.
  desktop.product.resource_type
    string    Resource type.
  desktop.product.cloud_service_type
    string    Cloud service type.
  desktop.product.volume_product_type
    string    Disk type.
  desktop.product.status
    string    The status can be **normal** (by default, on sale), **sellout** (sold out), and **abandon** (unavailable).
  desktop.ou_name
    string    Name of the OU to which the desktop is added during desktop creation.
  desktop.os_version
    string    OS version.
  desktop.sid
    string    SID.
  desktop.order_id
    string    Order ID of a yearly/monthly product.
  desktop.tags.[N].key
    string    Key of a tag, which cannot be empty and can contain a maximum of 128 Unicode characters. A key can contain letters, digits, spaces, and special characters (_.:=+-@), but cannot start or end with a space or start with **_sys_**.
  desktop.tags.[N].value
    string    Value of a tag, which can contain a maximum of 43 Unicode characters. A value can contain letters, digits, spaces, and special characters (_.:=+-@), but cannot start or end with a space.
  desktop.is_support_internet
    boolean    Whether to enable the Internet access. The options are **true** (yes) and **false** (no).
  desktop.internet_mode
    string    Network access mode.
    - NAT: indicates the NAT Internet access mode
    - EIP: indicates the EIP Internet access mode
    - BOTH: Both the Internet and EIP access modes are supported.
  desktop.internet_mode_list.[N]
    array<string>    Network access methods of desktops.
    - **NAT**: network access using NAT
    - **EIP**: network access using an EIP
  desktop.is_attaching_eip
    boolean    Specifies whether an EIP is being bound to the desktop.
  desktop.attach_state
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
  desktop.enterprise_project_id
    string    Enterprise project ID.
  desktop.subnet_id
    string    Subnet ID of the desktop.
  desktop.bill_resource_id
    string    Billing resource ID of the desktop.
  desktop.process
    integer    Desktop task progress. The value ranges from 0 to 100, or is **null**. **null** indicates that there is no task on the desktop. The value from 0 to 100 indicates the task progress percentage.
  desktop.root_resource_id
    string    Root resource ID of the desktop instance.
  desktop.hour_package_info.root_order_id
    string    Root order ID of the hourly-billed package.
  desktop.hour_package_info.package_resource_id
    string    Resource ID of the hourly-billed package.
  desktop.hour_package_info.package_instance_id
    string    Instance ID of the hourly-billed package.
  desktop.hour_package_info.package_spec_code
    string    specCode of the hourly-billed package.
  desktop.hour_package_info.combined_product_type_code
    string    resourceTypeCode of the offering portfolio.
  desktop.hour_package_info.use_up_policy
    string    Hourly-billed package exhaustion policy. **SHUTDOWN_OR_HIBERNATE**: automatic shutdown or hibernation; **PAY_PER_USE**: pay-per-use billing
  desktop.hour_package_info.package_duration
    integer    Total duration of the hourly-billed package.
  desktop.hour_package_info.use_duration
    integer    Used duration of the hourly-billed package.
  desktop.is_freeze
    boolean    Frozen or not.
  desktop.isolated
    boolean    Isolation status of a dynamic pooled desktop. **false** indicates that the desktop is not isolated, and **true** indicates that the desktop is isolated.
  desktop.domain
    string    Domain assigned to the desktop.
  desktop.agent_version
    string    Agent version.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "desktop": {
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
      "bill_resource_id": "cb783682-323a-43fa-9f70-3e87eeed5524.workspace",
      "charging_mode": "0",
      "desktop_os_version": "Version2009(OS Build 19041.1288)",
      "image_name": "WKS_WIN1064_UserImage",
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
    "security_groups": [
      {
        "id": "ff2c8d48-c32a-4d25-8566-1d1db9119037",
        "name": "WorkspaceUserSecurityGroup"
      }
    ],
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
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
