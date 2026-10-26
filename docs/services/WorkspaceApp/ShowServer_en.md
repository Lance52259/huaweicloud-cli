# ShowServer

Queries whether the data of this API in the specified server is the same as that queried by **list**.

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `GET /v1/{{project_id}}/app-servers/{{server_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --server_id
    required    string    path    Unique ID of a server.
```

## Examples

```bash
hcloud WorkspaceApp ShowServer --cli-profile=profileName --project_id=value --server_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Unique ID of an APS instance.
  name
    string    Server.
  machine_name
    string    Computer Name.
  description
    string    Description.
  server_group_id
    string    Server group ID.
  flavor.id
    string    Specifies the flavor ID of the server.
  flavor.links.[N].rel
    string    Shortcut link marker name.
  flavor.links.[N].hrel
    string    Specifies the corresponding shortcut link.
  status
    string    Instance statuses
    * `UNREGISTER` - Not ready
    * `REGISTERED` - Ready state
    * `MAINTAINING`: being maintained
    * `FREEZE` - Frozen
    * `STOPPED` - Stop
    * `NONE` - Abnormal status.
  create_time
    string    Time when the server is created.
  update_time
    string    Updated.
  image_id
    string    Image ID.
  availability_zone
    string    Server Availability Zone.
  domain
    string    Domain.
  ou_name
    string    Organization Name.
  sid
    string    SID of the instance.
  instance_id
    string    Instance ID.
  os_version
    string    Server System Version.
  os_type
    string    Specifies the OS type. Currently, only Windows is supported.
    - Linux
    - Windows
    - Other.
  order_id
    string    Order ID of a duration-based product.
  maintain_status
    boolean    Server maintenance status.
    - **true**: in maintenance
    - **false**: not in maintenance
  scaling_auto_create
    boolean    Instance automatically created by the service when an auto scaling policy is configured.
    - **true**: created through auto scaling
    - **false**: created not through auto scaling
  job_id
    string    ID of the job executed last time.
  job_type
    string    Task type:
    **CREATE_SERVER**: creating a server
    **DELETE_SERVER**: deleting a server
    **UPDATE_FREEZE_STATUS**: changing the server freezing status
    **CREATE_SERVER_IMAGE**: creating an image
    **REINSTALL_OS**: reinstalling the OS
    **CHANGE_SERVER_IMAGE**: replacing an image
    **REJOIN_DOMAIN**: rejoining the domain
    **MIGRATE_SERVER**: migrating a server
    **UPGRADE_ACCESS_AGENT**: upgrading the HDA
    **UPDATE_SERVER_TSVI**: updating a virtual session IP
    **SCHEDULED_TASK**: performing a scheduled task
    **COLLECT_HDA_LOG**: collecting HDA logs
    **COLLECT_APS_LOG**: collecting application streaming server logs
    **CREATE_SERVER_SNAPSHOT**: creating a server snapshot
    **DELETE_SERVER_SNAPSHOT**: deleting a server snapshot
    **RESTORE_SERVER_SNAPSHOT**: restoring a server snapshot
    **BATCH_INSTALL_APP**: installing applications in batches
  job_status
    string    Task status:
    **WAITING**: waiting for execution
    **RUNNING**: running
    **SUCCESS**: completed
    **FAILED**: failed
  job_time
    string    Time when a job is executed last time.
  resource_pool_id
    string    Specifies the resource pool ID.
  resource_pool_type
    string    Resource pool type. Options:
    - **private**: private resource pool
    - **public**: working resource pool
  host_id
    string    Specifies the DeH ID.
  id
    string    Unique ID of an APS instance.
  name
    string    Server.
  machine_name
    string    Computer Name.
  description
    string    Description.
  server_group_id
    string    Server group ID.
  flavor.id
    string    Specifies the flavor ID of the server.
  flavor.links.[N].rel
    string    Shortcut link marker name.
  flavor.links.[N].hrel
    string    Specifies the corresponding shortcut link.
  status
    string    Instance statuses
    * `UNREGISTER` - Not ready
    * `REGISTERED` - Ready state
    * `MAINTAINING`: being maintained
    * `FREEZE` - Frozen
    * `STOPPED` - Stop
    * `NONE` - Abnormal status.
  create_time
    string    Time when the server is created.
  update_time
    string    Updated.
  image_id
    string    Image ID.
  availability_zone
    string    Server Availability Zone.
  domain
    string    Domain.
  ou_name
    string    Organization Name.
  sid
    string    SID of the instance.
  instance_id
    string    Instance ID.
  os_version
    string    Server System Version.
  os_type
    string    Specifies the OS type. Currently, only Windows is supported.
    - Linux
    - Windows
    - Other.
  order_id
    string    Order ID of a duration-based product.
  maintain_status
    boolean    Server maintenance status.
    - **true**: in maintenance
    - **false**: not in maintenance
  scaling_auto_create
    boolean    Instance automatically created by the service when an auto scaling policy is configured.
    - **true**: created through auto scaling
    - **false**: created not through auto scaling
  job_id
    string    ID of the job executed last time.
  job_type
    string    Task type:
    **CREATE_SERVER**: creating a server
    **DELETE_SERVER**: deleting a server
    **UPDATE_FREEZE_STATUS**: changing the server freezing status
    **CREATE_SERVER_IMAGE**: creating an image
    **REINSTALL_OS**: reinstalling the OS
    **CHANGE_SERVER_IMAGE**: replacing an image
    **REJOIN_DOMAIN**: rejoining the domain
    **MIGRATE_SERVER**: migrating a server
    **UPGRADE_ACCESS_AGENT**: upgrading the HDA
    **UPDATE_SERVER_TSVI**: updating a virtual session IP
    **SCHEDULED_TASK**: performing a scheduled task
    **COLLECT_HDA_LOG**: collecting HDA logs
    **COLLECT_APS_LOG**: collecting application streaming server logs
    **CREATE_SERVER_SNAPSHOT**: creating a server snapshot
    **DELETE_SERVER_SNAPSHOT**: deleting a server snapshot
    **RESTORE_SERVER_SNAPSHOT**: restoring a server snapshot
    **BATCH_INSTALL_APP**: installing applications in batches
  job_status
    string    Task status:
    **WAITING**: waiting for execution
    **RUNNING**: running
    **SUCCESS**: completed
    **FAILED**: failed
  job_time
    string    Time when a job is executed last time.
  resource_pool_id
    string    Specifies the resource pool ID.
  resource_pool_type
    string    Resource pool type. Options:
    - **private**: private resource pool
    - **public**: working resource pool
  host_id
    string    Specifies the DeH ID.
  server_group_name
    string    ECS group name.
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
  metadata.{*}
    string    [ECS metadata.
    
    > 
    
    1. charging_mode
    Cloud server billing mode.
    
    **0**: pay-per-use (postpaid)
    **1**: yearly/monthly (prepaid) **2**: spot price
    
    2. metering.order_id
    Order ID of a yearly/monthly cloud server.
    
    3. metering.product_id
    Product ID of a yearly/monthly cloud server.
    
    4. vpc_id
    ID of the VPC where the cloud server is located.
    
    5. EcmResStatus
    Cloud server freezing status.
    
    - **normal**: The cloud server is not frozen.
    - **freeze**: The cloud server is frozen.
    
    > When a cloud server is frozen or unfrozen, this field is automatically added and mandatory.
    
    6. metering.image_id
    Image ID corresponding to the cloud server OS.
    
    7.  metering.imagetype
    Image type. Options:
    
    - **gold**: public image
    - **private**: private image
    - **shared**: shared image
    
    8. metering.resourcespeccode
    Resource specifications of the cloud server.
    
    9. image_name
    Image name corresponding to the cloud server OS.
    
    10. os_bit
    OS architecture, 32-bit or 64-bit.
    
    11. lockCheckEndpoint
    Callback URL for checking whether ECS locking is valid.
    
    - If ECS locking is valid, the ECS is locked.
    - If ECS locking is invalid, the invalid locks are deleted.
    
    12. lockSource
    Source service of ECS. Order locking (**ORDER**).
    
    13. lockSourceId
    Source ID of an ECS lock. If **lockSource** is set to **ORDER**, **lockSourceId** is the order ID.
    
    14. lockScene
    ECS lock type.
    
    - Pay-per-use is changed to yearly/monthly (**TO_PERIOD_LOCK**).
    
    15. virtual_env_type
    
    - If a VM is created using an iOS image, the value of **virtual_env_type** is **IsoImage**.
    - If a VM is created using a non-iOS image, **virtual_env_type** is not added to the VM created in versions later than 19.5.0. VMs of earlier versions may return **FusionCompute** for **virtual_env_type**.
    
    > **virtual_env_type** cannot be added, deleted, or modified by users.
    
    16. metering.resourcetype
    Resource type of the cloud server.
    
    17. os_type
    OS type. The value can be **Linux** or **Windows**.
    
    18. cascaded.instance_extrainfo
    Extended information about VMs in the system.
    
    19. __support_agent_list
    Whether cloud servers support Host Security Service (HSS) and host monitoring.
    
    - **hss**: HSS
    - **ces**: host monitoring
    
    20. agency_name
    Agency name.
    
    An agency is created by a tenant administrator on Identity and Access Management (IAM) to provide temporary credentials for ECSs to access cloud services.](tag:HW)
    [ECS metadata.
    
    > 
    
    1. vpc_id
    ID of the VPC where the cloud server is located.
    
    2. EcmResStatus
    Cloud server freezing status.
    
    - **normal**: The cloud server is not frozen.
    - **freeze**: The cloud server is frozen.
    
    > When a cloud server is frozen or unfrozen, this field is automatically added and mandatory.
    
    3. metering.image_id
    Image ID corresponding to the cloud server OS.
    
    4.  metering.imagetype
    Image type. Options:
    
    - **gold**: public image
    - **private**: private image
    - **shared**: shared image
    
    5. metering.resourcespeccode
    Resource specifications of the cloud server.
    
    6. image_name
    Image name corresponding to the cloud server OS.
    
    7. os_bit
    OS architecture, 32-bit or 64-bit.
    
    8. lockCheckEndpoint
    Callback URL for checking whether ECS locking is valid.
    
    - If ECS locking is valid, the ECS is locked.
    - If ECS locking is invalid, the invalid locks are deleted.
    
    9. lockSource
    Source service of ECS.
    
    10. lockSourceId
    Source ID of an ECS lock.
    
    11. lockScene
    ECS lock type.
    
    12. virtual_env_type
    
    - If a VM is created using an iOS image, the value of **virtual_env_type** is **IsoImage**.
    - If a VM is created using a non-iOS image, **virtual_env_type** is not added to the VM created in versions later than 19.5.0. VMs of earlier versions may return **FusionCompute** for **virtual_env_type**.
    
    > **virtual_env_type** cannot be added, deleted, or modified by users.
    
    13. metering.resourcetype
    Resource type of the cloud server.
    
    14. os_type
    OS type. The value can be **Linux** or **Windows**.
    
    15. cascaded.instance_extrainfo
    Extended information about VMs in the system.
    
    16. __support_agent_list
    Whether cloud servers support Host Security Service (HSS) and host monitoring.
    
    - **hss**: HSS
    - **ces**: host monitoring
    
    27. agency_name
    Agency name.
    
    An agency is created by a tenant administrator on Identity and Access Management (IAM) to provide temporary credentials for ECSs to access cloud services.](tag:HCS)
  session_count
    integer    Sessions.
  vm_status
    string    Stable status of completing an operation.
    **BUILD**: The application streaming server instance is being created and in a status before it runs.
    **BUILD_FAIL**: Failed to create an application streaming server instance.
    **REBOOT**: The instance is being restarted.
    **HARD_REBOOT**: The instance is being force restarted.
    **REBUILD**: The instance is being rebuilt.
    **REBUILD_FAIL**: Failed to rebuild the instance.
    **MIGRATING**: The instance is being live migrated.
    **RESIZE**: The instance has received a specifications modification request and has started to perform the modification.
    **ACTIVE**: The instance is running properly.
    **SHUTOFF**: The instance has been properly stopped.
    **REVERT_RESIZE**: The instance is rolling back for resizing.
    **VERIFY_RESIZE**: The instance is verifying the new size.
    **ERROR**: The instance is abnormal.
    **DELETING**: The instance is being deleted.
    **FREEZE**: The instance is frozen.
    **BUILD_IMAGE**: The image is being generated.
    **BUILD_SNAPSHOT**: The snapshot is being generated.
    **RESTORE_SNAPSHOT**: The snapshot is being restored.
    **NULL**: Not set.
  task_status
    string    Server task status.
    **scheduling**: The instance is being created and scheduled.
    **block_device_mapping**: The instance is being created, and disks are being prepared.
    **networking**: The instance is being created, and network resources are being prepared.
    **spawning**: The instance is being created internally.
    **rebooting**: The instance is being restarted.
    **reboot_pending**: The command for restarting the instance is being delivered.
    **reboot_started**: The instance is being restarted internally.
    **rebooting_hard**: The instance is being force restarted.
    **reboot_pending_hard**: The command for force restarting the instance is being delivered.
    **reboot_started_hard**: The instance is being force restarted internally.
    **rebuilding**: The instance is being rebuilt.
    **rebuild_fail**: Failed to rebuild the instance.
    **updating_tsvi**: The virtual session IP address of the instance is being updated.
    **updating_tsvi_failed**: Failed to update the virtual session IP address of the instance.
    **rebuild_block_device_mapping**: The instance is being rebuilt, and disks are being prepared.
    **rebuild_spawning**: The instance is being rebuilt internally.
    **migrating**: The instance is being live migrated.
    **resize_prep**: The instance specifications are being adjusted.
    **resize_migrating**: The instance specifications are being adjusted and the migration is in progress.
    **resize_migrated**: The instance specifications are being adjusted and the migration has been completed.
    **resize_finish**: The instance specifications have been adjusted.
    **resize_reverting**: The instance specifications are being rolled back.
    **powering-off**: The instance is being stopped.
    **powering-on**: The instance is being started.
    **deleting**: The instance is being deleted.
    **source_locking**: The resource is being locked.
    **rejoining_domain**: The instance is rejoining a domain again.
    **delete_failed**: The instance failed to be deleted.
    **upgrading_access_agent**: The instance is upgrading AccessAgent.
    **upgrad_access_agent_fail**: The instance failed to upgrade AccessAgent.
    **upgrad_access_agent_success**: The instance has upgraded AccessAgent successfully.
    **updating_sid**: The instance is being created and is waiting for SID update.
    **migrate_failed**: The instance failed to be migrated.
    **build_image**: The image is being generated.
    **build_snapshot**: The snapshot is being generated.
    **restore_snapshot**: The snapshot is being restored.
    **installing_app**: The application is being installed in silent mode.
    **install_app_failed**: Application installation failed.
    **null**: Not set.
  freeze.[N].effect
    integer    Expected result of freezing or unfreezing the cloud service:
    
    **1**: Resources are frozen but can be released. (After resources are frozen, the user can manually delete or release the resources and delete the data.)
    
    **2**: Resources are frozen and cannot be released. (After resources are frozen, the user cannot manually delete or release the resources or delete the data. After the resources are unfrozen, the user can delete or modify their data.)
    
    **3**: Resources are frozen and cannot be renewed. (After resources are frozen, they cannot be renewed until they are unfrozen.)
    
    - The parameter **effect** is used together with the parameter **status** (**1**: freezing; **0**: unfreezing).
    
    - If this parameter is left empty, the default value is **1**, when the cloud service APIs must be compatible with existing APIs.
    
    - Note: Cloud service operations and APIs are restricted by **status** and **effect**, not by **scene**, which is used for tips and API error codes on the console.
  freeze.[N].scene
    string    Updates a cloud service scenario. Options: **ARREAR** (default): Service is in arrears, including yearly/monthly resource expiration and pay-per-use billing failure. **POLICE**: Service is frozen due to public security. **ILLEGAL**: Service is frozen due to violation of laws and regulations. **VERIFY**: Service is frozen because the user has not completed real-name authentication. **PARTNER**: Service is frozen by partners (their customer resources).
  host_address.[N]
    array<string>    Server Network Information.
  enterprise_project_id
    string    Enterprise project ID. This parameter is returned only for enterprise projects.
  tags.[N].key
    string    Key. The value can contain a maximum of 128 Unicode characters.
    1. It can contain UTF-8 letters, digits, spaces, and the following characters: _ . : = + - @
    2. The value cannot start or end with a space.
  tags.[N].value
    string    Value. Each value can contain a maximum of 255 Unicode characters.
    The value can contain UTF-8 letters, digits, spaces, or the following special characters: _ . : = + - @
  addresses.{*}.[N].addr
    string    IP address information.
  addresses.{*}.[N].version
    string    IP address type:
    **4**: IPv4
    **6**: IPv6
  addresses.{*}.[N].OS-EXT-IPS-MAC:mac_addr
    string    MAC address.
  addresses.{*}.[N].OS-EXT-IPS:port_id
    string    ID of the port bound to the IP address.
  addresses.{*}.[N].OS-EXT-IPS:type
    string    IP address assignment mode. The value is a case-insensitive string.
    **fixed**: private IP address
    **floating**: floating IP address
  root_volume.encrypt_flag
    string    Whether the disk is encrypted. **1** indicates yes and **0** indicates no.
  root_volume.kms_key
    string    Key that is transferred when the disk is encrypted.
  root_volume.key_alias
    string    Key that is transferred when the disk is encrypted.
  root_volume.type
    string    Disk type. For details about how to obtain available disk types, see parameter **ListVolumeType**. Options:
    **ESSD**: Extreme SSD
    **SSD**: Ultra-high I/O
    **GPSSD**: General-purpose SSD
    **SAS**: High I/O
    **SATA**: Common I/O
  root_volume.size
    integer    Disk capacity (GB).
  root_volume.kms_grant_id
    string    Authorization ID when the disk is encrypted.
  root_volume.device
    string    Mount directory.
  root_volume.id
    string    Unique ID of the disk table.
  root_volume.volume_id
    string    Disk ID.
  root_volume.cluster_id
    string    ID of the dedicated distributed storage pool.
  data_volumes.[N].encrypt_flag
    string    Whether the disk is encrypted. **1** indicates yes and **0** indicates no.
  data_volumes.[N].kms_key
    string    Key that is transferred when the disk is encrypted.
  data_volumes.[N].key_alias
    string    Key that is transferred when the disk is encrypted.
  data_volumes.[N].type
    string    Disk type. For details about how to obtain available disk types, see parameter **ListVolumeType**. Options:
    **ESSD**: Extreme SSD
    **SSD**: Ultra-high I/O
    **GPSSD**: General-purpose SSD
    **SAS**: High I/O
    **SATA**: Common I/O
  data_volumes.[N].size
    integer    Disk capacity (GB).
  data_volumes.[N].kms_grant_id
    string    Authorization ID when the disk is encrypted.
  data_volumes.[N].device
    string    Mount directory.
  data_volumes.[N].id
    string    Unique ID of the disk table.
  data_volumes.[N].volume_id
    string    Disk ID.
  data_volumes.[N].cluster_id
    string    ID of the dedicated distributed storage pool.
  security_groups.[N].id
    string    Security group ID.
  security_groups.[N].name
    string    Security group name.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "addresses": {
    "additionalProp1": [
      {
        "OS-EXT-IPS-MAC:mac_addr": "C8-XX-XX-XX-XX-57",
        "OS-EXT-IPS:port_id": "4b5fe243-2f5f-4c68-9eb2-8af3a5366666",
        "OS-EXT-IPS:type": "fixed",
        "addr": "127.*.*.1",
        "version": 4
      }
    ],
    "additionalProp2": [
      {
        "OS-EXT-IPS-MAC:mac_addr": "C8-XX-XX-XX-XX-57",
        "OS-EXT-IPS:port_id": "4b5fe243-2f5f-4c68-9eb2-8af3a5366666",
        "OS-EXT-IPS:type": "fixed",
        "addr": "127.*.*.1",
        "version": 4
      }
    ],
    "additionalProp3": [
      {
        "OS-EXT-IPS-MAC:mac_addr": "C8-XX-XX-XX-XX-57",
        "OS-EXT-IPS:port_id": "4b5fe243-2f5f-4c68-9eb2-8af3a5366666",
        "OS-EXT-IPS:type": "fixed",
        "addr": "127.*.*.1",
        "version": 4
      }
    ]
  },
  "availability_zone": "",
  "create_time": "2022-03-07T10:40:43.858Z",
  "data_volumes": [
    {
      "cluster_id": "c950ee97-587c-4f24-8a74-3367e3da570f",
      "device": "\tmp\test",
      "encrypt_flag": 0,
      "id": "sdfasdf123-123asdfxxxxxxx-213adf",
      "key_alias": "ADDJFKLJEWKLRJWKR4...",
      "kms_grant_id": "adf123-123fgasdfxxxx-123sadasdf",
      "kms_key": "HJSADFHJKQWERVSADFSADF...",
      "size": 10,
      "type": "SSD",
      "volume_id": "3213-df1234adsfxxxxxx-asdfsadf"
    }
  ],
  "description": "Test server.",
  "domain": "china.test.com",
  "enterprise_project_id": "0",
  "flavor": {
    "id": "asdfjkl-2131f-xxx-123123",
    "links": [
      {
        "hrel": "",
        "rel": ""
      }
    ]
  },
  "freeze": [
    {
      "effect": 1,
      "scene": "ARREAR"
    }
  ],
  "host_address": [
    {
      "OS-EXT-IPS-MAC:mac_addr": "C8-XX-XX-XX-XX-57",
      "OS-EXT-IPS:port_id": "4b5fe243-2f5f-4c68-9eb2-8af3a5366666",
      "OS-EXT-IPS:type": "fixed",
      "addr": "127.*.*.1",
      "subnet_id": "0785eeba-bfbb-4da3-94f9-d311c792e875",
      "tenant_type": "tenant",
      "version": 4,
      "vpc_id": "3bb2b656-0b79-4975-b870-a407f19038bb"
    }
  ],
  "host_id": "cc5279d6-xxxx-xx-xxx-b87a97cf02af",
  "id": "222xx-xxxsdfsadf-xxx",
  "image_id": "xxx-xxx-xxx-xx",
  "instance_id": "cc5279d6-xxxx-xx-xxx-b87a97cf02af",
  "job_id": "437415807337627690",
  "job_status": "WAITING",
  "job_time": "2022-03-07T10:40:43.858Z",
  "job_type": "CREATE_SERVER",
  "machine_name": "testy-xxxxx01-china.test.com",
  "maintain_status": false,
  "metadata": {
    "charging_mode": 0
  },
  "name": "Testing server",
  "order_id": "sdf2312-dfxxxx-sdfasdf-xxss",
  "os_type": "Windows",
  "os_version": "",
  "ou_name": "wksappusers",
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
  "resource_pool_id": "cc5279d6-xxxx-xx-xxx-b87a97cf02af",
  "resource_pool_type": "public",
  "root_volume": {
    "cluster_id": "c950ee97-587c-4f24-8a74-3367e3da570f",
    "device": "\tmp\test",
    "encrypt_flag": 0,
    "id": "sdfasdf123-123asdfxxxxxxx-213adf",
    "key_alias": "ADDJFKLJEWKLRJWKR4...",
    "kms_grant_id": "adf123-123fgasdfxxxx-123sadasdf",
    "kms_key": "HJSADFHJKQWERVSADFSADF...",
    "size": 10,
    "type": "SSD",
    "volume_id": "3213-df1234adsfxxxxxx-asdfsadf"
  },
  "scaling_auto_create": false,
  "security_groups": [
    {
      "id": "30789daf-e1c7-40ae-a3bc-11c84a8e5bb8",
      "name": ""
    }
  ],
  "server_group_id": "11111xx-xxxsdfsadf-xxxxxxx",
  "server_group_name": "APS test server group",
  "session_count": 10,
  "sid": "cc5279d6-xxxx-xx-xxx-b87a97cf02af",
  "status": "UNREGISTER",
  "tags": [
    {
      "key": "demo01",
      "value": "01"
    }
  ],
  "task_status": "scheduling",
  "update_time": "2022-03-07T10:40:43.858Z",
  "vm_status": "BUILD"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
