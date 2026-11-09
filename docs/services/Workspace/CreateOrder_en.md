# CreateOrder

Places an order for yearly/monthly resources, including desktops, disks.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v2/{{project_id}}/periodic/subscribe/order`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --type
    required    string    body    Order type. **createDesktops**: creating a desktop; **addVolumes**: adding a disk;  **rebuildDesktops**: recomposing the system disk; **createDesktopPool**: creating a desktop pool; **expandDesktopPool**: expanding the desktop pool capacity; **applyDesktopsInternet**: enabling the desktop EIP network access; **createExclusiveHosts**: creating an exclusive host; **subscribeUserSharer**: subscribing to user collaboration resources; **ApplySubnetBandwidth**: enabling the Workspace bandwidth
  --agency_urn
    optional    string    body    URN of the agency authorized to billing services. This parameter is required when you create a yearly/monthly desktop or add a yearly/monthly disk using the RAM shared key.
  --enterprise_project_id
    optional    string    body    Enterprise project ID, which is **0** by default.
  --extend_param.is_auto_pay
    optional    string    body    Whether to automatically pay. **true**: yes; **false** (default value): no
  --resources.[N].add_volumes.desktop_id
    optional    string    body    Desktop ID.
  --resources.[N].add_volumes.volumes.[N].iops
    optional    integer    body    Number of read/write operations performed by an EVS disk per second.
  --resources.[N].add_volumes.volumes.[N].kms_id
    optional    string    body    KMS key ID, which is used to encrypt the created disk.
  --resources.[N].add_volumes.volumes.[N].size
    optional    integer    body    Disk capacity in GB. The system disk size ranges from 80 to 32760, and the data disk size ranges from 10 to 32760. The value must be a multiple of 10.
  --resources.[N].add_volumes.volumes.[N].throughput
    optional    integer    body    Amount of data read from and written to an EVS disk per second.
  --resources.[N].add_volumes.volumes.[N].type
    optional    string    body    Desktop data disk type, which must be the same as the disk type provided by the system.
    
    - **SAS**: high I/O
    - **SSD**: ultra-high I/O
    - **GPSSD**: general-purpose SSD
  --resources.[N].apply_desktops_internet.bandwidth_size
    optional    integer    body    Bandwidth size, in Mbit/s. The value ranges from 1 Mbit/s to 2,000 Mbit/s by default. (The specific range may vary by region. You can see the available bandwidth range on the management console.)
  --resources.[N].apply_desktops_internet.count
    optional    integer    body    Number of EIPs to be purchased. This parameter is mandatory when **desktop_ids** is empty. This parameter is valid when EIPs are purchased separately.
  --resources.[N].apply_desktops_internet.desktop_ids.[N]
    optional    array<string>    body    IDs of desktops for which network access is to be enabled.
  --resources.[N].apply_desktops_internet.eip_charge_mode
    optional    string    body    EIP bandwidth billing mode.
    - **TRAFFIC**: billed by traffic
    - **BANDWIDTH**: billed by bandwidth
  --resources.[N].apply_desktops_internet.eip_type
    optional    string    body    For details about the supported types, see types supported by the EIP service. You can call the API (https://support.huaweicloud.com/intl/en-us/api-eip/ShowPublicIpType.html) for query.
  --resources.[N].apply_subnet_bandwidth.bandwidth_name
    optional    string    body    Workspace bandwidth name.
  --resources.[N].apply_subnet_bandwidth.bandwidth_size
    optional    integer    body    Workspace bandwidth size.
  --resources.[N].apply_subnet_bandwidth.charge_mode
    optional    string    body    Billing mode.
    - **wks_bandwidth**: billed by bandwidth. This mode is supported only for yearly/monthly billing.
    - **free**: free of charge. This mode is supported only for pay-per-use billing.
    - **wks_traffic**: billed by traffic. This mode is supported only for pay-per-use billing.
  --resources.[N].apply_subnet_bandwidth.enterprise_project_id
    optional    string    body    Enterprise project ID, which is **0** by default.
  --resources.[N].apply_subnet_bandwidth.subnet_id
    optional    string    body    Subnet ID.
  --resources.[N].attach_desktops.desktop_name_policy_id
    optional    string    body    Policy ID, which is used to specify a policy for generating desktop names. If a desktop name is specified, the specified desktop name is used preferentially.
  --resources.[N].attach_desktops.desktops.[N].attach_user_infos.[N].domain
    optional    string    body    Domain to which the user belongs.
  --resources.[N].attach_desktops.desktops.[N].attach_user_infos.[N].type
    optional    string    body    Object type. The default value is **USER**. The options are:
    - **USER**: user
    - **GROUP**: user group
  --resources.[N].attach_desktops.desktops.[N].attach_user_infos.[N].user_group
    optional    string    body    Specifies the user group to which the desktop user belongs.
    - sudo: Linux administrator group.
    - default: default Linux user group.
    - administrators: Windows administrator group. Administrators have full access to the desktop and can make any required changes except for forbidden operations.
    - users: standard Windows user group. Standard users can use most software programs and change system settings that do not affect other users.
  --resources.[N].attach_desktops.desktops.[N].attach_user_infos.[N].user_id
    optional    string    body    If **type** is set to **USER**, enter the user ID. If **type** is set to **GROUP**, enter the user group ID. The backend service checks whether the group ID exists.
  --resources.[N].attach_desktops.desktops.[N].attach_user_infos.[N].user_name
    optional    string    body    Name of the object assigned with a desktop. If **type** is set to **USER**, enter the username. If **type** is set to **GROUP**, enter the user group name.
    - If **type** is set to **USER**, the value is the username of the desktop user. After the desktop is assigned, the user can log in to the desktop. Only letters, digits, hyphens (-), and underscores (_) are allowed. When the domain type is **LITE_AD**, the value contains 1 to 20 characters starting with a letter. When the domain type is **LOCAL_AD**, the value contains 1 to 64 characters starting with a letter or digit. A Windows desktop username can contain a maximum of 20 characters, and a Linux desktop username can contain a maximum of 64 characters. The backend service checks whether the username exists. The username cannot be the same as the desktop name.
    - If **type** is set to **GROUP**, the value can contain only letters, digits, hyphens (-), and underscores (_).
  --resources.[N].attach_desktops.desktops.[N].computer_name
    optional    string    body    Desktop name, which must be unique. Enter 1 to 15 characters of only letters, digits, hyphens (-), and underscores (_). It must start with a letter and cannot end with a hyphen (-).
  --resources.[N].attach_desktops.desktops.[N].desktop_id
    optional    string    body    ID of the desktop to be assigned.
  --resources.[N].attach_desktops.desktops.[N].is_clear_data
    optional    boolean    body    This parameter is valid only when unbinding and binding are performed on the same user. Whether to clear desktop data during binding. The options are **true** (yes) and **false** (no). The default value is **true**.
  --resources.[N].attach_desktops.desktops.[N].user_email
    optional    string    body    Valid user email. After a desktop is assigned, a notification will be emailed to the user.
  --resources.[N].attach_desktops.desktops.[N].user_group
    optional    string    body    User group to which the desktop user belongs. This parameter is mandatory when **attach_user_infos** is left blank. **attach_user_infos** has a higher priority.
    
    - **sudo**: Linux administrator group
    - **default**: default Linux user group
    - **administrators**: Windows administrator group. Administrators have full access to the desktop and can make any required changes except for forbidden operations.
    - **users**: standard Windows user group. Standard users can use most software programs and change system settings that do not affect other users.
  --resources.[N].attach_desktops.desktops.[N].user_id
    optional    string    body    User ID.
  --resources.[N].attach_desktops.desktops.[N].user_name
    optional    string    body    User to whom a desktop belongs. After a desktop is assigned, the user can log in to the desktop. Only letters, digits, hyphens (-), and underscores (_) are allowed. When the domain type is **LITE_AD**, the value contains 1 to 20 characters starting with a letter. When the domain type is **LOCAL_AD**, the value contains 1 to 32 characters starting with a letter or digit. A Windows desktop username can contain a maximum of 20 characters, and a Linux desktop username can contain a maximum of 32 characters. The username cannot be the same as the name of the assigned desktop. This parameter is mandatory when **attach_user_infos** is left blank. **attach_user_infos** has a higher priority.
  --resources.[N].attach_desktops.encrypt_type
    optional    string    body    Encryption type.
    - **KEEP**: original encryption state retained
    - **UNENCRYPTED**: not encrypted
    - **ENCRYPTED**: encrypted (**kms_id** needs to be uploaded at the same time)
  --resources.[N].attach_desktops.image_id
    optional    string    body    Template ID: This parameter is mandatory only when the image needs to be changed.
  --resources.[N].attach_desktops.image_type
    optional    string    body    Image type. This parameter is mandatory only when the image needs to be changed.
  --resources.[N].attach_desktops.kms_id
    optional    string    body    Key ID. This parameter is mandatory when **encrypt_type** is set to **ENCRYPTED**.
  --resources.[N].create_desktop_pool.authorized_objects.[N].created_at
    optional    string    body    Creation time.
  --resources.[N].create_desktop_pool.authorized_objects.[N].domain
    optional    string    body    Domain name of the user/user group.
  --resources.[N].create_desktop_pool.authorized_objects.[N].object_id
    optional    string    body    User ID or user group ID.
  --resources.[N].create_desktop_pool.authorized_objects.[N].object_name
    optional    string    body    Username or user group name.
  --resources.[N].create_desktop_pool.authorized_objects.[N].object_type
    optional    string    body    Enumeration of bound object types.
    
    - USER: user
    - USER_GROUP: user group
  --resources.[N].create_desktop_pool.authorized_objects.[N].user_group
    optional    string    body    Specifies the user permission group to which the desktop user belongs.
    
    - sudo: Linux administrator group.
    - default: Default Linux user group.
    - administrators: Windows administrator group. Administrators have full access to the desktop and can make any required changes except for forbidden operations.
    - users: Standard Windows user group. Standard users can use most software programs and change system settings that do not affect other users.
  --resources.[N].create_desktop_pool.autoscale_policy.auto_isolation_enable
    optional    boolean    body    Automatic fault isolation switch.
  --resources.[N].create_desktop_pool.autoscale_policy.auto_isolation_max_num
    optional    integer    body    Maximum number of desktops that can be automatically isolated. The default value is **1000**.
  --resources.[N].create_desktop_pool.autoscale_policy.autoscale_type
    optional    string    body    Auto scaling type. The options are as follows: ACCESS_CREATED: created during access; AUTO_CREATED: auto scaling.
  --resources.[N].create_desktop_pool.autoscale_policy.idle_retention_duration
    optional    integer    body    Idle desktop reservation duration, in minutes.
  --resources.[N].create_desktop_pool.autoscale_policy.max_auto_created
    optional    integer    body    Maximum number of desktops that can be automatically created.
  --resources.[N].create_desktop_pool.autoscale_policy.min_idle
    optional    integer    body    Number of reserved idle desktops.
  --resources.[N].create_desktop_pool.autoscale_policy.min_retention
    optional    integer    body    Minimum number of desktops.
  --resources.[N].create_desktop_pool.autoscale_policy.once_auto_created
    optional    integer    body    Number of desktops that can be automatically created at a time. (deprecated)
  --resources.[N].create_desktop_pool.availability_zone
    optional    string    body    AZ. Desktops are created in the specified AZ.
  --resources.[N].create_desktop_pool.data_volumes.[N].id
    optional    string    body    Specifies the IDs of the disks to be operated in batches.
  --resources.[N].create_desktop_pool.data_volumes.[N].iops
    optional    integer    body    Number of read/write operations performed by an EVS disk per second.
  --resources.[N].create_desktop_pool.data_volumes.[N].kms_id
    optional    string    body    KMS key ID.
  --resources.[N].create_desktop_pool.data_volumes.[N].resource_spec_code
    optional    string    body    Specifications.
  --resources.[N].create_desktop_pool.data_volumes.[N].size
    optional    integer    body    Disk capacity in GB.
  --resources.[N].create_desktop_pool.data_volumes.[N].throughput
    optional    integer    body    Amount of data read from and written to an EVS disk per second.
  --resources.[N].create_desktop_pool.data_volumes.[N].type
    optional    string    body    Desktop data disk type, which must be the same as the disk type provided by the system.
    - SAS: High I/O;
    - SSD: Ultra-high I/O
  --resources.[N].create_desktop_pool.description
    optional    string    body    Desktop pool description.
  --resources.[N].create_desktop_pool.desktop_name_policy_id
    optional    string    body    Policy ID, which is used to specify the desktop name generation policy.
  --resources.[N].create_desktop_pool.disconnected_retention_period
    optional    integer    body    Number of minutes within which the binding relationship between a user and a desktop is retained when the dynamic pool desktop is disconnected. After the binding relationship times out, the user is automatically unbound.
  --resources.[N].create_desktop_pool.domain
    optional    string    body    Domain assigned to the desktop.
  --resources.[N].create_desktop_pool.enable_autoscale
    optional    boolean    body    Specifies whether to enable auto scaling for the desktop pool. The value **false** indicates that auto scaling is disabled, and the value **true** indicates that auto scaling is enabled.
  --resources.[N].create_desktop_pool.enterprise_project_id
    optional    string    body    Enterprise project ID, which is **0** by default.
  --resources.[N].create_desktop_pool.flavor_id
    optional    string    body    Product specification ID.
  --resources.[N].create_desktop_pool.image_id
    optional    string    body    Image ID. This parameter is used together with **product_id** for creating desktops using custom images.
  --resources.[N].create_desktop_pool.image_type
    optional    string    body    Specifies the image type. The default value is **private**.
    
    - private: Private image.
    - gold: Public image.
  --resources.[N].create_desktop_pool.name
    optional    string    body    Desktop pool name, which must be unique. The desktop name can contain 1 to 64 characters, including uppercase letters, lowercase letters, digits, and hyphens (-).
  --resources.[N].create_desktop_pool.ou_name
    optional    string    body    OU name, which is used for connecting to the AD. An OU must be created in the AD in advance.
  --resources.[N].create_desktop_pool.product_id
    optional    string    body    Package ID.
  --resources.[N].create_desktop_pool.root_volume.id
    optional    string    body    Specifies the IDs of the disks to be operated in batches.
  --resources.[N].create_desktop_pool.root_volume.iops
    optional    integer    body    Number of read/write operations performed by an EVS disk per second.
  --resources.[N].create_desktop_pool.root_volume.kms_id
    optional    string    body    KMS key ID.
  --resources.[N].create_desktop_pool.root_volume.resource_spec_code
    optional    string    body    Specifications.
  --resources.[N].create_desktop_pool.root_volume.size
    optional    integer    body    Disk capacity in GB.
  --resources.[N].create_desktop_pool.root_volume.throughput
    optional    integer    body    Amount of data read from and written to an EVS disk per second.
  --resources.[N].create_desktop_pool.root_volume.type
    optional    string    body    Desktop data disk type, which must be the same as the disk type provided by the system.
    - SAS: High I/O;
    - SSD: Ultra-high I/O
  --resources.[N].create_desktop_pool.security_groups.[N].id
    optional    string    body    Security group ID.
  --resources.[N].create_desktop_pool.size
    optional    integer    body    Desktop pool size: number of desktops to be created in the current desktop pool.
  --resources.[N].create_desktop_pool.subnet_ids.[N]
    optional    array<string>    body    ID of the subnet used for creating a desktop.
  --resources.[N].create_desktop_pool.tags.[N].key
    optional    string    body    Key of a tag, which cannot be empty and can contain a maximum of 128 Unicode characters. A key can contain letters, digits, spaces, and special characters (_.:=+-@), but cannot start or end with a space or start with **_sys_**.
  --resources.[N].create_desktop_pool.tags.[N].value
    optional    string    body    Value of a tag, which can contain a maximum of 43 Unicode characters. A value can contain letters, digits, spaces, and special characters (_.:=+-@), but cannot start or end with a space.
  --resources.[N].create_desktop_pool.type
    optional    string    body    Desktop pool type. The options are **DYNAMIC** (dynamic pool) and **STATIC** (static pool).
  --resources.[N].create_desktop_pool.user_reset_policy.enable
    optional    boolean    body    Switch.
  --resources.[N].create_desktop_pool.user_reset_policy.reset_count_per_day
    optional    integer    body    Number of automatic retries per day. The number of resets is updated at 00:00 every day.
  --resources.[N].create_desktop_pool.vpc_id
    optional    string    body    Specifies the VPC ID when the desktop is created.
  --resources.[N].create_desktops.apply_shared_vpc_dedicated_param.address
    optional    string    body    Shared VPC Direct Connect address specified by the tenant.
  --resources.[N].create_desktops.apply_shared_vpc_dedicated_param.availability_zone.[N]
    optional    array<string>    body    AZ used for subscribing to service resources. By default, two AZs are randomly used.
  --resources.[N].create_desktops.apply_shared_vpc_dedicated_param.port
    optional    integer    body    Shared VPC Direct Connect address port specified by the tenant.
  --resources.[N].create_desktops.availability_zone
    optional    string    body    AZ. Desktops are created in the specified AZ.
  --resources.[N].create_desktops.buy_type
    optional    string    body    Purchase option on the console. The default value is **custom**.
    
    - **speed**: quick purchase
    - **custom**: custom purchase
  --resources.[N].create_desktops.data_volumes.[N].iops
    optional    integer    body    Number of read/write operations performed by an EVS disk per second.
  --resources.[N].create_desktops.data_volumes.[N].kms_id
    optional    string    body    KMS key ID, which is used to encrypt the created disk.
  --resources.[N].create_desktops.data_volumes.[N].size
    optional    integer    body    Disk capacity in GB. The system disk size ranges from 80 to 32760, and the data disk size ranges from 10 to 32760. The value must be a multiple of 10.
  --resources.[N].create_desktops.data_volumes.[N].throughput
    optional    integer    body    Amount of data read from and written to an EVS disk per second.
  --resources.[N].create_desktops.data_volumes.[N].type
    optional    string    body    Desktop data disk type, which must be the same as the disk type provided by the system.
    
    - **SAS**: high I/O
    - **SSD**: ultra-high I/O
    - **GPSSD**: general-purpose SSD
  --resources.[N].create_desktops.desktop_ips.[N]
    optional    array<string>    body    IP addresses assigned to the desktop. The value ranges from 0 to 100.
  --resources.[N].create_desktops.desktop_name
    optional    string    body    This parameter is used together with **size**. If **size** is set to **1**, this parameter indicates the desktop name, which consists of 1 to 15 characters. If **size** is set to a value greater than **1**, this parameter indicates the desktop name prefix, which consists of 1 to 13 characters.
  --resources.[N].create_desktops.desktop_name_policy_id
    optional    string    body    Policy ID, which is used to specify the desktop name generation policy. If a desktop name is specified, the specified desktop name is used preferentially.
  --resources.[N].create_desktops.desktop_type
    optional    string    body    Specifies the cloud desktop type.
    - DEDICATED: dedicated desktop for a single user.
    - SHARED: Multiple users share the desktop.
  --resources.[N].create_desktops.desktops.[N].computer_name
    optional    string    body    Desktop name, which must be unique. The desktop name can contain 1 to 15 characters in letters, digits, and hyphens (-). It must start with a letter or digit and cannot end with a hyphen (-).
  --resources.[N].create_desktops.desktops.[N].copy_volume_desktop_id
    optional    string    body    ID of the desktop whose data disk needs to be copied. If this parameter is specified, **copy_volume_ids** cannot be empty.
  --resources.[N].create_desktops.desktops.[N].copy_volume_ids.[N]
    optional    array<string>    body    List of IDs of the data disks that need to be copied. If this parameter is specified, **copy_volume_desktop_id** cannot be empty, and the disks must belong to the desktop.
  --resources.[N].create_desktops.desktops.[N].desktop_name_prefix
    optional    string    body    Desktop name prefix. This parameter takes effect when **computer_name** is not specified.
  --resources.[N].create_desktops.desktops.[N].domain
    optional    string    body    Domain to which the user belongs.
  --resources.[N].create_desktops.desktops.[N].if_delete_old_desktop
    optional    boolean    body    Whether to delete the old desktop that is billed on a pay-per-use basis. If this parameter is set to **true**, the old desktop is deleted after the new desktop is provisioned and the disk is copied.
  --resources.[N].create_desktops.desktops.[N].os_host_name
    optional    string    body    Computer name in the OS.
  --resources.[N].create_desktops.desktops.[N].user_email
    optional    string    body    Valid user email. After a desktop is created, the system informs users through emails.
  --resources.[N].create_desktops.desktops.[N].user_group
    optional    string    body    User group to which the desktop user belongs.
    
    - sudo: Linux administrator group.
    - default: Default Linux user group.
    - administrators: Windows administrator group. Administrators have full access to the desktop and can make any required changes except for forbidden operations.
    - users: standard Windows user group. Standard users can use most software programs and change system settings that do not affect other users.
  --resources.[N].create_desktops.desktops.[N].user_name
    optional    string    body    User to whom a desktop belongs. After a desktop is created, the user can log in to the desktop. Only letters, digits, hyphens (-), and underscores (_) are allowed. When the domain type is **LITE_AD**, the value contains 1 to 20 characters starting with a letter. When the domain type is **LOCAL_AD**, the value contains 1 to 32 characters starting with a letter or digit. A Windows desktop username can contain a maximum of 20 characters, and a Linux desktop username can contain a maximum of 32 characters.
  --resources.[N].create_desktops.desktops.[N].user_phone
    optional    string    body    Mobile number of a valid user.
  --resources.[N].create_desktops.domain
    optional    string    body    Domain assigned to the desktop.
  --resources.[N].create_desktops.eip.bandwidth_size
    optional    integer    body    Bandwidth size.
  --resources.[N].create_desktops.eip.charge_mode
    optional    string    body    EIP bandwidth billing mode.
    - **TRAFFIC**: billed by traffic.
    - **BANDWIDTH**: billed by bandwidth.
  --resources.[N].create_desktops.eip.id
    optional    string    body    ID of the EIP bound to the desktop. If this parameter is specified, the EIP is preferentially bound.
  --resources.[N].create_desktops.eip.type
    optional    string    body    EIP type.
  --resources.[N].create_desktops.email_notification
    optional    boolean    body    Whether to send an email to notify the desktop user after a desktop is created. The default value is **true**.
  --resources.[N].create_desktops.enterprise_project_id
    optional    string    body    Enterprise project ID, which is **0** by default.
  --resources.[N].create_desktops.hour_package_offering_id
    optional    string    body    Offering ID of an hourly desktop package.
  --resources.[N].create_desktops.hour_package_product_id
    optional    string    body    Hourly desktop package ID.
  --resources.[N].create_desktops.if_mount_old_desktop_disk
    optional    boolean    body    Whether to mount the disk of the old desktop as a data disk when a new desktop is provisioned.
  --resources.[N].create_desktops.image_id
    optional    string    body    Image ID. This parameter is used together with **product_id** for creating desktops using custom images.
  --resources.[N].create_desktops.image_type
    optional    string    body    Image type. The default value is **private**.
    
    - private: a private image
    - gold: a public image
  --resources.[N].create_desktops.nics.[N].subnet_id
    optional    string    body    ID of the subnet on which the NIC works.
  --resources.[N].create_desktops.ou_name
    optional    string    body    OU name, which is used for connecting to the AD. An OU must be created in the AD in advance.
  --resources.[N].create_desktops.product_id
    optional    string    body    Package ID.
  --resources.[N].create_desktops.root_volume.iops
    optional    integer    body    Number of read/write operations performed by an EVS disk per second.
  --resources.[N].create_desktops.root_volume.kms_id
    optional    string    body    KMS key ID, which is used to encrypt the created disk.
  --resources.[N].create_desktops.root_volume.size
    optional    integer    body    Disk capacity in GB. The system disk size ranges from 80 to 32760, and the data disk size ranges from 10 to 32760. The value must be a multiple of 10.
  --resources.[N].create_desktops.root_volume.throughput
    optional    integer    body    Amount of data read from and written to an EVS disk per second.
  --resources.[N].create_desktops.root_volume.type
    optional    string    body    Desktop data disk type, which must be the same as the disk type provided by the system.
    
    - **SAS**: high I/O
    - **SSD**: ultra-high I/O
    - **GPSSD**: general-purpose SSD
  --resources.[N].create_desktops.security_groups.[N].id
    optional    string    body    Security group ID.
  --resources.[N].create_desktops.size
    optional    integer    body    Number of desktops that are not assigned to users. This parameter cannot be used together with **desktops**. It is used together with **desktop_name**.
  --resources.[N].create_desktops.tags.[N].key
    optional    string    body    Key of a tag, which cannot be empty and can contain a maximum of 128 Unicode characters. A key can contain letters, digits, spaces, and special characters (_.:=+-@), but cannot start or end with a space or start with **_sys_**.
  --resources.[N].create_desktops.tags.[N].value
    optional    string    body    Value of a tag, which can contain a maximum of 43 Unicode characters. A value can contain letters, digits, spaces, and special characters (_.:=+-@), but cannot start or end with a space.
  --resources.[N].create_exclusive_hosts.apply_desktop_quantity
    optional    integer    body    Number of desktops to be added.
  --resources.[N].create_exclusive_hosts.availability_zone
    optional    string    body    AZ.
  --resources.[N].create_exclusive_hosts.enterprise_project_id
    optional    string    body    Enterprise project ID, which is **0** by default.
  --resources.[N].create_exclusive_hosts.image_volumes.[N].iops
    optional    integer    body    Number of read/write operations performed by an EVS disk per second.
  --resources.[N].create_exclusive_hosts.image_volumes.[N].kms_id
    optional    string    body    KMS key ID, which is used to encrypt the created disk.
  --resources.[N].create_exclusive_hosts.image_volumes.[N].size
    optional    integer    body    Disk capacity in GB. The system disk size ranges from 80 to 32760, and the data disk size ranges from 10 to 32760. The value must be a multiple of 10.
  --resources.[N].create_exclusive_hosts.image_volumes.[N].throughput
    optional    integer    body    Amount of data read from and written to an EVS disk per second.
  --resources.[N].create_exclusive_hosts.image_volumes.[N].type
    optional    string    body    Desktop data disk type, which must be the same as the disk type provided by the system.
    
    - **SAS**: high I/O
    - **SSD**: ultra-high I/O
    - **GPSSD**: general-purpose SSD
  --resources.[N].create_exclusive_hosts.memory_volumes.[N].iops
    optional    integer    body    Number of read/write operations performed by an EVS disk per second.
  --resources.[N].create_exclusive_hosts.memory_volumes.[N].kms_id
    optional    string    body    KMS key ID, which is used to encrypt the created disk.
  --resources.[N].create_exclusive_hosts.memory_volumes.[N].size
    optional    integer    body    Disk capacity in GB. The system disk size ranges from 80 to 32760, and the data disk size ranges from 10 to 32760. The value must be a multiple of 10.
  --resources.[N].create_exclusive_hosts.memory_volumes.[N].throughput
    optional    integer    body    Amount of data read from and written to an EVS disk per second.
  --resources.[N].create_exclusive_hosts.memory_volumes.[N].type
    optional    string    body    Desktop data disk type, which must be the same as the disk type provided by the system.
    
    - **SAS**: high I/O
    - **SSD**: ultra-high I/O
    - **GPSSD**: general-purpose SSD
  --resources.[N].create_exclusive_hosts.name
    optional    string    body    Name.
  --resources.[N].create_exclusive_hosts.product_id
    optional    string    body    Product package ID.
  --resources.[N].create_exclusive_hosts.quantity
    optional    integer    body    Purchase quantity.
  --resources.[N].create_exclusive_hosts.resize_exclusive_lites.enterprise_project_id
    optional    string    body    Enterprise project ID, which is **0** by default.
  --resources.[N].create_exclusive_hosts.resize_exclusive_lites.new_quantity
    optional    integer    body    Number of desktops after capacity expansion.
  --resources.[N].create_exclusive_hosts.resize_exclusive_lites.product_id
    optional    string    body    Product package ID.
  --resources.[N].create_exclusive_hosts.subnet_id
    optional    string    body    Subnet ID.
  --resources.[N].create_exclusive_hosts.vpc_id
    optional    string    body    VPC ID.
  --resources.[N].expand_desktop_pool.pool_id
    optional    string    body    ID of the desktop pool to be expanded.
  --resources.[N].expand_desktop_pool.size
    optional    integer    body    Expands the desktop pool capacity.
  --resources.[N].is_auto_renew
    optional    integer    body    Whether auto-renewal is enabled.
  --resources.[N].period_num
    optional    integer    body    Number of subscription periods.
  --resources.[N].period_type
    optional    integer    body    Mandatory. There are multiple subscription period options: **2**: monthly; **3**: yearly; **4**: hourly (only for bandwidth add-on packages); **5**: absolute time (for supplemented resources such as EVS disks attached to ECSs); **6**: once-off (**chargingMode** set to **1**)
  --resources.[N].rebuild_desktops.delay_time
    optional    integer    body    Time reserved for users to save data during immediate recomposing (unit: minute).
  --resources.[N].rebuild_desktops.desktop_ids.[N]
    optional    array<string>    body    Desktop IDs.
  --resources.[N].rebuild_desktops.encrypt_type
    optional    string    body    Encryption type.
    - **KEEP**: original encryption state retained
    - **UNENCRYPTED**: not encrypted
    - **ENCRYPTED**: encrypted (**kms_id** needs to be uploaded at the same time)
  --resources.[N].rebuild_desktops.enterprise_project_id
    optional    string    body    Enterprise project ID, which is **0** by default.
  --resources.[N].rebuild_desktops.handle_type
    optional    string    body    Processing type.
    - **ONLY_FOR_EXPAND**: only added desktops
    - **FOR_EXPAND_AND_IDLE**: added and idle desktops
    - **FOR_EXPAND_AND_ALL**: added and existing desktops
  --resources.[N].rebuild_desktops.image_id
    optional    string    body    Template ID.
  --resources.[N].rebuild_desktops.image_type
    optional    string    body    Image type.
    - **gold**: public image
    - **private**: private image
    - **market**: KooGallery image
  --resources.[N].rebuild_desktops.kms_id
    optional    string    body    Key ID. This parameter is mandatory when **encrypt_type** is set to **ENCRYPTED**.
  --resources.[N].rebuild_desktops.message
    optional    string    body    Message sent to the user when a system disk recomposing task is delivered.
  --resources.[N].rebuild_desktops.order_id
    optional    string    body    Order ID, which is used to recompose the system disk of a yearly/monthly-billed desktop. This parameter is mandatory when billed images are used.
  --resources.[N].rebuild_desktops.os_type
    optional    string    body    OS type.
  --resources.[N].resize_exclusive_lites.enterprise_project_id
    optional    string    body    Enterprise project ID, which is **0** by default.
  --resources.[N].resize_exclusive_lites.new_quantity
    optional    integer    body    Number of desktops after capacity expansion.
  --resources.[N].resize_exclusive_lites.product_id
    optional    string    body    Product package ID.
  --resources.[N].subscribe_user_sharer.user_sharer_sku
    optional    string    body    User collaboration resource SKU code.
  --resources.[N].subscribe_user_sharer.users.[N].user_id
    optional    string    body    User ID.
  --resources.[N].subscribe_user_sharer.users.[N].user_name
    optional    string    body    Username.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace CreateOrder --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace CreateOrder --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "agency_urn": "string",
    "enterprise_project_id": "string",
    "extend_param": {
      "is_auto_pay": "string"
    },
    "resources": [
      {
        "add_volumes": {
          "desktop_id": "string",
          "volumes": [
            {
              "iops": 0,
              "kms_id": "string",
              "size": 0,
              "throughput": 0,
              "type": "string"
            }
          ]
        },
        "apply_desktops_internet": {
          "bandwidth_size": 0,
          "count": 0,
          "desktop_ids": [
            {}
          ],
          "eip_charge_mode": "TRAFFIC",
          "eip_type": "string"
        },
        "apply_subnet_bandwidth": {
          "bandwidth_name": "string",
          "bandwidth_size": 0,
          "charge_mode": "string",
          "enterprise_project_id": "string",
          "subnet_id": "string"
        },
        "attach_desktops": {
          "desktop_name_policy_id": "string",
          "desktops": [
            {
              "attach_user_infos": [
                {
                  "domain": "string",
                  "type": "USER",
                  "user_group": "string",
                  "user_id": "string",
                  "user_name": "string"
                }
              ],
              "computer_name": "string",
              "desktop_id": "string",
              "is_clear_data": true,
              "user_email": "string",
              "user_group": "string",
              "user_id": "string",
              "user_name": "string"
            }
          ],
          "encrypt_type": "KEEP",
          "image_id": "string",
          "image_type": "string",
          "kms_id": "string"
        },
        "create_desktop_pool": {
          "authorized_objects": [
            {
              "created_at": "string",
              "domain": "string",
              "object_id": "string",
              "object_name": "string",
              "object_type": "USER",
              "user_group": "string"
            }
          ],
          "autoscale_policy": {
            "auto_isolation_enable": true,
            "auto_isolation_max_num": 0,
            "autoscale_type": "ACCESS_CREATED",
            "idle_retention_duration": 0,
            "max_auto_created": 0,
            "min_idle": 0,
            "min_retention": 0,
            "once_auto_created": 0
          },
          "availability_zone": "string",
          "data_volumes": [
            {
              "id": "string",
              "iops": 0,
              "kms_id": "string",
              "resource_spec_code": "string",
              "size": 0,
              "throughput": 0,
              "type": "string"
            }
          ],
          "description": "string",
          "desktop_name_policy_id": "string",
          "disconnected_retention_period": 0,
          "domain": "string",
          "enable_autoscale": true,
          "enterprise_project_id": "string",
          "flavor_id": "string",
          "image_id": "string",
          "image_type": "string",
          "name": "string",
          "ou_name": "string",
          "product_id": "string",
          "root_volume": {
            "id": "string",
            "iops": 0,
            "kms_id": "string",
            "resource_spec_code": "string",
            "size": 0,
            "throughput": 0,
            "type": "string"
          },
          "security_groups": [
            {
              "id": "string"
            }
          ],
          "size": 0,
          "subnet_ids": [
            {}
          ],
          "tags": [
            {
              "key": "string",
              "value": "string"
            }
          ],
          "type": "DYNAMIC",
          "user_reset_policy": {
            "enable": true,
            "reset_count_per_day": 0
          },
          "vpc_id": "string"
        },
        "create_desktops": {
          "apply_shared_vpc_dedicated_param": {
            "address": "string",
            "availability_zone": [
              {}
            ],
            "port": 0
          },
          "availability_zone": "string",
          "buy_type": "string",
          "data_volumes": [
            {
              "iops": 0,
              "kms_id": "string",
              "size": 0,
              "throughput": 0,
              "type": "string"
            }
          ],
          "desktop_ips": [
            {}
          ],
          "desktop_name": "string",
          "desktop_name_policy_id": "string",
          "desktop_type": "DEDICATED",
          "desktops": [
            {
              "computer_name": "string",
              "copy_volume_desktop_id": "string",
              "copy_volume_ids": [
                {}
              ],
              "desktop_name_prefix": "string",
              "domain": "string",
              "if_delete_old_desktop": true,
              "os_host_name": "string",
              "user_email": "string",
              "user_group": "string",
              "user_name": "string",
              "user_phone": "string"
            }
          ],
          "domain": "string",
          "eip": {
            "bandwidth_size": 0,
            "charge_mode": "TRAFFIC",
            "id": "string",
            "type": "string"
          },
          "email_notification": true,
          "enterprise_project_id": "string",
          "hour_package_offering_id": "string",
          "hour_package_product_id": "string",
          "if_mount_old_desktop_disk": true,
          "image_id": "string",
          "image_type": "string",
          "nics": [
            {
              "subnet_id": "string"
            }
          ],
          "ou_name": "string",
          "product_id": "string",
          "root_volume": {
            "iops": 0,
            "kms_id": "string",
            "size": 0,
            "throughput": 0,
            "type": "string"
          },
          "security_groups": [
            {
              "id": "string"
            }
          ],
          "size": 0,
          "tags": [
            {
              "key": "string",
              "value": "string"
            }
          ]
        },
        "create_exclusive_hosts": {
          "apply_desktop_quantity": 2,
          "availability_zone": "cn-north-7c",
          "enterprise_project_id": "string",
          "image_volumes": [
            {
              "iops": 0,
              "kms_id": "string",
              "size": 0,
              "throughput": 0,
              "type": "string"
            }
          ],
          "memory_volumes": [
            {
              "iops": 0,
              "kms_id": "string",
              "size": 0,
              "throughput": 0,
              "type": "string"
            }
          ],
          "name": "host",
          "product_id": "string",
          "quantity": 2,
          "resize_exclusive_lites": {
            "enterprise_project_id": "string",
            "new_quantity": 0,
            "product_id": "string"
          },
          "subnet_id": "string",
          "vpc_id": "string"
        },
        "expand_desktop_pool": {
          "pool_id": "string",
          "size": 0
        },
        "is_auto_renew": 0,
        "period_num": 0,
        "period_type": 0,
        "rebuild_desktops": {
          "delay_time": 0,
          "desktop_ids": [
            {}
          ],
          "encrypt_type": "KEEP",
          "enterprise_project_id": "string",
          "handle_type": "string",
          "image_id": "string",
          "image_type": "string",
          "kms_id": "string",
          "message": "string",
          "order_id": "string",
          "os_type": "string"
        },
        "resize_exclusive_lites": {
          "enterprise_project_id": "string",
          "new_quantity": 0,
          "product_id": "string"
        },
        "subscribe_user_sharer": {
          "user_sharer_sku": "string",
          "users": [
            {
              "user_id": "string",
              "user_name": "string"
            }
          ]
        }
      }
    ],
    "type": "28f61af50fc9452aa0ed5ea25c3cc3d3"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace CreateOrder --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  order_id
    string    Order ID, which is returned when an order is successfully placed.
  job_id
    string    Task ID, which is returned when an order is successfully placed.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "order_id": "CS2108102036B2CAI"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
