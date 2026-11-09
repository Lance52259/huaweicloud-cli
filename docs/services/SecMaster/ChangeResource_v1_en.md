# ChangeResource

This API is used to update a resource based on its attribute changes. The update works on only changed columns.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/workspaces/{{workspace_id}}/sa/resources/{{id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    required    string    header    **Definition**
    Language. Reference value: **zh-cn** or **en-us**.
    **Constraints**
    N/A
    **Range**
    **zh-cn**: Chinese environment
    **en-us**: English environment
    **Default Value**
    N/A
  --id
    required    string    path    Unique ID of the resource.
  --workspace_id
    required    string    path    **Definition**
    Workspace ID.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --data_object.environment.domain_id
    required    string    body    This field is used for resources on Huawei Cloud only. It specifies the resource owner.
  --data_object.environment.idc_name
    required    string    body    This field is used for OCA only. It specifies the on-premises data center name.
  --data_object.environment.vendor_name
    required    string    body    This field is used for OCA only. It specifies the asset probes or asset provider.
  --data_object.environment.vendor_type
    required    string    body    Environment provider.
  --data_object.id
    required    string    body    Resource ID.
  --data_object.name
    required    string    body    Resource name.
  --data_object.provider
    required    string    body    Resource source. The cloud service name (cloud services) or specific on-premises data center (IDC) name is provided.
  --data_object.type
    required    string    body    Resource type, such as ECS, VPC, EVS, IP address, and URL.
  --data_object.checksum
    optional    string    body    Resource checksum.
  --data_object.created
    optional    string    body    Resource creation time.
  --data_object.department.id
    optional    string    body    ID of the department the resource belongs to. If this parameter is not specified, the default value is used.
  --data_object.department.name
    optional    string    body    Department of the resource.
  --data_object.environment.ep_id
    optional    string    body    This parameter is only used for resources on Huawei Cloud. It specifies the ID of the enterprise project to which the resource belongs.
  --data_object.environment.ep_name
    optional    string    body    This parameter is only used for resources on Huawei Cloud. It specifies the name of the enterprise project to which the resource belongs.
  --data_object.environment.idc_id
    optional    string    body    This field is used for OCA only. It specifies the on-premises data center ID.
  --data_object.environment.project_id
    optional    string    body    This parameter is only used for resources on Huawei Cloud. It specifies the resource ownership. For global services, the default value is null.
  --data_object.environment.region_id
    optional    string    body    This parameter is only used for resources on Huawei Cloud. It specifies the resource ownership. For global services, the value is "global".
  --data_object.governance_user.name
    optional    string    body    Name of the resource governance owner. If this parameter is left blank, ignore it. If this parameter does not exist, create it.
  --data_object.governance_user.type
    optional    string    body    Resource governance owner type.
  --data_object.level
    optional    integer    body    **0**: test; **1**: general; **2**: key resource
  --data_object.properties.hwc_domain.audit_status
    optional    string    body    Domain name ownership validation status.
    **Range**:
    **NONAUDIT**: Ownership is not validated.
    **SUCCEED**: Ownership is validated.
    **FAILED**: Ownership validation failed.
    **AUDITING**: The ownership validation request is being reviewed.
  --data_object.properties.hwc_domain.audit_unpass_reason
    optional    string    body    Causes of domain name ownership validation failure.
  --data_object.properties.hwc_domain.contact.[N].address
    optional    string    body    Address.
  --data_object.properties.hwc_domain.contact.[N].city
    optional    string    body    City.
  --data_object.properties.hwc_domain.contact.[N].contact_name
    optional    string    body    Contact person.
  --data_object.properties.hwc_domain.contact.[N].email
    optional    string    body    Email address.
  --data_object.properties.hwc_domain.contact.[N].phone_num
    optional    string    body    Contact phone number.
  --data_object.properties.hwc_domain.contact.[N].province
    optional    string    body    Province.
  --data_object.properties.hwc_domain.contact.[N].register
    optional    string    body    Domain name owner.
  --data_object.properties.hwc_domain.contact.[N].zip_code
    optional    string    body    Postal code.
  --data_object.properties.hwc_domain.credential_id
    optional    string    body    Certificate No.
  --data_object.properties.hwc_domain.credential_type
    optional    string    body    Certificate type.
  --data_object.properties.hwc_domain.domain_name
    optional    string    body    Domain name.
  --data_object.properties.hwc_domain.expire_date
    optional    string    body    Domain name expiration time, for example, 2023-01-10.
  --data_object.properties.hwc_domain.name_server.[N]
    optional    array<string>    body    DNS server list.
  --data_object.properties.hwc_domain.privacy_protection
    optional    string    body    Whether to enable privacy protection.
  --data_object.properties.hwc_domain.reg_type
    optional    string    body    Registration type.
    **Range**:
    **PERSONAL**: individual
    **COMPANY**: enterprise
  --data_object.properties.hwc_domain.registrar
    optional    string    body    Domain name registrar.
  --data_object.properties.hwc_domain.status
    optional    string    body    DNS status.
  --data_object.properties.hwc_domain.transfer_status
    optional    string    body    Ownership status.
  --data_object.properties.hwc_ecs.addresses.[N].addr
    optional    string    body    IP address.
  --data_object.properties.hwc_ecs.addresses.[N].mac_addr
    optional    string    body    MAC address.
  --data_object.properties.hwc_ecs.addresses.[N].port_id
    optional    string    body    ID of the port corresponding to the IP address.
  --data_object.properties.hwc_ecs.addresses.[N].type
    optional    string    body    IP address type.
    - **fixed**: private IP addresses
    - **floating**: floating IP addresses
  --data_object.properties.hwc_ecs.addresses.[N].version
    optional    string    body    IP address version.
    - **4**: IPv4 addresses
    - **6**: IPv6 addresses
  --data_object.properties.hwc_ecs.addresses.[N].vpc_id
    optional    string    body    ID of the VPC that the ECS belongs to.
  --data_object.properties.hwc_ecs.availability_zone
    optional    string    body    Name of the AZ where the ECS is deployed.
  --data_object.properties.hwc_ecs.created
    optional    string    body    The time when the ECS was created.
    Example time format: 2019-05-22T03:19:19Z
  --data_object.properties.hwc_ecs.description
    optional    string    body    ECS description.
  --data_object.properties.hwc_ecs.enterprise_project_id
    optional    string    body    ID of the enterprise project that the ECS belongs to.
  --data_object.properties.hwc_ecs.flavor.disk
    optional    string    body    System disk size in the ECS flavor. The value **0** indicates that the disk size is not limited.
  --data_object.properties.hwc_ecs.flavor.id
    optional    string    body    ECS flavor ID.
  --data_object.properties.hwc_ecs.flavor.name
    optional    string    body    ECS flavor name.
  --data_object.properties.hwc_ecs.flavor.ram
    optional    string    body    Memory size (MB) in the ECS flavor.
  --data_object.properties.hwc_ecs.flavor.vcpus
    optional    string    body    Number of vCPUs in the ECS flavor.
  --data_object.properties.hwc_ecs.host_id
    optional    string    body    ID of the host where the ECS is deployed.
  --data_object.properties.hwc_ecs.host_name
    optional    string    body    Name of the host where the ECS is deployed.
  --data_object.properties.hwc_ecs.host_status
    optional    string    body    Status of the host accommodating the ECS.
    **UP**: The service is normal.
    **UNKNOWN**: The status is unknown.
    **DOWN**: The service is abnormal.
    **MAINTENANCE**: The service is in maintenance state.
    **Null**: The ECS does not have host information.
  --data_object.properties.hwc_ecs.hypervisor.csd_hypervisor
    optional    string    body    Reserved attribute.
  --data_object.properties.hwc_ecs.hypervisor.hypervisor_type
    optional    string    body    Virtualization type.
  --data_object.properties.hwc_ecs.id
    optional    string    body    ECS ID, in UUID format.
  --data_object.properties.hwc_ecs.key_name
    optional    string    body    Name of the key pair used for the ECS.
  --data_object.properties.hwc_ecs.locked
    optional    boolean    body    Whether the ECS is locked.
    - **true**: locked
    - **false**: not locked
  --data_object.properties.hwc_ecs.metadata.agency_name
    optional    string    body    Name of the agency.
    An agency is created by a tenant administrator on Identity and Access Management (IAM) to provide temporary credentials for the ECS service to access cloud servers.
  --data_object.properties.hwc_ecs.metadata.image_id
    optional    string    body    Image ID of the ECS.
  --data_object.properties.hwc_ecs.metadata.image_name
    optional    string    body    Image name corresponding to the cloud server OS.
  --data_object.properties.hwc_ecs.metadata.image_type
    optional    string    body    Image class. The following classes are supported:
    - **gold**: public images
    - **private**: private images
    - **shared**: shared images
  --data_object.properties.hwc_ecs.metadata.os_bit
    optional    string    body    OS architecture, 32-bit or 64-bit.
  --data_object.properties.hwc_ecs.metadata.os_type
    optional    string    body    OS type. The value can be **Linux** or **Windows**.
  --data_object.properties.hwc_ecs.metadata.resource_spec_code
    optional    string    body    Resource specifications of the cloud server.
  --data_object.properties.hwc_ecs.metadata.resource_type
    optional    string    body    Resource type of the cloud server.
    **1**: The resource type is ECS.
  --data_object.properties.hwc_ecs.metadata.vpc_id
    optional    string    body    ID of the VPC where the cloud server is located.
  --data_object.properties.hwc_ecs.name
    optional    string    body    ECS name.
  --data_object.properties.hwc_ecs.project_id
    optional    string    body    ID of the project that the ECS belongs to, in UUID format.
  --data_object.properties.hwc_ecs.protected_status
    optional    string    body    HSS status. The value can be **OPEN** or **CLOSE**.
  --data_object.properties.hwc_ecs.scheduler_hints.dedicated_host_id.[N]
    optional    array<string>    body    Dedicated host ID.
    Note:
    A DeH ID takes effect only when **tenancy** is set to **dedicated**.
  --data_object.properties.hwc_ecs.scheduler_hints.group.[N]
    optional    array<string>    body    ECS group ID, in UUID format.
    You can obtain the BMS group ID from the console or by calling the API for querying ECS groups.
  --data_object.properties.hwc_ecs.scheduler_hints.tenancy.[N]
    optional    array<string>    body    It means users can create ECSs on a dedicated or shared host.
    The value of this parameter can be **shared** or **dedicated**.
  --data_object.properties.hwc_ecs.security_groups.[N].id
    optional    string    body    Security group ID.
  --data_object.properties.hwc_ecs.security_groups.[N].name
    optional    string    body    Security group name or UUID.
  --data_object.properties.hwc_ecs.status
    optional    string    body    ECS status.
    **Range**:
    **ACTIVE**, **BUILD**, **ERROR**, **HARD_REBOOT**, **MIGRATING**, **REBOOT**, **REBUILD**, **RESIZE**, **REVERT_RESIZE**, **SHUTOFF**, **VERIFY_RESIZE**, and **DELETED**.
  --data_object.properties.hwc_ecs.updated
    optional    string    body    The last time the ECS was updated, for example, time when it was started, stopped, or restarted.
    Example time format: 2019-05-22T03:30:52Z
  --data_object.properties.hwc_ecs.user_id
    optional    string    body    ID of the account used to create the ECS, in UUID format.
  --data_object.properties.hwc_ecs.volumes_attached.[N].boot_index
    optional    string    body    EVS disk boot sequence.
    0 indicates the system disk.
    Non-zero values indicate data disks.
  --data_object.properties.hwc_ecs.volumes_attached.[N].delete_on_termination
    optional    string    body    Whether to delete the disk when deleting the ECS.
    **true**: Yes
    **false**: No
  --data_object.properties.hwc_ecs.volumes_attached.[N].device
    optional    string    body    Drive letter where the EVS disk is attacked to.
  --data_object.properties.hwc_ecs.volumes_attached.[N].id
    optional    string    body    Disk ID, in UUID format.
  --data_object.properties.hwc_eip.alias
    optional    string    body    EIP name.
  --data_object.properties.hwc_eip.allow_share_bandwidth_types.[N]
    optional    array<string>    body    Types of the shared bandwidth that an EIP can be added to. If this parameter is left blank, the EIP cannot be added to any shared bandwidth.
    EIPs can be added only to the shared bandwidth of these types.
  --data_object.properties.hwc_eip.associate_instance_id
    optional    string    body    ID of the instance the EIP is bound to.
  --data_object.properties.hwc_eip.associate_instance_type
    optional    string    body    Type of the instance the EIP is bound to.
    **Range**:
    PORT
    NATGW
    ELB
    ELBV1
    VPN
    null
  --data_object.properties.hwc_eip.bandwidth.id
    optional    string    body    Bandwidth ID.
  --data_object.properties.hwc_eip.bandwidth.name
    optional    string    body    Bandwidth name.
  --data_object.properties.hwc_eip.bandwidth.share_type
    optional    string    body    Bandwidth type. The bandwidth can be shared or dedicated.
    **Range**:
    **PER**: dedicated bandwidth
    **WHOLE**: shared bandwidth
    IPv6 addresses do not support bandwidth whose type is **WHOLE**.
  --data_object.properties.hwc_eip.bandwidth.size
    optional    integer    body    Bandwidth size.
    Value range: 5 Mbit/s to 2,000 Mbit/s by default.
  --data_object.properties.hwc_eip.created_at
    optional    string    body    UTC time when the resource was created.
    Format: yyyy-MM-ddTHH:mm:ssZ
  --data_object.properties.hwc_eip.description
    optional    string    body    EIP Information.
  --data_object.properties.hwc_eip.enterprise_project_id
    optional    string    body    Enterprise project ID.
  --data_object.properties.hwc_eip.id
    optional    string    body    ID of the EIP. It uniquely identifies the EIP.
  --data_object.properties.hwc_eip.ip_version
    optional    integer    body    IP address version.
    **Range**:
    **4**: Ipv4 addresses.
    **6**: IPv6 addresses.
  --data_object.properties.hwc_eip.lock_status
    optional    string    body    Frozen status of an EIP.
    Metadata type is required. The EIP can be frozen due to arrears or public security issues.
    **Range**:
    police
    locked
  --data_object.properties.hwc_eip.project_id
    optional    string    body    Project ID.
  --data_object.properties.hwc_eip.protected_status
    optional    string    body    Anti-DDoS or CFW enabling status. The value can be **OPEN** or **CLOSE**.
  --data_object.properties.hwc_eip.public_border_group
    optional    string    body    Whether the resource is in a central region or an edge site.
    The value can be **center** or an edge site name.
    **Constraints**: Only EIPs that are in the same region or site as this resource can be associated.
  --data_object.properties.hwc_eip.public_ip_address
    optional    string    body    EIP or IPv6 port address.
  --data_object.properties.hwc_eip.public_ipv6_address
    optional    string    body    This field is unavailable when IPv4 is used. The value is the obtained EIP when IPv6 is used.
  --data_object.properties.hwc_eip.publicip_pool_id
    optional    string    body    The ID of the network the public IP address belongs to. The value is the network ID returned by **publicip_pool_name**.
  --data_object.properties.hwc_eip.publicip_pool_name
    optional    string    body    Network type of an EIP, including the public EIP pool (for example, 5_bgp or 5_sbgp) and dedicated EIP pool.
  --data_object.properties.hwc_eip.status
    optional    string    body    EIP status.
    **Range**:
    **FREEZED**: frozen
    **BIND_ERROR**: failed to be bound.
    **BINDING**: Binding
    **PENDING_DELETE**: being released
    **PENDING_CREATE**: being created
    **NOTIFYING**: assigning
    **NOTIFY_DELETE**: releasing
    **PENDING_UPDATE**: Updating
    **DOWN**: It has not been bound
    **ACTIVE**: It has been bound.
    **ELB**: It has been bound to an ELB load balancer.
    **VPN**: It has been bound to a VPN.
    ERROR: failed
  --data_object.properties.hwc_eip.tags.[N]
    optional    array<string>    body    Function description: user tag. (Not displayed by default)
  --data_object.properties.hwc_eip.type
    optional    string    body    EIP type.
    Range:
    **EIP**
    **DUALSTACK**
    **DUALSTACK_SUBNET**
  --data_object.properties.hwc_eip.updated_at
    optional    string    body    UTC time when the resource was updated.
    Format: yyyy-MM-ddTHH:mm:ssZ
  --data_object.properties.hwc_eip.vnic.device_id
    optional    string    body    ID of the device that the port belongs to.
  --data_object.properties.hwc_eip.vnic.device_owner
    optional    string    body    Device where the vulnerability was found.
    Value range: Valid devices.
    network:dhcp
    network:VIP_PORT
    network:router_interface_distributed
    network:router_centralized_snat
    The system automatically sets this parameter.
  --data_object.properties.hwc_eip.vnic.instance_id
    optional    string    body    The ID of the instance that the port belongs to, for example, RDS instance ID.
  --data_object.properties.hwc_eip.vnic.instance_type
    optional    string    body    The type of instance the port belongs, for example, RDS.
  --data_object.properties.hwc_eip.vnic.mac
    optional    string    body    MAC address of the port.
  --data_object.properties.hwc_eip.vnic.port_id
    optional    string    body    Port ID.
  --data_object.properties.hwc_eip.vnic.port_profile
    optional    string    body    Port profile.
  --data_object.properties.hwc_eip.vnic.private_ip_address
    optional    string    body    Private IP address.
  --data_object.properties.hwc_eip.vnic.vni
    optional    string    body    VXLAN ID
  --data_object.properties.hwc_eip.vnic.vpc_id
    optional    string    body    VPC ID.
  --data_object.properties.hwc_eip.vnic.vtep
    optional    string    body    VTEP IP
  --data_object.properties.hwc_rds.alias
    optional    string    body    Remarks of the instance.
  --data_object.properties.hwc_rds.associated_with_ddm
    optional    boolean    body    Whether this instance is associated with a DDM instance.
  --data_object.properties.hwc_rds.backup_strategy.keep_days
    optional    integer    body    Backup retention days.
    Value range: 0 to 732. If the value is **0**, the automated backup policy has not been configured or has been disabled. To extend the retention period, contact customer service. Automated backups can be retained for up to 2,562 days.
  --data_object.properties.hwc_rds.backup_strategy.start_time
    optional    string    body    Backup time window. Automated backups will be triggered during the backup time window.
    The current time is the UTC time.
  --data_object.properties.hwc_rds.backup_used_space
    optional    number    body    Used backup space, in GB.
    This field is returned only when you query information about a single RDS for SQL Server DB instance.
  --data_object.properties.hwc_rds.cpu
    optional    string    body    CPU size. For example, **1** indicates 1U.
  --data_object.properties.hwc_rds.created
    optional    string    body    Creation time. The format is yyyy-mm-ddThh:mm:ssZ.
    **T** is the separator between the calendar and the hourly notation of time. **Z** indicates the time zone offset. For example, if the time zone offset is one hour, "+0100" is displayed.
    Note: This parameter is left blank when the instance is being created, but after the instance is created, this is a required field.
  --data_object.properties.hwc_rds.datastore.complete_version
    optional    string    body    Complete database version number. This parameter is returned only when the database engine is PostgreSQL.
  --data_object.properties.hwc_rds.datastore.type
    optional    string    body    DB engine. Its value is case-insensitive and can be:
    MySQL
    PostgreSQL
    SQLServer
  --data_object.properties.hwc_rds.datastore.version
    optional    string    body    Database version.
  --data_object.properties.hwc_rds.db_user_name
    optional    string    body    Default username.
  --data_object.properties.hwc_rds.disk_encryption_id
    optional    string    body    Disk encryption key ID.
  --data_object.properties.hwc_rds.enable_ssl
    optional    boolean    body    Whether SSL is enabled.
    **true**: SSL is enabled.
    **false**: SSL is disabled.
  --data_object.properties.hwc_rds.enterprise_project_id
    optional    string    body    Enterprise project ID.
  --data_object.properties.hwc_rds.expiration_time
    optional    string    body    Instance expiration time. The format is yyyy-mm-ddThh:mm:ssZ.
    This field is returned only in yearly/monthly scenarios.
  --data_object.properties.hwc_rds.flavor_ref
    optional    string    body    Specification code.
  --data_object.properties.hwc_rds.ha.replication_mode
    optional    string    body    Replication mode for the standby instance.
    
    The value cannot be left blank.
    
    For RDS for MySQL, the value is **async** or **semisync**.
    For RDS PostgreSQL instances, the value is **async** or **sync**.
    For RDS for Microsoft SQL Server instances, the value is "sync".
    Note:
    **async**: the asynchronous replication mode.
    **semisync**: the semi-synchronous replication mode.
    **sync**: the synchronous replication.
  --data_object.properties.hwc_rds.id
    optional    string    body    Instance ID.
  --data_object.properties.hwc_rds.maintenance_window
    optional    string    body    Maintenance window in the UTC format.
  --data_object.properties.hwc_rds.max_iops
    optional    integer    body    Maximum IOPS of the instance disk.
    This field is returned only for SQL Server DB instances.
  --data_object.properties.hwc_rds.mem
    optional    string    body    Memory size, in GB.
  --data_object.properties.hwc_rds.name
    optional    string    body    Instance name.
  --data_object.properties.hwc_rds.nodes.[N].availability_zone
    optional    string    body    AZ.
  --data_object.properties.hwc_rds.nodes.[N].id
    optional    string    body    Node ID.
  --data_object.properties.hwc_rds.nodes.[N].name
    optional    string    body    Node name.
  --data_object.properties.hwc_rds.nodes.[N].role
    optional    string    body    Node type. The value can be **master**, **slave**, or **readreplica**, indicating the primary node, standby node, and read replica node, respectively.
  --data_object.properties.hwc_rds.nodes.[N].status
    optional    string    body    Node status.
  --data_object.properties.hwc_rds.port
    optional    integer    body    Database port number.
    An RDS for MySQL instance can use ports 1024 to 65535, excluding 12017 and 33071, which are reserved for RDS system use.
    An RDS for PostgreSQL database can use ports 2100 to 9500.
    An RDS for SQL Server DB instance port is 1433 or any value from 2100 to 9500, excluding 5355 and 5985. For Microsoft SQL Server 2017 Enterprise, Standard, and Web editions, the database port cannot be 5050, 5353, or 5986.
    If this parameter is not specified, the default port is as follows:
    
    RDS for MySQL: 3306
    RDS for PostgreSQL: 5432
    RDS for SQL Server: 1433
  --data_object.properties.hwc_rds.private_dns_names.[N]
    optional    array<string>    body    Private domain names of the instance. After an instance is created, you need to manually apply for a private zone, or the private zone is left blank.
  --data_object.properties.hwc_rds.private_ips.[N]
    optional    array<string>    body    Private IP addresses. An empty string is displayed if no ECSs have been created.
  --data_object.properties.hwc_rds.project_id
    optional    string    body    Project ID.
  --data_object.properties.hwc_rds.protected_status
    optional    string    body    DBSS status. The value can be **OPEN** or **CLOSE**.
  --data_object.properties.hwc_rds.public_ips.[N]
    optional    array<string>    body    Public IP addresses.
  --data_object.properties.hwc_rds.read_only_by_user
    optional    boolean    body    Whether the instance is set to read-only. This parameter is available only to RDS for MySQL.
    **true**: The instance is set to read-only.
    **false**: The instance is not set to read-only.
  --data_object.properties.hwc_rds.region
    optional    string    body    Region where the instance is deployed.
  --data_object.properties.hwc_rds.related_instance.[N].id
    optional    string    body    ID of the associated instance.
  --data_object.properties.hwc_rds.related_instance.[N].type
    optional    string    body    Type of the associated instance.
    **replica_of**: the primary instance.
    - **replica**: read replicas.
  --data_object.properties.hwc_rds.security_group_id
    optional    string    body    Security group ID.
  --data_object.properties.hwc_rds.status
    optional    string    body    Instance status.
    Value range:
    **BUILD**: The instance is being created.
    **ACTIVE**: The instance is running properly.
    **FAILED**: The instance is abnormal.
    **FROZEN**: The instance is frozen.
    **MODIFYING**: The instance is being scaled up.
    **REBOOTING**: The instance is being rebooted.
    **RESTORING**: The instance is being restored.
    **MODIFYING INSTANCE TYPE**: The instance is being changed to primary/standby.
    **SWITCHOVER**: The instance is being switched over.
    **MIGRATING**: The instance is being migrated.
    **BACKING UP**: The instance is being backed up.
    **MODIFYING DATABASE PORT**: The database port is being changed.
    **STORAGE FULL**: The instance disk space is full.
  --data_object.properties.hwc_rds.storage_used_space
    optional    number    body    Used disk space, in GB.
    This field is returned only when you query information about a single RDS for SQL Server DB instance.
  --data_object.properties.hwc_rds.subnet_id
    optional    string    body    Subnet ID.
  --data_object.properties.hwc_rds.switch_strategy
    optional    string    body    Database switchover policy. The value can be **reliability** or **availability**, indicating the reliability first and availability first, respectively.
  --data_object.properties.hwc_rds.tags.[N].key
    optional    string    body    Key. The value can contain a maximum of 128 Unicode characters. The key cannot be empty. The system does not verify the character set of **key** when searching for resources. **key** cannot be empty, an empty string, or spaces. Before using **key**, delete single-byte character (SBC) spaces before and after the value.
  --data_object.properties.hwc_rds.tags.[N].values.[N]
    optional    array<string>    body    List of tag values. Each value can contain a maximum of 255 Unicode characters. Before verifying and using **values**, delete SBC spaces before and after the value.
    The value can be an empty array but cannot be left blank.
    If **values** is left blank, it indicates **any_value** (querying any value). All values of a tag key are in the OR relationship.
  --data_object.properties.hwc_rds.time_zone
    optional    string    body    Time zone.
  --data_object.properties.hwc_rds.type
    optional    string    body    Instance type. **Single**: a single DB instance. **Ha**: primary/standby DB instance. **Replica**: read-only replica. ** Enterprise**: distributed instance (enterprise edition).
  --data_object.properties.hwc_rds.updated
    optional    string    body    Update time. The format is the same as that of the **created** field.
    Note: This parameter is left blank when the instance is being created, but after the instance is created, this is a required field.
  --data_object.properties.hwc_rds.volume.size
    optional    integer    body    Disk size.
  --data_object.properties.hwc_rds.volume.type
    optional    string    body    Disk type.
  --data_object.properties.hwc_rds.vpc_id
    optional    string    body    VPC ID.
  --data_object.properties.hwc_subnet.created_at
    optional    string    body    Time the security group was created.
    Value range: UTC time in the format of yyyy-MM-ddTHH:mm:ss.
  --data_object.properties.hwc_subnet.description
    optional    string    body    Description of the security group.
  --data_object.properties.hwc_subnet.enterprise_project_id
    optional    string    body    ID of the enterprise project that the security group belongs to.
    Value range: 0 to 36 characters in UUID format, with hyphens (-) included. **0** indicates the default enterprise project.
  --data_object.properties.hwc_subnet.id
    optional    string    body    Unique ID of the security group.
  --data_object.properties.hwc_subnet.name
    optional    string    body    Security group name.
  --data_object.properties.hwc_subnet.project_id
    optional    string    body    ID of the project that the security group belongs to.
  --data_object.properties.hwc_subnet.security_group_rules.[N].action
    optional    string    body    Policy for a security group rule to take effect.
    **Range**:
    **allow**: The traffic is allowed.
    **deny**: The traffic is denied.
    Constraints : The default value is **deny**.
  --data_object.properties.hwc_subnet.security_group_rules.[N].created_at
    optional    string    body    Time when the security group rule was created.
    Value range: UTC time in the format of yyyy-MM-ddTHH:mm:ss.
  --data_object.properties.hwc_subnet.security_group_rules.[N].description
    optional    string    body    Description of the security group rule.
  --data_object.properties.hwc_subnet.security_group_rules.[N].direction
    optional    string    body    Security group rule direction.
    **Range**:
    - **ingress**: inbound direction
    -**egress**: outbound direction
  --data_object.properties.hwc_subnet.security_group_rules.[N].ethertype
    optional    string    body    IP address protocol type.
    Value range: **IPv4** and **IPv6**
    Constraints : If this parameter is not specified, the value **IPv4** will be used by default.
  --data_object.properties.hwc_subnet.security_group_rules.[N].id
    optional    string    body    Unique ID of the security group rule.
    Value range: standard UUID with hyphens (-).
  --data_object.properties.hwc_subnet.security_group_rules.[N].multiport
    optional    string    body    Port range.
    Value range: The value can be a single port (80), a port range (1-30), or inconsecutive ports separated by commas (22, 3389, 80).
  --data_object.properties.hwc_subnet.security_group_rules.[N].priority
    optional    integer    body    Priority.
    Value range:1 to 100. **1**: the highest priority.
  --data_object.properties.hwc_subnet.security_group_rules.[N].project_id
    optional    string    body    ID of the project that the security group rule belongs to.
  --data_object.properties.hwc_subnet.security_group_rules.[N].protocol
    optional    string    body    Protocol type.
    Value range: **icmp**, **tcp**, **udp**, **icmpv6**, or an IP protocol number.
    Constraint: If this parameter is left blank, all protocols are supported. If the protocol is **icmpv6**, the IP version must be IPv6. If the protocol is **icmp**, the IP version must be IPv4.
  --data_object.properties.hwc_subnet.security_group_rules.[N].remote_address_group_id
    optional    string    body    Remote address group ID.
    Value range: ID of an existing IP address group.
    Constraints: This parameter is mutually exclusive with **remote_ip_prefix** and **remote_group_id**.
  --data_object.properties.hwc_subnet.security_group_rules.[N].remote_group_id
    optional    string    body    ID of the remote security group.
    Value range: ID of an existing security group.
    Constraints: This parameter is mutually exclusive with **remote_ip_prefix** and **remote_address_group_id**.
  --data_object.properties.hwc_subnet.security_group_rules.[N].remote_ip_prefix
    optional    string    body    Remote IP address.
    When direction is set to **egress**, the value is the IP address of the resources VM accesses.
    When direction is **ingress**, the value is the IP address of the device that accesses the VM.
    Value range: IP address or CIDR block.
    Constraints: This parameter is mutually exclusive with **remote_group_id** and **remote_address_group_id**.
  --data_object.properties.hwc_subnet.security_group_rules.[N].security_group_id
    optional    string    body    The ID of the security group that contains the security rules.
  --data_object.properties.hwc_subnet.security_group_rules.[N].updated_at
    optional    string    body    Time when the security group rule was updated.
    Value range: UTC time in the format of yyyy-MM-ddTHH:mm:ss.
  --data_object.properties.hwc_subnet.updated_at
    optional    string    body    Time the security group was updated.
    Value range: UTC time in the format of yyyy-MM-ddTHH:mm:ss.
  --data_object.properties.hwc_vpc.cidr
    optional    string    body    Available subnets in the VPC.
    **Range**:
    10.0.0.0/8 to 10.255.255.240/28
    172.16.0.0/12 to 172.31.255.240/28
    192.168.0.0/16 to 192.168.255.240/28
    If **cidr** is not specified, the default value is **""**.
    Constraints: The value must be an IPv4 address in CIDR format, for example, 192.168.0.0/16.
  --data_object.properties.hwc_vpc.cloud_resources.[N].resource_count
    optional    integer    body    Number of resources.
  --data_object.properties.hwc_vpc.cloud_resources.[N].resource_type
    optional    string    body    Resource type.
  --data_object.properties.hwc_vpc.created_at
    optional    string    body    Time when the VPC was created.
    Value range: UTC time in the format of yyyy-MM-ddTHH:mm:ss.
  --data_object.properties.hwc_vpc.description
    optional    string    body    VPC description.
  --data_object.properties.hwc_vpc.enterprise_project_id
    optional    string    body    ID of the enterprise project that the VPC belongs to.
    Value range: 0 to 36 characters in UUID format, with hyphens (-) included. **0** indicates the default enterprise project.
  --data_object.properties.hwc_vpc.extend_cidrs.[N]
    optional    array<string>    body    Extended CIDR block of the VPC.
    Constraints: Currently, only IPv4 CIDR blocks are supported.
  --data_object.properties.hwc_vpc.id
    optional    string    body    Unique ID of the VPC.
  --data_object.properties.hwc_vpc.name
    optional    string    body    VPC name.
  --data_object.properties.hwc_vpc.project_id
    optional    string    body    ID of the project to which the VPC belongs.
  --data_object.properties.hwc_vpc.protected_status
    optional    string    body    Whether CFW is enabled or the security group rule is configured. Value: **OPEN** or **CLOSE**.
  --data_object.properties.hwc_vpc.status
    optional    string    body    VPC status.
    **Range**:
    - **PENDING**: creating
    - **ACTIVE**: created
  --data_object.properties.hwc_vpc.tags.[N].key
    optional    string    body    Key. The value can contain a maximum of 128 Unicode characters. The key cannot be empty. The system does not verify the character set of **key** when searching for resources. **key** cannot be empty, an empty string, or spaces. Before using **key**, delete single-byte character (SBC) spaces before and after the value.
  --data_object.properties.hwc_vpc.tags.[N].values.[N]
    optional    array<string>    body    List of tag values. Each value can contain a maximum of 255 Unicode characters. Before verifying and using **values**, delete SBC spaces before and after the value.
    The value can be an empty array but cannot be left blank.
    If **values** is left blank, it indicates **any_value** (querying any value). All values of a tag key are in the OR relationship.
  --data_object.properties.hwc_vpc.updated_at
    optional    string    body    Time when the VPC was updated.
    Value range: UTC time in the format of yyyy-MM-ddTHH:mm:ss.
  --data_object.properties.oca_ip.data_center.city_code
    optional    string    body    City code.
  --data_object.properties.oca_ip.data_center.country_code
    optional    string    body    Country/Region code.
  --data_object.properties.oca_ip.data_center.latitude
    optional    number    body    Latitude.
  --data_object.properties.oca_ip.data_center.longitude
    optional    number    body    Longitude.
  --data_object.properties.oca_ip.extend_properties.device.model
    optional    string    body    Device model.
  --data_object.properties.oca_ip.extend_properties.device.type
    optional    string    body    Device type.
  --data_object.properties.oca_ip.extend_properties.device.vendor.is_xc
    optional    boolean    body    Whether the supplier is an in-house vendor.
  --data_object.properties.oca_ip.extend_properties.device.vendor.name
    optional    string    body    Supplier name.
  --data_object.properties.oca_ip.extend_properties.services.[N].name
    optional    string    body    Application name.
  --data_object.properties.oca_ip.extend_properties.services.[N].port
    optional    integer    body    Port of the application.
  --data_object.properties.oca_ip.extend_properties.services.[N].protocol
    optional    string    body    Protocol.
  --data_object.properties.oca_ip.extend_properties.services.[N].vendor.is_xc
    optional    boolean    body    Whether the supplier is an in-house vendor.
  --data_object.properties.oca_ip.extend_properties.services.[N].vendor.name
    optional    string    body    Supplier name.
  --data_object.properties.oca_ip.extend_properties.services.[N].version
    optional    string    body    Application version.
  --data_object.properties.oca_ip.extend_properties.system.family
    optional    string    body    System type.
  --data_object.properties.oca_ip.extend_properties.system.name
    optional    string    body    System name.
  --data_object.properties.oca_ip.extend_properties.system.vendor.is_xc
    optional    boolean    body    Whether the supplier is an in-house vendor.
  --data_object.properties.oca_ip.extend_properties.system.vendor.name
    optional    string    body    Supplier name.
  --data_object.properties.oca_ip.extend_properties.system.version
    optional    string    body    System version.
  --data_object.properties.oca_ip.important
    optional    string    body    Importance level. **0**: Unimportant. **1**: Important.
  --data_object.properties.oca_ip.mac_addr
    optional    string    body    MAC address.
  --data_object.properties.oca_ip.name
    optional    string    body    Resource name. The default value is the resource value.
  --data_object.properties.oca_ip.network.is_public
    optional    boolean    body    Public or private zone.
    **true**: public zone.
    **false**: private zone.
  --data_object.properties.oca_ip.network.partition
    optional    string    body    Network zone. The value can be **OM**, **PSZ**, or **DMZ**.
  --data_object.properties.oca_ip.network.plane
    optional    string    body    Network plane (special code for on-premises scenarios).
  --data_object.properties.oca_ip.network.vxlan_id
    optional    string    body    Virtual network ID.
  --data_object.properties.oca_ip.relative_value
    optional    string    body    Opposite value. For example, if the IP address is an IPv4 address, the value is **ipv6**.
  --data_object.properties.oca_ip.remark
    optional    string    body    Resource remarks.
  --data_object.properties.oca_ip.server_rack
    optional    string    body    Cabinet.
  --data_object.properties.oca_ip.server_room
    optional    string    body    Equipment rooms.
  --data_object.properties.oca_ip.value
    optional    string    body    Resource value.
  --data_object.properties.oca_ip.version
    optional    string    body    Resource type:
    IPv4 or IPv6.
  --data_object.properties.website.extend_properties.mac_addr
    optional    string    body    MAC address.
  --data_object.properties.website.is_public
    optional    boolean    body    Public or private zone.
    **true**: public zone.
    **false**: private zone.
  --data_object.properties.website.main_domain
    optional    string    body    Primary domain name.
  --data_object.properties.website.name_server.[N]
    optional    array<string>    body    Website server list.
  --data_object.properties.website.protected_status
    optional    string    body    WAF enabling status. The value can be **OPEN** or **CLOSE**.
  --data_object.properties.website.remark
    optional    string    body    Website remarks.
  --data_object.properties.website.value
    optional    string    body    Website URL.
  --data_object.provisioning_state
    optional    string    body    Resource operation status.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SecMaster ChangeResource/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster ChangeResource/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "data_object": {
      "checksum": "138cdaa54a5af5912a7766c2d6d418cab18781dc96cdebd5febe1448444658e5",
      "created": "2022-09-23T10:27:30Z",
      "department": {
        "id": "string",
        "name": "string"
      },
      "environment": {
        "domain_id": "string",
        "ep_id": "string",
        "ep_name": "string",
        "idc_id": "string",
        "idc_name": "string",
        "project_id": "string",
        "region_id": "string",
        "vendor_name": "string",
        "vendor_type": "string"
      },
      "governance_user": {
        "name": "string",
        "type": "string"
      },
      "id": "cae09c05-2e17-4ccb-96a6-b2edeb9f5394",
      "level": 1,
      "name": "ecs-test",
      "properties": {
        "hwc_domain": {
          "audit_status": "string",
          "audit_unpass_reason": "string",
          "contact": [
            {
              "address": "string",
              "city": "string",
              "contact_name": "string",
              "email": "string",
              "phone_num": "string",
              "province": "string",
              "register": "string",
              "zip_code": "string"
            }
          ],
          "credential_id": "string",
          "credential_type": "string",
          "domain_name": "string",
          "expire_date": "string",
          "name_server": [
            {}
          ],
          "privacy_protection": "string",
          "reg_type": "string",
          "registrar": "string",
          "status": "string",
          "transfer_status": "string"
        },
        "hwc_ecs": {
          "addresses": [
            {
              "addr": "string",
              "mac_addr": "string",
              "port_id": "string",
              "type": "string",
              "version": "string",
              "vpc_id": "string"
            }
          ],
          "availability_zone": "string",
          "created": "string",
          "description": "string",
          "enterprise_project_id": "string",
          "flavor": {
            "disk": "string",
            "id": "string",
            "name": "string",
            "ram": "string",
            "vcpus": "string"
          },
          "host_id": "string",
          "host_name": "string",
          "host_status": "string",
          "hypervisor": {
            "csd_hypervisor": "string",
            "hypervisor_type": "string"
          },
          "id": "string",
          "key_name": "string",
          "locked": true,
          "metadata": {
            "agency_name": "string",
            "image_id": "string",
            "image_name": "string",
            "image_type": "string",
            "os_bit": "string",
            "os_type": "string",
            "resource_spec_code": "string",
            "resource_type": "string",
            "vpc_id": "string"
          },
          "name": "string",
          "project_id": "string",
          "protected_status": "string",
          "scheduler_hints": {
            "dedicated_host_id": [
              {}
            ],
            "group": [
              {}
            ],
            "tenancy": [
              {}
            ]
          },
          "security_groups": [
            {
              "id": "string",
              "name": "string"
            }
          ],
          "status": "string",
          "updated": "string",
          "user_id": "string",
          "volumes_attached": [
            {
              "boot_index": "string",
              "delete_on_termination": "string",
              "device": "string",
              "id": "string"
            }
          ]
        },
        "hwc_eip": {
          "alias": "string",
          "allow_share_bandwidth_types": [
            {}
          ],
          "associate_instance_id": "string",
          "associate_instance_type": "string",
          "bandwidth": {
            "id": "string",
            "name": "string",
            "share_type": "string",
            "size": 0
          },
          "created_at": "string",
          "description": "string",
          "enterprise_project_id": "string",
          "id": "string",
          "ip_version": 0,
          "lock_status": "string",
          "project_id": "string",
          "protected_status": "string",
          "public_border_group": "string",
          "public_ip_address": "string",
          "public_ipv6_address": "string",
          "publicip_pool_id": "string",
          "publicip_pool_name": "string",
          "status": "string",
          "tags": [
            {}
          ],
          "type": "string",
          "updated_at": "string",
          "vnic": {
            "device_id": "string",
            "device_owner": "string",
            "instance_id": "string",
            "instance_type": "string",
            "mac": "string",
            "port_id": "string",
            "port_profile": "string",
            "private_ip_address": "string",
            "vni": "string",
            "vpc_id": "string",
            "vtep": "string"
          }
        },
        "hwc_rds": {
          "alias": "string",
          "associated_with_ddm": true,
          "backup_strategy": {
            "keep_days": 0,
            "start_time": "string"
          },
          "backup_used_space": 0,
          "cpu": "string",
          "created": "string",
          "datastore": {
            "complete_version": "string",
            "type": "string",
            "version": "string"
          },
          "db_user_name": "string",
          "disk_encryption_id": "string",
          "enable_ssl": true,
          "enterprise_project_id": "string",
          "expiration_time": "string",
          "flavor_ref": "string",
          "ha": {
            "replication_mode": "string"
          },
          "id": "string",
          "maintenance_window": "string",
          "max_iops": 0,
          "mem": "string",
          "name": "string",
          "nodes": [
            {
              "availability_zone": "string",
              "id": "string",
              "name": "string",
              "role": "string",
              "status": "string"
            }
          ],
          "port": 0,
          "private_dns_names": [
            {}
          ],
          "private_ips": [
            {}
          ],
          "project_id": "string",
          "protected_status": "string",
          "public_ips": [
            {}
          ],
          "read_only_by_user": true,
          "region": "string",
          "related_instance": [
            {
              "id": "string",
              "type": "string"
            }
          ],
          "security_group_id": "string",
          "status": "string",
          "storage_used_space": 0,
          "subnet_id": "string",
          "switch_strategy": "string",
          "tags": [
            {
              "key": "string",
              "values": [
                {}
              ]
            }
          ],
          "time_zone": "string",
          "type": "string",
          "updated": "string",
          "volume": {
            "size": 0,
            "type": "string"
          },
          "vpc_id": "string"
        },
        "hwc_subnet": {
          "created_at": "string",
          "description": "string",
          "enterprise_project_id": "string",
          "id": "string",
          "name": "string",
          "project_id": "string",
          "security_group_rules": [
            {
              "action": "string",
              "created_at": "string",
              "description": "string",
              "direction": "string",
              "ethertype": "string",
              "id": "string",
              "multiport": "string",
              "priority": 0,
              "project_id": "string",
              "protocol": "string",
              "remote_address_group_id": "string",
              "remote_group_id": "string",
              "remote_ip_prefix": "string",
              "security_group_id": "string",
              "updated_at": "string"
            }
          ],
          "updated_at": "string"
        },
        "hwc_vpc": {
          "cidr": "string",
          "cloud_resources": [
            {
              "resource_count": 0,
              "resource_type": "string"
            }
          ],
          "created_at": "string",
          "description": "string",
          "enterprise_project_id": "string",
          "extend_cidrs": [
            {}
          ],
          "id": "string",
          "name": "string",
          "project_id": "string",
          "protected_status": "string",
          "status": "string",
          "tags": [
            {
              "key": "string",
              "values": [
                {}
              ]
            }
          ],
          "updated_at": "string"
        },
        "oca_ip": {
          "data_center": {
            "city_code": "string",
            "country_code": "string",
            "latitude": 0,
            "longitude": 0
          },
          "extend_properties": {
            "device": {
              "model": "string",
              "type": "string",
              "vendor": {
                "is_xc": true,
                "name": "string"
              }
            },
            "services": [
              {
                "name": "string",
                "port": 0,
                "protocol": "string",
                "vendor": {
                  "is_xc": true,
                  "name": "string"
                },
                "version": "string"
              }
            ],
            "system": {
              "family": "string",
              "name": "string",
              "vendor": {
                "is_xc": true,
                "name": "string"
              },
              "version": "string"
            }
          },
          "important": "string",
          "mac_addr": "string",
          "name": "string",
          "network": {
            "is_public": true,
            "partition": "string",
            "plane": "string",
            "vxlan_id": "string"
          },
          "relative_value": "string",
          "remark": "string",
          "server_rack": "string",
          "server_room": "string",
          "value": "string",
          "version": "string"
        },
        "website": {
          "extend_properties": {
            "mac_addr": "string"
          },
          "is_public": true,
          "main_domain": "string",
          "name_server": [
            {}
          ],
          "protected_status": "string",
          "remark": "string",
          "value": "string"
        }
      },
      "provider": "ecs",
      "provisioning_state": "Succeeded",
      "type": "cloudservers"
    }
  },
  "path": {
    "id": "value",
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SecMaster ChangeResource/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  code
    string    Error code.
  message
    string    Error message.
  data.data_object.id
    string    Resource ID.
  data.data_object.name
    string    Resource name.
  data.data_object.provider
    string    Resource source. The cloud service name (cloud services) or specific on-premises data center (IDC) name is provided.
  data.data_object.type
    string    Resource type, such as ECS, VPC, EVS, IP address, and URL.
  data.data_object.checksum
    string    Resource checksum.
  data.data_object.created
    string    Resource creation time.
  data.data_object.provisioning_state
    string    Resource operation status.
  data.data_object.environment.vendor_type
    string    Environment provider.
  data.data_object.environment.domain_id
    string    This field is used for resources on Huawei Cloud only. It specifies the resource owner.
  data.data_object.environment.region_id
    string    This parameter is only used for resources on Huawei Cloud. It specifies the resource ownership. For global services, the value is "global".
  data.data_object.environment.project_id
    string    This parameter is only used for resources on Huawei Cloud. It specifies the resource ownership. For global services, the default value is null.
  data.data_object.environment.ep_id
    string    This parameter is only used for resources on Huawei Cloud. It specifies the ID of the enterprise project to which the resource belongs.
  data.data_object.environment.ep_name
    string    This parameter is only used for resources on Huawei Cloud. It specifies the name of the enterprise project to which the resource belongs.
  data.data_object.environment.vendor_name
    string    This field is used for OCA only. It specifies the asset probes or asset provider.
  data.data_object.environment.idc_name
    string    This field is used for OCA only. It specifies the on-premises data center name.
  data.data_object.environment.idc_id
    string    This field is used for OCA only. It specifies the on-premises data center ID.
  data.data_object.department.id
    string    ID of the department the resource belongs to. If this parameter is not specified, the default value is used.
  data.data_object.department.name
    string    Department of the resource.
  data.data_object.governance_user.type
    string    Resource governance owner type.
  data.data_object.governance_user.name
    string    Name of the resource governance owner. If this parameter is left blank, ignore it. If this parameter does not exist, create it.
  data.data_object.level
    integer    **0**: test; **1**: general; **2**: key resource
  data.data_object.properties.hwc_ecs.id
    string    ECS ID, in UUID format.
  data.data_object.properties.hwc_ecs.name
    string    ECS name.
  data.data_object.properties.hwc_ecs.protected_status
    string    HSS status. The value can be **OPEN** or **CLOSE**.
  data.data_object.properties.hwc_ecs.description
    string    ECS description.
  data.data_object.properties.hwc_ecs.status
    string    ECS status.
    **Range**:
    **ACTIVE**, **BUILD**, **ERROR**, **HARD_REBOOT**, **MIGRATING**, **REBOOT**, **REBUILD**, **RESIZE**, **REVERT_RESIZE**, **SHUTOFF**, **VERIFY_RESIZE**, and **DELETED**.
  data.data_object.properties.hwc_ecs.locked
    boolean    Whether the ECS is locked.
    - **true**: locked
    - **false**: not locked
  data.data_object.properties.hwc_ecs.enterprise_project_id
    string    ID of the enterprise project that the ECS belongs to.
  data.data_object.properties.hwc_ecs.user_id
    string    ID of the account used to create the ECS, in UUID format.
  data.data_object.properties.hwc_ecs.project_id
    string    ID of the project that the ECS belongs to, in UUID format.
  data.data_object.properties.hwc_ecs.host_id
    string    ID of the host where the ECS is deployed.
  data.data_object.properties.hwc_ecs.host_name
    string    Name of the host where the ECS is deployed.
  data.data_object.properties.hwc_ecs.host_status
    string    Status of the host accommodating the ECS.
    **UP**: The service is normal.
    **UNKNOWN**: The status is unknown.
    **DOWN**: The service is abnormal.
    **MAINTENANCE**: The service is in maintenance state.
    **Null**: The ECS does not have host information.
  data.data_object.properties.hwc_ecs.addresses.[N].version
    string    IP address version.
    - **4**: IPv4 addresses
    - **6**: IPv6 addresses
  data.data_object.properties.hwc_ecs.addresses.[N].addr
    string    IP address.
  data.data_object.properties.hwc_ecs.addresses.[N].type
    string    IP address type.
    - **fixed**: private IP addresses
    - **floating**: floating IP addresses
  data.data_object.properties.hwc_ecs.addresses.[N].mac_addr
    string    MAC address.
  data.data_object.properties.hwc_ecs.addresses.[N].port_id
    string    ID of the port corresponding to the IP address.
  data.data_object.properties.hwc_ecs.addresses.[N].vpc_id
    string    ID of the VPC that the ECS belongs to.
  data.data_object.properties.hwc_ecs.security_groups.[N].id
    string    Security group ID.
  data.data_object.properties.hwc_ecs.security_groups.[N].name
    string    Security group name or UUID.
  data.data_object.properties.hwc_ecs.availability_zone
    string    Name of the AZ where the ECS is deployed.
  data.data_object.properties.hwc_ecs.flavor.id
    string    ECS flavor ID.
  data.data_object.properties.hwc_ecs.flavor.name
    string    ECS flavor name.
  data.data_object.properties.hwc_ecs.flavor.disk
    string    System disk size in the ECS flavor. The value **0** indicates that the disk size is not limited.
  data.data_object.properties.hwc_ecs.flavor.vcpus
    string    Number of vCPUs in the ECS flavor.
  data.data_object.properties.hwc_ecs.flavor.ram
    string    Memory size (MB) in the ECS flavor.
  data.data_object.properties.hwc_ecs.volumes_attached.[N].id
    string    Disk ID, in UUID format.
  data.data_object.properties.hwc_ecs.volumes_attached.[N].delete_on_termination
    string    Whether to delete the disk when deleting the ECS.
    **true**: Yes
    **false**: No
  data.data_object.properties.hwc_ecs.volumes_attached.[N].boot_index
    string    EVS disk boot sequence.
    0 indicates the system disk.
    Non-zero values indicate data disks.
  data.data_object.properties.hwc_ecs.volumes_attached.[N].device
    string    Drive letter where the EVS disk is attacked to.
  data.data_object.properties.hwc_ecs.metadata.image_id
    string    Image ID of the ECS.
  data.data_object.properties.hwc_ecs.metadata.image_type
    string    Image class. The following classes are supported:
    - **gold**: public images
    - **private**: private images
    - **shared**: shared images
  data.data_object.properties.hwc_ecs.metadata.image_name
    string    Image name corresponding to the cloud server OS.
  data.data_object.properties.hwc_ecs.metadata.os_bit
    string    OS architecture, 32-bit or 64-bit.
  data.data_object.properties.hwc_ecs.metadata.os_type
    string    OS type. The value can be **Linux** or **Windows**.
  data.data_object.properties.hwc_ecs.metadata.vpc_id
    string    ID of the VPC where the cloud server is located.
  data.data_object.properties.hwc_ecs.metadata.resource_spec_code
    string    Resource specifications of the cloud server.
  data.data_object.properties.hwc_ecs.metadata.resource_type
    string    Resource type of the cloud server.
    **1**: The resource type is ECS.
  data.data_object.properties.hwc_ecs.metadata.agency_name
    string    Name of the agency.
    An agency is created by a tenant administrator on Identity and Access Management (IAM) to provide temporary credentials for the ECS service to access cloud servers.
  data.data_object.properties.hwc_ecs.updated
    string    The last time the ECS was updated, for example, time when it was started, stopped, or restarted.
    Example time format: 2019-05-22T03:30:52Z
  data.data_object.properties.hwc_ecs.created
    string    The time when the ECS was created.
    Example time format: 2019-05-22T03:19:19Z
  data.data_object.properties.hwc_ecs.key_name
    string    Name of the key pair used for the ECS.
  data.data_object.properties.hwc_ecs.scheduler_hints.group.[N]
    array<string>    ECS group ID, in UUID format.
    You can obtain the BMS group ID from the console or by calling the API for querying ECS groups.
  data.data_object.properties.hwc_ecs.scheduler_hints.tenancy.[N]
    array<string>    It means users can create ECSs on a dedicated or shared host.
    The value of this parameter can be **shared** or **dedicated**.
  data.data_object.properties.hwc_ecs.scheduler_hints.dedicated_host_id.[N]
    array<string>    Dedicated host ID.
    Note:
    A DeH ID takes effect only when **tenancy** is set to **dedicated**.
  data.data_object.properties.hwc_ecs.hypervisor.hypervisor_type
    string    Virtualization type.
  data.data_object.properties.hwc_ecs.hypervisor.csd_hypervisor
    string    Reserved attribute.
  data.data_object.properties.hwc_eip.id
    string    ID of the EIP. It uniquely identifies the EIP.
  data.data_object.properties.hwc_eip.alias
    string    EIP name.
  data.data_object.properties.hwc_eip.protected_status
    string    Anti-DDoS or CFW enabling status. The value can be **OPEN** or **CLOSE**.
  data.data_object.properties.hwc_eip.project_id
    string    Project ID.
  data.data_object.properties.hwc_eip.enterprise_project_id
    string    Enterprise project ID.
  data.data_object.properties.hwc_eip.ip_version
    integer    IP address version.
    **Range**:
    **4**: Ipv4 addresses.
    **6**: IPv6 addresses.
  data.data_object.properties.hwc_eip.public_ip_address
    string    EIP or IPv6 port address.
  data.data_object.properties.hwc_eip.public_ipv6_address
    string    This field is unavailable when IPv4 is used. The value is the obtained EIP when IPv6 is used.
  data.data_object.properties.hwc_eip.publicip_pool_name
    string    Network type of an EIP, including the public EIP pool (for example, 5_bgp or 5_sbgp) and dedicated EIP pool.
  data.data_object.properties.hwc_eip.publicip_pool_id
    string    The ID of the network the public IP address belongs to. The value is the network ID returned by **publicip_pool_name**.
  data.data_object.properties.hwc_eip.status
    string    EIP status.
    **Range**:
    **FREEZED**: frozen
    **BIND_ERROR**: failed to be bound.
    **BINDING**: Binding
    **PENDING_DELETE**: being released
    **PENDING_CREATE**: being created
    **NOTIFYING**: assigning
    **NOTIFY_DELETE**: releasing
    **PENDING_UPDATE**: Updating
    **DOWN**: It has not been bound
    **ACTIVE**: It has been bound.
    **ELB**: It has been bound to an ELB load balancer.
    **VPN**: It has been bound to a VPN.
    ERROR: failed
  data.data_object.properties.hwc_eip.description
    string    EIP Information.
  data.data_object.properties.hwc_eip.tags.[N]
    array<string>    Function description: user tag. (Not displayed by default)
  data.data_object.properties.hwc_eip.type
    string    EIP type.
    Range:
    **EIP**
    **DUALSTACK**
    **DUALSTACK_SUBNET**
  data.data_object.properties.hwc_eip.vnic.private_ip_address
    string    Private IP address.
  data.data_object.properties.hwc_eip.vnic.device_id
    string    ID of the device that the port belongs to.
  data.data_object.properties.hwc_eip.vnic.device_owner
    string    Device where the vulnerability was found.
    Value range: Valid devices.
    network:dhcp
    network:VIP_PORT
    network:router_interface_distributed
    network:router_centralized_snat
    The system automatically sets this parameter.
  data.data_object.properties.hwc_eip.vnic.vpc_id
    string    VPC ID.
  data.data_object.properties.hwc_eip.vnic.port_id
    string    Port ID.
  data.data_object.properties.hwc_eip.vnic.port_profile
    string    Port profile.
  data.data_object.properties.hwc_eip.vnic.mac
    string    MAC address of the port.
  data.data_object.properties.hwc_eip.vnic.vtep
    string    VTEP IP
  data.data_object.properties.hwc_eip.vnic.vni
    string    VXLAN ID
  data.data_object.properties.hwc_eip.vnic.instance_id
    string    The ID of the instance that the port belongs to, for example, RDS instance ID.
  data.data_object.properties.hwc_eip.vnic.instance_type
    string    The type of instance the port belongs, for example, RDS.
  data.data_object.properties.hwc_eip.bandwidth.id
    string    Bandwidth ID.
  data.data_object.properties.hwc_eip.bandwidth.size
    integer    Bandwidth size.
    Value range: 5 Mbit/s to 2,000 Mbit/s by default.
  data.data_object.properties.hwc_eip.bandwidth.share_type
    string    Bandwidth type. The bandwidth can be shared or dedicated.
    **Range**:
    **PER**: dedicated bandwidth
    **WHOLE**: shared bandwidth
    IPv6 addresses do not support bandwidth whose type is **WHOLE**.
  data.data_object.properties.hwc_eip.bandwidth.name
    string    Bandwidth name.
  data.data_object.properties.hwc_eip.lock_status
    string    Frozen status of an EIP.
    Metadata type is required. The EIP can be frozen due to arrears or public security issues.
    **Range**:
    police
    locked
  data.data_object.properties.hwc_eip.associate_instance_type
    string    Type of the instance the EIP is bound to.
    **Range**:
    PORT
    NATGW
    ELB
    ELBV1
    VPN
    null
  data.data_object.properties.hwc_eip.associate_instance_id
    string    ID of the instance the EIP is bound to.
  data.data_object.properties.hwc_eip.allow_share_bandwidth_types.[N]
    array<string>    Types of the shared bandwidth that an EIP can be added to. If this parameter is left blank, the EIP cannot be added to any shared bandwidth.
    EIPs can be added only to the shared bandwidth of these types.
  data.data_object.properties.hwc_eip.created_at
    string    UTC time when the resource was created.
    Format: yyyy-MM-ddTHH:mm:ssZ
  data.data_object.properties.hwc_eip.updated_at
    string    UTC time when the resource was updated.
    Format: yyyy-MM-ddTHH:mm:ssZ
  data.data_object.properties.hwc_eip.public_border_group
    string    Whether the resource is in a central region or an edge site.
    The value can be **center** or an edge site name.
    **Constraints**: Only EIPs that are in the same region or site as this resource can be associated.
  data.data_object.properties.hwc_vpc.id
    string    Unique ID of the VPC.
  data.data_object.properties.hwc_vpc.name
    string    VPC name.
  data.data_object.properties.hwc_vpc.description
    string    VPC description.
  data.data_object.properties.hwc_vpc.protected_status
    string    Whether CFW is enabled or the security group rule is configured. Value: **OPEN** or **CLOSE**.
  data.data_object.properties.hwc_vpc.cidr
    string    Available subnets in the VPC.
    **Range**:
    10.0.0.0/8 to 10.255.255.240/28
    172.16.0.0/12 to 172.31.255.240/28
    192.168.0.0/16 to 192.168.255.240/28
    If **cidr** is not specified, the default value is **""**.
    Constraints: The value must be an IPv4 address in CIDR format, for example, 192.168.0.0/16.
  data.data_object.properties.hwc_vpc.extend_cidrs.[N]
    array<string>    Extended CIDR block of the VPC.
    Constraints: Currently, only IPv4 CIDR blocks are supported.
  data.data_object.properties.hwc_vpc.status
    string    VPC status.
    **Range**:
    - **PENDING**: creating
    - **ACTIVE**: created
  data.data_object.properties.hwc_vpc.project_id
    string    ID of the project to which the VPC belongs.
  data.data_object.properties.hwc_vpc.enterprise_project_id
    string    ID of the enterprise project that the VPC belongs to.
    Value range: 0 to 36 characters in UUID format, with hyphens (-) included. **0** indicates the default enterprise project.
  data.data_object.properties.hwc_vpc.created_at
    string    Time when the VPC was created.
    Value range: UTC time in the format of yyyy-MM-ddTHH:mm:ss.
  data.data_object.properties.hwc_vpc.updated_at
    string    Time when the VPC was updated.
    Value range: UTC time in the format of yyyy-MM-ddTHH:mm:ss.
  data.data_object.properties.hwc_vpc.cloud_resources.[N].resource_type
    string    Resource type.
  data.data_object.properties.hwc_vpc.cloud_resources.[N].resource_count
    integer    Number of resources.
  data.data_object.properties.hwc_vpc.tags.[N].key
    string    Key. The value can contain a maximum of 128 Unicode characters. The key cannot be empty. The system does not verify the character set of **key** when searching for resources. **key** cannot be empty, an empty string, or spaces. Before using **key**, delete single-byte character (SBC) spaces before and after the value.
  data.data_object.properties.hwc_vpc.tags.[N].values.[N]
    array<string>    List of tag values. Each value can contain a maximum of 255 Unicode characters. Before verifying and using **values**, delete SBC spaces before and after the value.
    The value can be an empty array but cannot be left blank.
    If **values** is left blank, it indicates **any_value** (querying any value). All values of a tag key are in the OR relationship.
  data.data_object.properties.hwc_subnet.id
    string    Unique ID of the security group.
  data.data_object.properties.hwc_subnet.name
    string    Security group name.
  data.data_object.properties.hwc_subnet.description
    string    Description of the security group.
  data.data_object.properties.hwc_subnet.project_id
    string    ID of the project that the security group belongs to.
  data.data_object.properties.hwc_subnet.created_at
    string    Time the security group was created.
    Value range: UTC time in the format of yyyy-MM-ddTHH:mm:ss.
  data.data_object.properties.hwc_subnet.updated_at
    string    Time the security group was updated.
    Value range: UTC time in the format of yyyy-MM-ddTHH:mm:ss.
  data.data_object.properties.hwc_subnet.enterprise_project_id
    string    ID of the enterprise project that the security group belongs to.
    Value range: 0 to 36 characters in UUID format, with hyphens (-) included. **0** indicates the default enterprise project.
  data.data_object.properties.hwc_subnet.security_group_rules.[N].id
    string    Unique ID of the security group rule.
    Value range: standard UUID with hyphens (-).
  data.data_object.properties.hwc_subnet.security_group_rules.[N].description
    string    Description of the security group rule.
  data.data_object.properties.hwc_subnet.security_group_rules.[N].security_group_id
    string    The ID of the security group that contains the security rules.
  data.data_object.properties.hwc_subnet.security_group_rules.[N].direction
    string    Security group rule direction.
    **Range**:
    - **ingress**: inbound direction
    -**egress**: outbound direction
  data.data_object.properties.hwc_subnet.security_group_rules.[N].protocol
    string    Protocol type.
    Value range: **icmp**, **tcp**, **udp**, **icmpv6**, or an IP protocol number.
    Constraint: If this parameter is left blank, all protocols are supported. If the protocol is **icmpv6**, the IP version must be IPv6. If the protocol is **icmp**, the IP version must be IPv4.
  data.data_object.properties.hwc_subnet.security_group_rules.[N].ethertype
    string    IP address protocol type.
    Value range: **IPv4** and **IPv6**
    Constraints : If this parameter is not specified, the value **IPv4** will be used by default.
  data.data_object.properties.hwc_subnet.security_group_rules.[N].multiport
    string    Port range.
    Value range: The value can be a single port (80), a port range (1-30), or inconsecutive ports separated by commas (22, 3389, 80).
  data.data_object.properties.hwc_subnet.security_group_rules.[N].action
    string    Policy for a security group rule to take effect.
    **Range**:
    **allow**: The traffic is allowed.
    **deny**: The traffic is denied.
    Constraints : The default value is **deny**.
  data.data_object.properties.hwc_subnet.security_group_rules.[N].priority
    integer    Priority.
    Value range:1 to 100. **1**: the highest priority.
  data.data_object.properties.hwc_subnet.security_group_rules.[N].remote_group_id
    string    ID of the remote security group.
    Value range: ID of an existing security group.
    Constraints: This parameter is mutually exclusive with **remote_ip_prefix** and **remote_address_group_id**.
  data.data_object.properties.hwc_subnet.security_group_rules.[N].remote_ip_prefix
    string    Remote IP address.
    When direction is set to **egress**, the value is the IP address of the resources VM accesses.
    When direction is **ingress**, the value is the IP address of the device that accesses the VM.
    Value range: IP address or CIDR block.
    Constraints: This parameter is mutually exclusive with **remote_group_id** and **remote_address_group_id**.
  data.data_object.properties.hwc_subnet.security_group_rules.[N].remote_address_group_id
    string    Remote address group ID.
    Value range: ID of an existing IP address group.
    Constraints: This parameter is mutually exclusive with **remote_ip_prefix** and **remote_group_id**.
  data.data_object.properties.hwc_subnet.security_group_rules.[N].created_at
    string    Time when the security group rule was created.
    Value range: UTC time in the format of yyyy-MM-ddTHH:mm:ss.
  data.data_object.properties.hwc_subnet.security_group_rules.[N].updated_at
    string    Time when the security group rule was updated.
    Value range: UTC time in the format of yyyy-MM-ddTHH:mm:ss.
  data.data_object.properties.hwc_subnet.security_group_rules.[N].project_id
    string    ID of the project that the security group rule belongs to.
  data.data_object.properties.hwc_rds.id
    string    Instance ID.
  data.data_object.properties.hwc_rds.name
    string    Instance name.
  data.data_object.properties.hwc_rds.protected_status
    string    DBSS status. The value can be **OPEN** or **CLOSE**.
  data.data_object.properties.hwc_rds.status
    string    Instance status.
    Value range:
    **BUILD**: The instance is being created.
    **ACTIVE**: The instance is running properly.
    **FAILED**: The instance is abnormal.
    **FROZEN**: The instance is frozen.
    **MODIFYING**: The instance is being scaled up.
    **REBOOTING**: The instance is being rebooted.
    **RESTORING**: The instance is being restored.
    **MODIFYING INSTANCE TYPE**: The instance is being changed to primary/standby.
    **SWITCHOVER**: The instance is being switched over.
    **MIGRATING**: The instance is being migrated.
    **BACKING UP**: The instance is being backed up.
    **MODIFYING DATABASE PORT**: The database port is being changed.
    **STORAGE FULL**: The instance disk space is full.
  data.data_object.properties.hwc_rds.alias
    string    Remarks of the instance.
  data.data_object.properties.hwc_rds.private_ips.[N]
    array<string>    Private IP addresses. An empty string is displayed if no ECSs have been created.
  data.data_object.properties.hwc_rds.private_dns_names.[N]
    array<string>    Private domain names of the instance. After an instance is created, you need to manually apply for a private zone, or the private zone is left blank.
  data.data_object.properties.hwc_rds.public_ips.[N]
    array<string>    Public IP addresses.
  data.data_object.properties.hwc_rds.port
    integer    Database port number.
    An RDS for MySQL instance can use ports 1024 to 65535, excluding 12017 and 33071, which are reserved for RDS system use.
    An RDS for PostgreSQL database can use ports 2100 to 9500.
    An RDS for SQL Server DB instance port is 1433 or any value from 2100 to 9500, excluding 5355 and 5985. For Microsoft SQL Server 2017 Enterprise, Standard, and Web editions, the database port cannot be 5050, 5353, or 5986.
    If this parameter is not specified, the default port is as follows:
    
    RDS for MySQL: 3306
    RDS for PostgreSQL: 5432
    RDS for SQL Server: 1433
  data.data_object.properties.hwc_rds.enable_ssl
    boolean    Whether SSL is enabled.
    **true**: SSL is enabled.
    **false**: SSL is disabled.
  data.data_object.properties.hwc_rds.type
    string    Instance type. **Single**: a single DB instance. **Ha**: primary/standby DB instance. **Replica**: read-only replica. ** Enterprise**: distributed instance (enterprise edition).
  data.data_object.properties.hwc_rds.ha.replication_mode
    string    Replication mode for the standby instance.
    
    The value cannot be left blank.
    
    For RDS for MySQL, the value is **async** or **semisync**.
    For RDS PostgreSQL instances, the value is **async** or **sync**.
    For RDS for Microsoft SQL Server instances, the value is "sync".
    Note:
    **async**: the asynchronous replication mode.
    **semisync**: the semi-synchronous replication mode.
    **sync**: the synchronous replication.
  data.data_object.properties.hwc_rds.region
    string    Region where the instance is deployed.
  data.data_object.properties.hwc_rds.datastore.type
    string    DB engine. Its value is case-insensitive and can be:
    MySQL
    PostgreSQL
    SQLServer
  data.data_object.properties.hwc_rds.datastore.version
    string    Database version.
  data.data_object.properties.hwc_rds.datastore.complete_version
    string    Complete database version number. This parameter is returned only when the database engine is PostgreSQL.
  data.data_object.properties.hwc_rds.created
    string    Creation time. The format is yyyy-mm-ddThh:mm:ssZ.
    **T** is the separator between the calendar and the hourly notation of time. **Z** indicates the time zone offset. For example, if the time zone offset is one hour, "+0100" is displayed.
    Note: This parameter is left blank when the instance is being created, but after the instance is created, this is a required field.
  data.data_object.properties.hwc_rds.updated
    string    Update time. The format is the same as that of the **created** field.
    Note: This parameter is left blank when the instance is being created, but after the instance is created, this is a required field.
  data.data_object.properties.hwc_rds.db_user_name
    string    Default username.
  data.data_object.properties.hwc_rds.vpc_id
    string    VPC ID.
  data.data_object.properties.hwc_rds.subnet_id
    string    Subnet ID.
  data.data_object.properties.hwc_rds.security_group_id
    string    Security group ID.
  data.data_object.properties.hwc_rds.flavor_ref
    string    Specification code.
  data.data_object.properties.hwc_rds.cpu
    string    CPU size. For example, **1** indicates 1U.
  data.data_object.properties.hwc_rds.mem
    string    Memory size, in GB.
  data.data_object.properties.hwc_rds.volume.type
    string    Disk type.
  data.data_object.properties.hwc_rds.volume.size
    integer    Disk size.
  data.data_object.properties.hwc_rds.tags.[N].key
    string    Key. The value can contain a maximum of 128 Unicode characters. The key cannot be empty. The system does not verify the character set of **key** when searching for resources. **key** cannot be empty, an empty string, or spaces. Before using **key**, delete single-byte character (SBC) spaces before and after the value.
  data.data_object.properties.hwc_rds.tags.[N].values.[N]
    array<string>    List of tag values. Each value can contain a maximum of 255 Unicode characters. Before verifying and using **values**, delete SBC spaces before and after the value.
    The value can be an empty array but cannot be left blank.
    If **values** is left blank, it indicates **any_value** (querying any value). All values of a tag key are in the OR relationship.
  data.data_object.properties.hwc_rds.enterprise_project_id
    string    Enterprise project ID.
  data.data_object.properties.hwc_rds.project_id
    string    Project ID.
  data.data_object.properties.hwc_rds.switch_strategy
    string    Database switchover policy. The value can be **reliability** or **availability**, indicating the reliability first and availability first, respectively.
  data.data_object.properties.hwc_rds.read_only_by_user
    boolean    Whether the instance is set to read-only. This parameter is available only to RDS for MySQL.
    **true**: The instance is set to read-only.
    **false**: The instance is not set to read-only.
  data.data_object.properties.hwc_rds.backup_strategy.start_time
    string    Backup time window. Automated backups will be triggered during the backup time window.
    The current time is the UTC time.
  data.data_object.properties.hwc_rds.backup_strategy.keep_days
    integer    Backup retention days.
    Value range: 0 to 732. If the value is **0**, the automated backup policy has not been configured or has been disabled. To extend the retention period, contact customer service. Automated backups can be retained for up to 2,562 days.
  data.data_object.properties.hwc_rds.maintenance_window
    string    Maintenance window in the UTC format.
  data.data_object.properties.hwc_rds.nodes.[N].id
    string    Node ID.
  data.data_object.properties.hwc_rds.nodes.[N].name
    string    Node name.
  data.data_object.properties.hwc_rds.nodes.[N].role
    string    Node type. The value can be **master**, **slave**, or **readreplica**, indicating the primary node, standby node, and read replica node, respectively.
  data.data_object.properties.hwc_rds.nodes.[N].status
    string    Node status.
  data.data_object.properties.hwc_rds.nodes.[N].availability_zone
    string    AZ.
  data.data_object.properties.hwc_rds.related_instance.[N].id
    string    ID of the associated instance.
  data.data_object.properties.hwc_rds.related_instance.[N].type
    string    Type of the associated instance.
    **replica_of**: the primary instance.
    - **replica**: read replicas.
  data.data_object.properties.hwc_rds.disk_encryption_id
    string    Disk encryption key ID.
  data.data_object.properties.hwc_rds.time_zone
    string    Time zone.
  data.data_object.properties.hwc_rds.backup_used_space
    number    Used backup space, in GB.
    This field is returned only when you query information about a single RDS for SQL Server DB instance.
  data.data_object.properties.hwc_rds.storage_used_space
    number    Used disk space, in GB.
    This field is returned only when you query information about a single RDS for SQL Server DB instance.
  data.data_object.properties.hwc_rds.associated_with_ddm
    boolean    Whether this instance is associated with a DDM instance.
  data.data_object.properties.hwc_rds.max_iops
    integer    Maximum IOPS of the instance disk.
    This field is returned only for SQL Server DB instances.
  data.data_object.properties.hwc_rds.expiration_time
    string    Instance expiration time. The format is yyyy-mm-ddThh:mm:ssZ.
    This field is returned only in yearly/monthly scenarios.
  data.data_object.properties.hwc_domain.domain_name
    string    Domain name.
  data.data_object.properties.hwc_domain.expire_date
    string    Domain name expiration time, for example, 2023-01-10.
  data.data_object.properties.hwc_domain.status
    string    DNS status.
  data.data_object.properties.hwc_domain.audit_status
    string    Domain name ownership validation status.
    **Range**:
    **NONAUDIT**: Ownership is not validated.
    **SUCCEED**: Ownership is validated.
    **FAILED**: Ownership validation failed.
    **AUDITING**: The ownership validation request is being reviewed.
  data.data_object.properties.hwc_domain.audit_unpass_reason
    string    Causes of domain name ownership validation failure.
  data.data_object.properties.hwc_domain.transfer_status
    string    Ownership status.
  data.data_object.properties.hwc_domain.reg_type
    string    Registration type.
    **Range**:
    **PERSONAL**: individual
    **COMPANY**: enterprise
  data.data_object.properties.hwc_domain.privacy_protection
    string    Whether to enable privacy protection.
  data.data_object.properties.hwc_domain.name_server.[N]
    array<string>    DNS server list.
  data.data_object.properties.hwc_domain.credential_type
    string    Certificate type.
  data.data_object.properties.hwc_domain.credential_id
    string    Certificate No.
  data.data_object.properties.hwc_domain.registrar
    string    Domain name registrar.
  data.data_object.properties.hwc_domain.contact.[N].email
    string    Email address.
  data.data_object.properties.hwc_domain.contact.[N].register
    string    Domain name owner.
  data.data_object.properties.hwc_domain.contact.[N].contact_name
    string    Contact person.
  data.data_object.properties.hwc_domain.contact.[N].phone_num
    string    Contact phone number.
  data.data_object.properties.hwc_domain.contact.[N].province
    string    Province.
  data.data_object.properties.hwc_domain.contact.[N].city
    string    City.
  data.data_object.properties.hwc_domain.contact.[N].address
    string    Address.
  data.data_object.properties.hwc_domain.contact.[N].zip_code
    string    Postal code.
  data.data_object.properties.website.value
    string    Website URL.
  data.data_object.properties.website.main_domain
    string    Primary domain name.
  data.data_object.properties.website.protected_status
    string    WAF enabling status. The value can be **OPEN** or **CLOSE**.
  data.data_object.properties.website.is_public
    boolean    Public or private zone.
    **true**: public zone.
    **false**: private zone.
  data.data_object.properties.website.remark
    string    Website remarks.
  data.data_object.properties.website.name_server.[N]
    array<string>    Website server list.
  data.data_object.properties.website.extend_properties.mac_addr
    string    MAC address.
  data.data_object.properties.oca_ip.value
    string    Resource value.
  data.data_object.properties.oca_ip.version
    string    Resource type:
    IPv4 or IPv6.
  data.data_object.properties.oca_ip.network.is_public
    boolean    Public or private zone.
    **true**: public zone.
    **false**: private zone.
  data.data_object.properties.oca_ip.network.partition
    string    Network zone. The value can be **OM**, **PSZ**, or **DMZ**.
  data.data_object.properties.oca_ip.network.plane
    string    Network plane (special code for on-premises scenarios).
  data.data_object.properties.oca_ip.network.vxlan_id
    string    Virtual network ID.
  data.data_object.properties.oca_ip.remark
    string    Resource remarks.
  data.data_object.properties.oca_ip.name
    string    Resource name. The default value is the resource value.
  data.data_object.properties.oca_ip.relative_value
    string    Opposite value. For example, if the IP address is an IPv4 address, the value is **ipv6**.
  data.data_object.properties.oca_ip.server_room
    string    Equipment rooms.
  data.data_object.properties.oca_ip.server_rack
    string    Cabinet.
  data.data_object.properties.oca_ip.data_center.latitude
    number    Latitude.
  data.data_object.properties.oca_ip.data_center.longitude
    number    Longitude.
  data.data_object.properties.oca_ip.data_center.city_code
    string    City code.
  data.data_object.properties.oca_ip.data_center.country_code
    string    Country/Region code.
  data.data_object.properties.oca_ip.mac_addr
    string    MAC address.
  data.data_object.properties.oca_ip.important
    string    Importance level. **0**: Unimportant. **1**: Important.
  data.data_object.properties.oca_ip.extend_properties.device.type
    string    Device type.
  data.data_object.properties.oca_ip.extend_properties.device.model
    string    Device model.
  data.data_object.properties.oca_ip.extend_properties.device.vendor.name
    string    Supplier name.
  data.data_object.properties.oca_ip.extend_properties.device.vendor.is_xc
    boolean    Whether the supplier is an in-house vendor.
  data.data_object.properties.oca_ip.extend_properties.system.family
    string    System type.
  data.data_object.properties.oca_ip.extend_properties.system.name
    string    System name.
  data.data_object.properties.oca_ip.extend_properties.system.version
    string    System version.
  data.data_object.properties.oca_ip.extend_properties.system.vendor.name
    string    Supplier name.
  data.data_object.properties.oca_ip.extend_properties.system.vendor.is_xc
    boolean    Whether the supplier is an in-house vendor.
  data.data_object.properties.oca_ip.extend_properties.services.[N].port
    integer    Port of the application.
  data.data_object.properties.oca_ip.extend_properties.services.[N].protocol
    string    Protocol.
  data.data_object.properties.oca_ip.extend_properties.services.[N].name
    string    Application name.
  data.data_object.properties.oca_ip.extend_properties.services.[N].version
    string    Application version.
  data.data_object.properties.oca_ip.extend_properties.services.[N].vendor.name
    string    Supplier name.
  data.data_object.properties.oca_ip.extend_properties.services.[N].vendor.is_xc
    boolean    Whether the supplier is an in-house vendor.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "code": "00000000",
  "data": {
    "data_object": {
      "checksum": "a1b2*****90",
      "created": "2025-03-15T08:20:00Z",
      "environment": {
        "domain_id": "ac74*****f4",
        "ep_id": "0000*****00",
        "ep_name": "default",
        "idc_id": "id**01",
        "idc_name": "Be**-A",
        "project_id": "1564*****a6",
        "region_id": "region_a",
        "vendor_name": "on-p*****v3",
        "vendor_type": "OCA"
      },
      "governance_user": {
        "name": "li**om"
      },
      "id": "OCAo*****55",
      "level": 1,
      "name": "on-p*****00",
      "properties": {},
      "provider": "oca",
      "provisioning_state": "Succeeded",
      "type": "device"
    }
  },
  "message": ""
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
