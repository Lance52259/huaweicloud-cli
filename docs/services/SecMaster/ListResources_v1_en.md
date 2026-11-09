# ListResources

This API is used to query the resource list.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `POST /v1/{{project_id}}/workspaces/{{workspace_id}}/sa/resources/search`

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
  --workspace_id
    required    string    path    **Definition**
    Workspace ID.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --condition.conditions.[N].data.[N]
    optional    array<string>    body    Expression content.
  --condition.conditions.[N].name
    optional    string    body    Expression name.
  --condition.logics.[N]
    optional    array<string>    body    Expression name.
  --from_date
    optional    string    body    Search start time, for example, 2023-02-20T00:00:00.000Z.
  --limit
    optional    integer    body    Number of records on each page.
  --offset
    optional    integer    body    Offset.
  --order
    optional    string    body    Sorting order. Options: **DESC** and **ASC**.
  --sort_by
    optional    string    body    Sorting field: **create_time** | **update_time**.
  --to_date
    optional    string    body    Search end time, for example, 2023-02-27T23:59:59.999Z.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SecMaster ListResources/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster ListResources/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "condition": {
      "conditions": [
        {
          "data": [
            {}
          ],
          "name": "title"
        }
      ],
      "logics": [
        {}
      ]
    },
    "from_date": "2023-02-20T00:00:00.000Z",
    "limit": 10,
    "offset": 0,
    "order": "DESC",
    "sort_by": "create_time",
    "to_date": "2023-02-27T23:59:59.999Z"
  },
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SecMaster ListResources/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  code
    string    Error code.
  message
    string    Error message.
  total
    integer    Total resources.
  limit
    integer    Page size.
  offset
    integer    Offset.
  success
    boolean    Successful or not.
  data.[N].id
    string    Resource ID.
  data.[N].name
    string    Resource name.
  data.[N].provider
    string    Resource source. The cloud service name (cloud services) or specific on-premises data center (IDC) name is provided.
  data.[N].type
    string    Resource type, such as ECS, VPC, EVS, IP address, and URL.
  data.[N].checksum
    string    Resource checksum.
  data.[N].created
    string    Resource creation time.
  data.[N].provisioning_state
    string    Resource operation status.
  data.[N].environment.vendor_type
    string    Environment provider.
  data.[N].environment.domain_id
    string    This field is used for resources on Huawei Cloud only. It specifies the resource owner.
  data.[N].environment.region_id
    string    This parameter is only used for resources on Huawei Cloud. It specifies the resource ownership. For global services, the value is "global".
  data.[N].environment.project_id
    string    This parameter is only used for resources on Huawei Cloud. It specifies the resource ownership. For global services, the default value is null.
  data.[N].environment.ep_id
    string    This parameter is only used for resources on Huawei Cloud. It specifies the ID of the enterprise project to which the resource belongs.
  data.[N].environment.ep_name
    string    This parameter is only used for resources on Huawei Cloud. It specifies the name of the enterprise project to which the resource belongs.
  data.[N].environment.vendor_name
    string    This field is used for OCA only. It specifies the asset probes or asset provider.
  data.[N].environment.idc_name
    string    This field is used for OCA only. It specifies the on-premises data center name.
  data.[N].environment.idc_id
    string    This field is used for OCA only. It specifies the on-premises data center ID.
  data.[N].department.id
    string    ID of the department the resource belongs to. If this parameter is not specified, the default value is used.
  data.[N].department.name
    string    Department of the resource.
  data.[N].governance_user.type
    string    Resource governance owner type.
  data.[N].governance_user.name
    string    Name of the resource governance owner. If this parameter is left blank, ignore it. If this parameter does not exist, create it.
  data.[N].level
    integer    **0**: test; **1**: general; **2**: key resource
  data.[N].properties.hwc_ecs.id
    string    ECS ID, in UUID format.
  data.[N].properties.hwc_ecs.name
    string    ECS name.
  data.[N].properties.hwc_ecs.protected_status
    string    HSS status. The value can be **OPEN** or **CLOSE**.
  data.[N].properties.hwc_ecs.description
    string    ECS description.
  data.[N].properties.hwc_ecs.status
    string    ECS status.
    **Range**:
    **ACTIVE**, **BUILD**, **ERROR**, **HARD_REBOOT**, **MIGRATING**, **REBOOT**, **REBUILD**, **RESIZE**, **REVERT_RESIZE**, **SHUTOFF**, **VERIFY_RESIZE**, and **DELETED**.
  data.[N].properties.hwc_ecs.locked
    boolean    Whether the ECS is locked.
    - **true**: locked
    - **false**: not locked
  data.[N].properties.hwc_ecs.enterprise_project_id
    string    ID of the enterprise project that the ECS belongs to.
  data.[N].properties.hwc_ecs.user_id
    string    ID of the account used to create the ECS, in UUID format.
  data.[N].properties.hwc_ecs.project_id
    string    ID of the project that the ECS belongs to, in UUID format.
  data.[N].properties.hwc_ecs.host_id
    string    ID of the host where the ECS is deployed.
  data.[N].properties.hwc_ecs.host_name
    string    Name of the host where the ECS is deployed.
  data.[N].properties.hwc_ecs.host_status
    string    Status of the host accommodating the ECS.
    **UP**: The service is normal.
    **UNKNOWN**: The status is unknown.
    **DOWN**: The service is abnormal.
    **MAINTENANCE**: The service is in maintenance state.
    **Null**: The ECS does not have host information.
  data.[N].properties.hwc_ecs.addresses.[N].version
    string    IP address version.
    - **4**: IPv4 addresses
    - **6**: IPv6 addresses
  data.[N].properties.hwc_ecs.addresses.[N].addr
    string    IP address.
  data.[N].properties.hwc_ecs.addresses.[N].type
    string    IP address type.
    - **fixed**: private IP addresses
    - **floating**: floating IP addresses
  data.[N].properties.hwc_ecs.addresses.[N].mac_addr
    string    MAC address.
  data.[N].properties.hwc_ecs.addresses.[N].port_id
    string    ID of the port corresponding to the IP address.
  data.[N].properties.hwc_ecs.addresses.[N].vpc_id
    string    ID of the VPC that the ECS belongs to.
  data.[N].properties.hwc_ecs.security_groups.[N].id
    string    Security group ID.
  data.[N].properties.hwc_ecs.security_groups.[N].name
    string    Security group name or UUID.
  data.[N].properties.hwc_ecs.availability_zone
    string    Name of the AZ where the ECS is deployed.
  data.[N].properties.hwc_ecs.flavor.id
    string    ECS flavor ID.
  data.[N].properties.hwc_ecs.flavor.name
    string    ECS flavor name.
  data.[N].properties.hwc_ecs.flavor.disk
    string    System disk size in the ECS flavor. The value **0** indicates that the disk size is not limited.
  data.[N].properties.hwc_ecs.flavor.vcpus
    string    Number of vCPUs in the ECS flavor.
  data.[N].properties.hwc_ecs.flavor.ram
    string    Memory size (MB) in the ECS flavor.
  data.[N].properties.hwc_ecs.volumes_attached.[N].id
    string    Disk ID, in UUID format.
  data.[N].properties.hwc_ecs.volumes_attached.[N].delete_on_termination
    string    Whether to delete the disk when deleting the ECS.
    **true**: Yes
    **false**: No
  data.[N].properties.hwc_ecs.volumes_attached.[N].boot_index
    string    EVS disk boot sequence.
    0 indicates the system disk.
    Non-zero values indicate data disks.
  data.[N].properties.hwc_ecs.volumes_attached.[N].device
    string    Drive letter where the EVS disk is attacked to.
  data.[N].properties.hwc_ecs.metadata.image_id
    string    Image ID of the ECS.
  data.[N].properties.hwc_ecs.metadata.image_type
    string    Image class. The following classes are supported:
    - **gold**: public images
    - **private**: private images
    - **shared**: shared images
  data.[N].properties.hwc_ecs.metadata.image_name
    string    Image name corresponding to the cloud server OS.
  data.[N].properties.hwc_ecs.metadata.os_bit
    string    OS architecture, 32-bit or 64-bit.
  data.[N].properties.hwc_ecs.metadata.os_type
    string    OS type. The value can be **Linux** or **Windows**.
  data.[N].properties.hwc_ecs.metadata.vpc_id
    string    ID of the VPC where the cloud server is located.
  data.[N].properties.hwc_ecs.metadata.resource_spec_code
    string    Resource specifications of the cloud server.
  data.[N].properties.hwc_ecs.metadata.resource_type
    string    Resource type of the cloud server.
    **1**: The resource type is ECS.
  data.[N].properties.hwc_ecs.metadata.agency_name
    string    Name of the agency.
    An agency is created by a tenant administrator on Identity and Access Management (IAM) to provide temporary credentials for the ECS service to access cloud servers.
  data.[N].properties.hwc_ecs.updated
    string    The last time the ECS was updated, for example, time when it was started, stopped, or restarted.
    Example time format: 2019-05-22T03:30:52Z
  data.[N].properties.hwc_ecs.created
    string    The time when the ECS was created.
    Example time format: 2019-05-22T03:19:19Z
  data.[N].properties.hwc_ecs.key_name
    string    Name of the key pair used for the ECS.
  data.[N].properties.hwc_ecs.scheduler_hints.group.[N]
    array<string>    ECS group ID, in UUID format.
    You can obtain the BMS group ID from the console or by calling the API for querying ECS groups.
  data.[N].properties.hwc_ecs.scheduler_hints.tenancy.[N]
    array<string>    It means users can create ECSs on a dedicated or shared host.
    The value of this parameter can be **shared** or **dedicated**.
  data.[N].properties.hwc_ecs.scheduler_hints.dedicated_host_id.[N]
    array<string>    Dedicated host ID.
    Note:
    A DeH ID takes effect only when **tenancy** is set to **dedicated**.
  data.[N].properties.hwc_ecs.hypervisor.hypervisor_type
    string    Virtualization type.
  data.[N].properties.hwc_ecs.hypervisor.csd_hypervisor
    string    Reserved attribute.
  data.[N].properties.hwc_eip.id
    string    ID of the EIP. It uniquely identifies the EIP.
  data.[N].properties.hwc_eip.alias
    string    EIP name.
  data.[N].properties.hwc_eip.protected_status
    string    Anti-DDoS or CFW enabling status. The value can be **OPEN** or **CLOSE**.
  data.[N].properties.hwc_eip.project_id
    string    Project ID.
  data.[N].properties.hwc_eip.enterprise_project_id
    string    Enterprise project ID.
  data.[N].properties.hwc_eip.ip_version
    integer    IP address version.
    **Range**:
    **4**: Ipv4 addresses.
    **6**: IPv6 addresses.
  data.[N].properties.hwc_eip.public_ip_address
    string    EIP or IPv6 port address.
  data.[N].properties.hwc_eip.public_ipv6_address
    string    This field is unavailable when IPv4 is used. The value is the obtained EIP when IPv6 is used.
  data.[N].properties.hwc_eip.publicip_pool_name
    string    Network type of an EIP, including the public EIP pool (for example, 5_bgp or 5_sbgp) and dedicated EIP pool.
  data.[N].properties.hwc_eip.publicip_pool_id
    string    The ID of the network the public IP address belongs to. The value is the network ID returned by **publicip_pool_name**.
  data.[N].properties.hwc_eip.status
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
  data.[N].properties.hwc_eip.description
    string    EIP Information.
  data.[N].properties.hwc_eip.tags.[N]
    array<string>    Function description: user tag. (Not displayed by default)
  data.[N].properties.hwc_eip.type
    string    EIP type.
    Range:
    **EIP**
    **DUALSTACK**
    **DUALSTACK_SUBNET**
  data.[N].properties.hwc_eip.vnic.private_ip_address
    string    Private IP address.
  data.[N].properties.hwc_eip.vnic.device_id
    string    ID of the device that the port belongs to.
  data.[N].properties.hwc_eip.vnic.device_owner
    string    Device where the vulnerability was found.
    Value range: Valid devices.
    network:dhcp
    network:VIP_PORT
    network:router_interface_distributed
    network:router_centralized_snat
    The system automatically sets this parameter.
  data.[N].properties.hwc_eip.vnic.vpc_id
    string    VPC ID.
  data.[N].properties.hwc_eip.vnic.port_id
    string    Port ID.
  data.[N].properties.hwc_eip.vnic.port_profile
    string    Port profile.
  data.[N].properties.hwc_eip.vnic.mac
    string    MAC address of the port.
  data.[N].properties.hwc_eip.vnic.vtep
    string    VTEP IP
  data.[N].properties.hwc_eip.vnic.vni
    string    VXLAN ID
  data.[N].properties.hwc_eip.vnic.instance_id
    string    The ID of the instance that the port belongs to, for example, RDS instance ID.
  data.[N].properties.hwc_eip.vnic.instance_type
    string    The type of instance the port belongs, for example, RDS.
  data.[N].properties.hwc_eip.bandwidth.id
    string    Bandwidth ID.
  data.[N].properties.hwc_eip.bandwidth.size
    integer    Bandwidth size.
    Value range: 5 Mbit/s to 2,000 Mbit/s by default.
  data.[N].properties.hwc_eip.bandwidth.share_type
    string    Bandwidth type. The bandwidth can be shared or dedicated.
    **Range**:
    **PER**: dedicated bandwidth
    **WHOLE**: shared bandwidth
    IPv6 addresses do not support bandwidth whose type is **WHOLE**.
  data.[N].properties.hwc_eip.bandwidth.name
    string    Bandwidth name.
  data.[N].properties.hwc_eip.lock_status
    string    Frozen status of an EIP.
    Metadata type is required. The EIP can be frozen due to arrears or public security issues.
    **Range**:
    police
    locked
  data.[N].properties.hwc_eip.associate_instance_type
    string    Type of the instance the EIP is bound to.
    **Range**:
    PORT
    NATGW
    ELB
    ELBV1
    VPN
    null
  data.[N].properties.hwc_eip.associate_instance_id
    string    ID of the instance the EIP is bound to.
  data.[N].properties.hwc_eip.allow_share_bandwidth_types.[N]
    array<string>    Types of the shared bandwidth that an EIP can be added to. If this parameter is left blank, the EIP cannot be added to any shared bandwidth.
    EIPs can be added only to the shared bandwidth of these types.
  data.[N].properties.hwc_eip.created_at
    string    UTC time when the resource was created.
    Format: yyyy-MM-ddTHH:mm:ssZ
  data.[N].properties.hwc_eip.updated_at
    string    UTC time when the resource was updated.
    Format: yyyy-MM-ddTHH:mm:ssZ
  data.[N].properties.hwc_eip.public_border_group
    string    Whether the resource is in a central region or an edge site.
    The value can be **center** or an edge site name.
    **Constraints**: Only EIPs that are in the same region or site as this resource can be associated.
  data.[N].properties.hwc_vpc.id
    string    Unique ID of the VPC.
  data.[N].properties.hwc_vpc.name
    string    VPC name.
  data.[N].properties.hwc_vpc.description
    string    VPC description.
  data.[N].properties.hwc_vpc.protected_status
    string    Whether CFW is enabled or the security group rule is configured. Value: **OPEN** or **CLOSE**.
  data.[N].properties.hwc_vpc.cidr
    string    Available subnets in the VPC.
    **Range**:
    10.0.0.0/8 to 10.255.255.240/28
    172.16.0.0/12 to 172.31.255.240/28
    192.168.0.0/16 to 192.168.255.240/28
    If **cidr** is not specified, the default value is **""**.
    Constraints: The value must be an IPv4 address in CIDR format, for example, 192.168.0.0/16.
  data.[N].properties.hwc_vpc.extend_cidrs.[N]
    array<string>    Extended CIDR block of the VPC.
    Constraints: Currently, only IPv4 CIDR blocks are supported.
  data.[N].properties.hwc_vpc.status
    string    VPC status.
    **Range**:
    - **PENDING**: creating
    - **ACTIVE**: created
  data.[N].properties.hwc_vpc.project_id
    string    ID of the project to which the VPC belongs.
  data.[N].properties.hwc_vpc.enterprise_project_id
    string    ID of the enterprise project that the VPC belongs to.
    Value range: 0 to 36 characters in UUID format, with hyphens (-) included. **0** indicates the default enterprise project.
  data.[N].properties.hwc_vpc.created_at
    string    Time when the VPC was created.
    Value range: UTC time in the format of yyyy-MM-ddTHH:mm:ss.
  data.[N].properties.hwc_vpc.updated_at
    string    Time when the VPC was updated.
    Value range: UTC time in the format of yyyy-MM-ddTHH:mm:ss.
  data.[N].properties.hwc_vpc.cloud_resources.[N].resource_type
    string    Resource type.
  data.[N].properties.hwc_vpc.cloud_resources.[N].resource_count
    integer    Number of resources.
  data.[N].properties.hwc_vpc.tags.[N].key
    string    Key. The value can contain a maximum of 128 Unicode characters. The key cannot be empty. The system does not verify the character set of **key** when searching for resources. **key** cannot be empty, an empty string, or spaces. Before using **key**, delete single-byte character (SBC) spaces before and after the value.
  data.[N].properties.hwc_vpc.tags.[N].values.[N]
    array<string>    List of tag values. Each value can contain a maximum of 255 Unicode characters. Before verifying and using **values**, delete SBC spaces before and after the value.
    The value can be an empty array but cannot be left blank.
    If **values** is left blank, it indicates **any_value** (querying any value). All values of a tag key are in the OR relationship.
  data.[N].properties.hwc_subnet.id
    string    Unique ID of the security group.
  data.[N].properties.hwc_subnet.name
    string    Security group name.
  data.[N].properties.hwc_subnet.description
    string    Description of the security group.
  data.[N].properties.hwc_subnet.project_id
    string    ID of the project that the security group belongs to.
  data.[N].properties.hwc_subnet.created_at
    string    Time the security group was created.
    Value range: UTC time in the format of yyyy-MM-ddTHH:mm:ss.
  data.[N].properties.hwc_subnet.updated_at
    string    Time the security group was updated.
    Value range: UTC time in the format of yyyy-MM-ddTHH:mm:ss.
  data.[N].properties.hwc_subnet.enterprise_project_id
    string    ID of the enterprise project that the security group belongs to.
    Value range: 0 to 36 characters in UUID format, with hyphens (-) included. **0** indicates the default enterprise project.
  data.[N].properties.hwc_subnet.security_group_rules.[N].id
    string    Unique ID of the security group rule.
    Value range: standard UUID with hyphens (-).
  data.[N].properties.hwc_subnet.security_group_rules.[N].description
    string    Description of the security group rule.
  data.[N].properties.hwc_subnet.security_group_rules.[N].security_group_id
    string    The ID of the security group that contains the security rules.
  data.[N].properties.hwc_subnet.security_group_rules.[N].direction
    string    Security group rule direction.
    **Range**:
    - **ingress**: inbound direction
    -**egress**: outbound direction
  data.[N].properties.hwc_subnet.security_group_rules.[N].protocol
    string    Protocol type.
    Value range: **icmp**, **tcp**, **udp**, **icmpv6**, or an IP protocol number.
    Constraint: If this parameter is left blank, all protocols are supported. If the protocol is **icmpv6**, the IP version must be IPv6. If the protocol is **icmp**, the IP version must be IPv4.
  data.[N].properties.hwc_subnet.security_group_rules.[N].ethertype
    string    IP address protocol type.
    Value range: **IPv4** and **IPv6**
    Constraints : If this parameter is not specified, the value **IPv4** will be used by default.
  data.[N].properties.hwc_subnet.security_group_rules.[N].multiport
    string    Port range.
    Value range: The value can be a single port (80), a port range (1-30), or inconsecutive ports separated by commas (22, 3389, 80).
  data.[N].properties.hwc_subnet.security_group_rules.[N].action
    string    Policy for a security group rule to take effect.
    **Range**:
    **allow**: The traffic is allowed.
    **deny**: The traffic is denied.
    Constraints : The default value is **deny**.
  data.[N].properties.hwc_subnet.security_group_rules.[N].priority
    integer    Priority.
    Value range:1 to 100. **1**: the highest priority.
  data.[N].properties.hwc_subnet.security_group_rules.[N].remote_group_id
    string    ID of the remote security group.
    Value range: ID of an existing security group.
    Constraints: This parameter is mutually exclusive with **remote_ip_prefix** and **remote_address_group_id**.
  data.[N].properties.hwc_subnet.security_group_rules.[N].remote_ip_prefix
    string    Remote IP address.
    When direction is set to **egress**, the value is the IP address of the resources VM accesses.
    When direction is **ingress**, the value is the IP address of the device that accesses the VM.
    Value range: IP address or CIDR block.
    Constraints: This parameter is mutually exclusive with **remote_group_id** and **remote_address_group_id**.
  data.[N].properties.hwc_subnet.security_group_rules.[N].remote_address_group_id
    string    Remote address group ID.
    Value range: ID of an existing IP address group.
    Constraints: This parameter is mutually exclusive with **remote_ip_prefix** and **remote_group_id**.
  data.[N].properties.hwc_subnet.security_group_rules.[N].created_at
    string    Time when the security group rule was created.
    Value range: UTC time in the format of yyyy-MM-ddTHH:mm:ss.
  data.[N].properties.hwc_subnet.security_group_rules.[N].updated_at
    string    Time when the security group rule was updated.
    Value range: UTC time in the format of yyyy-MM-ddTHH:mm:ss.
  data.[N].properties.hwc_subnet.security_group_rules.[N].project_id
    string    ID of the project that the security group rule belongs to.
  data.[N].properties.hwc_rds.id
    string    Instance ID.
  data.[N].properties.hwc_rds.name
    string    Instance name.
  data.[N].properties.hwc_rds.protected_status
    string    DBSS status. The value can be **OPEN** or **CLOSE**.
  data.[N].properties.hwc_rds.status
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
  data.[N].properties.hwc_rds.alias
    string    Remarks of the instance.
  data.[N].properties.hwc_rds.private_ips.[N]
    array<string>    Private IP addresses. An empty string is displayed if no ECSs have been created.
  data.[N].properties.hwc_rds.private_dns_names.[N]
    array<string>    Private domain names of the instance. After an instance is created, you need to manually apply for a private zone, or the private zone is left blank.
  data.[N].properties.hwc_rds.public_ips.[N]
    array<string>    Public IP addresses.
  data.[N].properties.hwc_rds.port
    integer    Database port number.
    An RDS for MySQL instance can use ports 1024 to 65535, excluding 12017 and 33071, which are reserved for RDS system use.
    An RDS for PostgreSQL database can use ports 2100 to 9500.
    An RDS for SQL Server DB instance port is 1433 or any value from 2100 to 9500, excluding 5355 and 5985. For Microsoft SQL Server 2017 Enterprise, Standard, and Web editions, the database port cannot be 5050, 5353, or 5986.
    If this parameter is not specified, the default port is as follows:
    
    RDS for MySQL: 3306
    RDS for PostgreSQL: 5432
    RDS for SQL Server: 1433
  data.[N].properties.hwc_rds.enable_ssl
    boolean    Whether SSL is enabled.
    **true**: SSL is enabled.
    **false**: SSL is disabled.
  data.[N].properties.hwc_rds.type
    string    Instance type. **Single**: a single DB instance. **Ha**: primary/standby DB instance. **Replica**: read-only replica. ** Enterprise**: distributed instance (enterprise edition).
  data.[N].properties.hwc_rds.ha.replication_mode
    string    Replication mode for the standby instance.
    
    The value cannot be left blank.
    
    For RDS for MySQL, the value is **async** or **semisync**.
    For RDS PostgreSQL instances, the value is **async** or **sync**.
    For RDS for Microsoft SQL Server instances, the value is "sync".
    Note:
    **async**: the asynchronous replication mode.
    **semisync**: the semi-synchronous replication mode.
    **sync**: the synchronous replication.
  data.[N].properties.hwc_rds.region
    string    Region where the instance is deployed.
  data.[N].properties.hwc_rds.datastore.type
    string    DB engine. Its value is case-insensitive and can be:
    MySQL
    PostgreSQL
    SQLServer
  data.[N].properties.hwc_rds.datastore.version
    string    Database version.
  data.[N].properties.hwc_rds.datastore.complete_version
    string    Complete database version number. This parameter is returned only when the database engine is PostgreSQL.
  data.[N].properties.hwc_rds.created
    string    Creation time. The format is yyyy-mm-ddThh:mm:ssZ.
    **T** is the separator between the calendar and the hourly notation of time. **Z** indicates the time zone offset. For example, if the time zone offset is one hour, "+0100" is displayed.
    Note: This parameter is left blank when the instance is being created, but after the instance is created, this is a required field.
  data.[N].properties.hwc_rds.updated
    string    Update time. The format is the same as that of the **created** field.
    Note: This parameter is left blank when the instance is being created, but after the instance is created, this is a required field.
  data.[N].properties.hwc_rds.db_user_name
    string    Default username.
  data.[N].properties.hwc_rds.vpc_id
    string    VPC ID.
  data.[N].properties.hwc_rds.subnet_id
    string    Subnet ID.
  data.[N].properties.hwc_rds.security_group_id
    string    Security group ID.
  data.[N].properties.hwc_rds.flavor_ref
    string    Specification code.
  data.[N].properties.hwc_rds.cpu
    string    CPU size. For example, **1** indicates 1U.
  data.[N].properties.hwc_rds.mem
    string    Memory size, in GB.
  data.[N].properties.hwc_rds.volume.type
    string    Disk type.
  data.[N].properties.hwc_rds.volume.size
    integer    Disk size.
  data.[N].properties.hwc_rds.tags.[N].key
    string    Key. The value can contain a maximum of 128 Unicode characters. The key cannot be empty. The system does not verify the character set of **key** when searching for resources. **key** cannot be empty, an empty string, or spaces. Before using **key**, delete single-byte character (SBC) spaces before and after the value.
  data.[N].properties.hwc_rds.tags.[N].values.[N]
    array<string>    List of tag values. Each value can contain a maximum of 255 Unicode characters. Before verifying and using **values**, delete SBC spaces before and after the value.
    The value can be an empty array but cannot be left blank.
    If **values** is left blank, it indicates **any_value** (querying any value). All values of a tag key are in the OR relationship.
  data.[N].properties.hwc_rds.enterprise_project_id
    string    Enterprise project ID.
  data.[N].properties.hwc_rds.project_id
    string    Project ID.
  data.[N].properties.hwc_rds.switch_strategy
    string    Database switchover policy. The value can be **reliability** or **availability**, indicating the reliability first and availability first, respectively.
  data.[N].properties.hwc_rds.read_only_by_user
    boolean    Whether the instance is set to read-only. This parameter is available only to RDS for MySQL.
    **true**: The instance is set to read-only.
    **false**: The instance is not set to read-only.
  data.[N].properties.hwc_rds.backup_strategy.start_time
    string    Backup time window. Automated backups will be triggered during the backup time window.
    The current time is the UTC time.
  data.[N].properties.hwc_rds.backup_strategy.keep_days
    integer    Backup retention days.
    Value range: 0 to 732. If the value is **0**, the automated backup policy has not been configured or has been disabled. To extend the retention period, contact customer service. Automated backups can be retained for up to 2,562 days.
  data.[N].properties.hwc_rds.maintenance_window
    string    Maintenance window in the UTC format.
  data.[N].properties.hwc_rds.nodes.[N].id
    string    Node ID.
  data.[N].properties.hwc_rds.nodes.[N].name
    string    Node name.
  data.[N].properties.hwc_rds.nodes.[N].role
    string    Node type. The value can be **master**, **slave**, or **readreplica**, indicating the primary node, standby node, and read replica node, respectively.
  data.[N].properties.hwc_rds.nodes.[N].status
    string    Node status.
  data.[N].properties.hwc_rds.nodes.[N].availability_zone
    string    AZ.
  data.[N].properties.hwc_rds.related_instance.[N].id
    string    ID of the associated instance.
  data.[N].properties.hwc_rds.related_instance.[N].type
    string    Type of the associated instance.
    **replica_of**: the primary instance.
    - **replica**: read replicas.
  data.[N].properties.hwc_rds.disk_encryption_id
    string    Disk encryption key ID.
  data.[N].properties.hwc_rds.time_zone
    string    Time zone.
  data.[N].properties.hwc_rds.backup_used_space
    number    Used backup space, in GB.
    This field is returned only when you query information about a single RDS for SQL Server DB instance.
  data.[N].properties.hwc_rds.storage_used_space
    number    Used disk space, in GB.
    This field is returned only when you query information about a single RDS for SQL Server DB instance.
  data.[N].properties.hwc_rds.associated_with_ddm
    boolean    Whether this instance is associated with a DDM instance.
  data.[N].properties.hwc_rds.max_iops
    integer    Maximum IOPS of the instance disk.
    This field is returned only for SQL Server DB instances.
  data.[N].properties.hwc_rds.expiration_time
    string    Instance expiration time. The format is yyyy-mm-ddThh:mm:ssZ.
    This field is returned only in yearly/monthly scenarios.
  data.[N].properties.hwc_domain.domain_name
    string    Domain name.
  data.[N].properties.hwc_domain.expire_date
    string    Domain name expiration time, for example, 2023-01-10.
  data.[N].properties.hwc_domain.status
    string    DNS status.
  data.[N].properties.hwc_domain.audit_status
    string    Domain name ownership validation status.
    **Range**:
    **NONAUDIT**: Ownership is not validated.
    **SUCCEED**: Ownership is validated.
    **FAILED**: Ownership validation failed.
    **AUDITING**: The ownership validation request is being reviewed.
  data.[N].properties.hwc_domain.audit_unpass_reason
    string    Causes of domain name ownership validation failure.
  data.[N].properties.hwc_domain.transfer_status
    string    Ownership status.
  data.[N].properties.hwc_domain.reg_type
    string    Registration type.
    **Range**:
    **PERSONAL**: individual
    **COMPANY**: enterprise
  data.[N].properties.hwc_domain.privacy_protection
    string    Whether to enable privacy protection.
  data.[N].properties.hwc_domain.name_server.[N]
    array<string>    DNS server list.
  data.[N].properties.hwc_domain.credential_type
    string    Certificate type.
  data.[N].properties.hwc_domain.credential_id
    string    Certificate No.
  data.[N].properties.hwc_domain.registrar
    string    Domain name registrar.
  data.[N].properties.hwc_domain.contact.[N].email
    string    Email address.
  data.[N].properties.hwc_domain.contact.[N].register
    string    Domain name owner.
  data.[N].properties.hwc_domain.contact.[N].contact_name
    string    Contact person.
  data.[N].properties.hwc_domain.contact.[N].phone_num
    string    Contact phone number.
  data.[N].properties.hwc_domain.contact.[N].province
    string    Province.
  data.[N].properties.hwc_domain.contact.[N].city
    string    City.
  data.[N].properties.hwc_domain.contact.[N].address
    string    Address.
  data.[N].properties.hwc_domain.contact.[N].zip_code
    string    Postal code.
  data.[N].properties.website.value
    string    Website URL.
  data.[N].properties.website.main_domain
    string    Primary domain name.
  data.[N].properties.website.protected_status
    string    WAF enabling status. The value can be **OPEN** or **CLOSE**.
  data.[N].properties.website.is_public
    boolean    Public or private zone.
    **true**: public zone.
    **false**: private zone.
  data.[N].properties.website.remark
    string    Website remarks.
  data.[N].properties.website.name_server.[N]
    array<string>    Website server list.
  data.[N].properties.website.extend_properties.mac_addr
    string    MAC address.
  data.[N].properties.oca_ip.value
    string    Resource value.
  data.[N].properties.oca_ip.version
    string    Resource type:
    IPv4 or IPv6.
  data.[N].properties.oca_ip.network.is_public
    boolean    Public or private zone.
    **true**: public zone.
    **false**: private zone.
  data.[N].properties.oca_ip.network.partition
    string    Network zone. The value can be **OM**, **PSZ**, or **DMZ**.
  data.[N].properties.oca_ip.network.plane
    string    Network plane (special code for on-premises scenarios).
  data.[N].properties.oca_ip.network.vxlan_id
    string    Virtual network ID.
  data.[N].properties.oca_ip.remark
    string    Resource remarks.
  data.[N].properties.oca_ip.name
    string    Resource name. The default value is the resource value.
  data.[N].properties.oca_ip.relative_value
    string    Opposite value. For example, if the IP address is an IPv4 address, the value is **ipv6**.
  data.[N].properties.oca_ip.server_room
    string    Equipment rooms.
  data.[N].properties.oca_ip.server_rack
    string    Cabinet.
  data.[N].properties.oca_ip.data_center.latitude
    number    Latitude.
  data.[N].properties.oca_ip.data_center.longitude
    number    Longitude.
  data.[N].properties.oca_ip.data_center.city_code
    string    City code.
  data.[N].properties.oca_ip.data_center.country_code
    string    Country/Region code.
  data.[N].properties.oca_ip.mac_addr
    string    MAC address.
  data.[N].properties.oca_ip.important
    string    Importance level. **0**: Unimportant. **1**: Important.
  data.[N].properties.oca_ip.extend_properties.device.type
    string    Device type.
  data.[N].properties.oca_ip.extend_properties.device.model
    string    Device model.
  data.[N].properties.oca_ip.extend_properties.device.vendor.name
    string    Supplier name.
  data.[N].properties.oca_ip.extend_properties.device.vendor.is_xc
    boolean    Whether the supplier is an in-house vendor.
  data.[N].properties.oca_ip.extend_properties.system.family
    string    System type.
  data.[N].properties.oca_ip.extend_properties.system.name
    string    System name.
  data.[N].properties.oca_ip.extend_properties.system.version
    string    System version.
  data.[N].properties.oca_ip.extend_properties.system.vendor.name
    string    Supplier name.
  data.[N].properties.oca_ip.extend_properties.system.vendor.is_xc
    boolean    Whether the supplier is an in-house vendor.
  data.[N].properties.oca_ip.extend_properties.services.[N].port
    integer    Port of the application.
  data.[N].properties.oca_ip.extend_properties.services.[N].protocol
    string    Protocol.
  data.[N].properties.oca_ip.extend_properties.services.[N].name
    string    Application name.
  data.[N].properties.oca_ip.extend_properties.services.[N].version
    string    Application version.
  data.[N].properties.oca_ip.extend_properties.services.[N].vendor.name
    string    Supplier name.
  data.[N].properties.oca_ip.extend_properties.services.[N].vendor.is_xc
    boolean    Whether the supplier is an in-house vendor.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "code": "00000000",
  "data": [
    {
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
  ],
  "message": "",
  "success": true,
  "total": 6
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
