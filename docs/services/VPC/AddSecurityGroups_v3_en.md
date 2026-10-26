# AddSecurityGroups

This API is used to add security groups to port

- Service: VPC (VPC)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/ports/{{port_id}}/insert-security-groups`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --port_id
    required    string    path    Port ID
  --port.security_groups.[N]
    required    array<string>    body    The list of IDs of security groups.
    For example, "security_groups": ["a0608cbf-d047-4f54-8b28-cd7b59853fff"]
  --dry_run
    optional    boolean    body    Whether to only check the request.
    Value range:
    -true: A check request will be sent and the security groups will not be added to the port. Check items include mandatory parameters, request format, and constraints. If the check fails, the system returns an error. If the check succeeds, response code 202 will be returned.
    -false (default value): A request will be sent and the security groups will be added to the port.
  --port.index
    optional    integer    body    Position where the security group is inserted. The value starts from 0.
    For example:
      1. To insert the new security group to the first place in the associated security group list, set index to 0.
      2. To insert the new security group to the end of the nth security group in the associated security group list, set index to n.
    By default, the new security group is inserted to the end of the security group list associated with the port.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VPC AddSecurityGroups/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VPC AddSecurityGroups/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "dry_run": true,
    "port": {
      "index": 1,
      "security_groups": [
        {}
      ]
    }
  },
  "path": {
    "port_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud VPC AddSecurityGroups/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    Request ID
  port.admin_state_up
    boolean    **Definition**:
    Administrative state of this port.
    **Range**:
    The value can be **true** (default) or **false**
  port.binding:host_id
    string    **Definition**:
    ID of the host where the port is located.
    **Range**:
    N/A
  port.binding:profile
    object    **Definition**:
    User-defined information of the port.
    **Range**:
    N/A
  port.binding:vif_details.primary_interface
    boolean    **Definition**:
    Whether this is the primary network interface of the cloud server.
    **Range**:
    - true: This is the primary network interface of the cloud server.
    - false: This is not the primary network interface of the cloud server.
  port.binding:vif_details.port_filter
    boolean    **Definition**:
    Whether the network service provides port filtering features, such as security groups and anti-MAC/IP spoofing.
    **Range**:
    - true: The network service provides port filtering features.
    - false: The network service does not provide port filtering features.
  port.binding:vif_details.ovs_hybrid_plug
    boolean    **Definition**:
    Whether the OVS/bridge hybrid mode is used.
    **Range**:
    - true: The OVS/bridge hybrid mode is used.
    - false: The OVS/bridge hybrid mode is not used.
  port.binding:vif_details.vlan_id
    integer    **Definition**:
    VLAN ID of a supplementary network interface.
    **Range**:
    N/A
  port.binding:vif_details.parent_id
    string    **Definition**:
    ID of the elastic network interface that a supplementary network interface is attached to.
    **Range**:
    N/A
  port.binding:vif_details.parent_device_id
    string    **Definition**:
    Device ID of the host network interface that a supplementary network interface is attached to.
    **Range**:
    N/A
  port.binding:vif_type
    string    **Definition**:
    Virtual interface type of the port. The value can be **ovs**, **hw_veb**, or others. This is an extended attribute.
    **Range**:
    - **ovs**: Open vSwitch (OVS) is used as the virtual switch.
    - **bridge**: Linux kernel bridge is used to implement the virtual network.
    - **hw_veb**: Hardware Virtual Ethernet Bridge, which is usually used for physical network interfaces that support SR-IOV.
    - **vhostuser**: The vhost-user protocol uses Unix domain sockets to communicate with external virtual switches.
    - **distributed**: Distributed virtual switches.
    - **binding_failed**: The port binding failed.
    - **unbound**: The port is not bound to any network backend.
  port.binding:vnic_type
    string    **Definition**:
    Type of the bound vNIC.
    **Range**:
    - normal: softswitch.
    - direct: SR-IOV PCIe passthrough (not supported).
    - baremetal: used for bare metal servers.
  port.created_at
    string    **Definition**:
    Time when the port was created.
    **Range**:
    The value is a UTC time in the format of *yyyy-MM-ddTHH:mm:ss*.
  port.updated_at
    string    **Definition**:
    Time when the port was last updated.
    **Range**:
    The value is a UTC time in the format of *yyyy-MM-ddTHH:mm:ss*.
  port.description
    string    **Definition**:
    Port description.
    **Range**:
    The value can contain 0 to 255 characters and cannot contain angle brackets (< or >).
  port.device_id
    string    **Definition**:
    ID of the device that the port belongs to.
    **Range**:
    The value is in UUID format with hyphens (-).
  port.device_owner
    string    **Definition**:
    Name of the device that the port belongs to.
    **Range**:
    - network:dhcp: DHCP service
    - network:router_interface_distributed: Subnet gateway address
    - compute:xxx: Private IP address of a cloud server network interface. *XXX* specifies the AZ name. For example, **compute:aa-bb-cc** indicates that the private IP address is used by a cloud server in the AZ aa-bb-cc.
    - neutron:VIP_PORT: Virtual IP address
    - neutron:LOADBALANCERV2: Shared load balancer
    - neutron:LOADBALANCERV3: Dedicated load balancer
    - network:endpoint_interface: VPC endpoint
    - network:nat_gateway: NAT gateway
    - network:ucmp: UCMP port, which is used by Enterprise Router.
  port.ecs_flavor
    string    **Definition**:
    Flavor of the ECS that the port belongs to.
    **Range**:
    N/A
  port.id
    string    **Definition**:
    Port ID.
    **Range**:
    The value is in UUID format with hyphens (-).
  port.instance_id
    string    **Definition**:
    ID of the instance that the port belongs to, for example, RDS instance ID.
    **Range**:
    N/A
  port.instance_type
    string    **Definition**:
    The type of instance that the port belongs to, for example, RDS.
    **Range**:
    N/A
  port.mac_address
    string    **Definition**:
    MAC address of the port.
    **Range**:
    N/A
  port.name
    string    **Definition**:
    Port name.
    **Range**:
    The value can contain no more than 255 characters. This parameter is left blank by default.
  port.port_security_enabled
    boolean    **Definition**:
    Whether the security option is enabled for a port. If the option is not enabled, the security group and DHCP snooping do not take effect.
    **Range**:
    - true: The security option is enabled for a port.
    - false: The security option is not enabled for a port.
  port.private_ips.[N].subnet_cidr_id
    string    ID of the subnet that the port belongs to.
  port.private_ips.[N].ip_address
    string    Port IP address.
  port.project_id
    string    **Definition**:
    ID of the project that the port belongs to.
    **Range**:
    N/A
  port.security_groups.[N]
    array<string>    **Definition**:
    Security groups bound to a port.
    **Range**:
    N/A
  port.status
    string    **Definition**:
    Port status.
    **Range**:
    - ACTIVE: The port is active and can be used for communications.
    - BUILD: The port is being created or configured.
    - DOWN: The port is inactive and cannot be used for communications. The status of a HANA SR-IOV VM port is always **DOWN**.
  port.tenant_id
    string    **Definition**:
    ID of the tenant that the port belongs to.
    **Range**:
    N/A
  port.virsubnet_id
    string    **Definition**:
    ID of the virtual subnet that the port belongs to.
    **Range**:
    The value is in UUID format with hyphens (-).
  port.vpc_id
    string    **Definition**:
    ID of the VPC that the port belongs to.
    **Range**:
    The value is in UUID format with hyphens (-).
  port.vpc_tenant_id
    string    **Definition**:
    Tenant ID of the VPC that the port belongs to.
    **Range**:
    N/A
  port.vtep_ip
    string    **Definition**:
    VTEP IP address of the port, that is, the IP address of the virtual tunnel endpoint.
    **Range**:
    N/A
  port.enable_efi
    boolean    **Definition**:
    Whether to enable **efi**. If **efi** is enabled, the port supports vRoCE.
    **Range**:
    - true: **efi** is enabled.
    - false: **efi** is disabled.
  port.scope
    string    **Definition**:
    Scope of the subnet where the port is located (edge cloud scenario).
    **Range**:
    - center: The subnet is in a central AZ.
    - {publicBorderGroup}: The subnet is in a public border group. The public border group limits the AZs of a subnet but it can have multiple edge AZs associated.
  port.zone_id
    string    **Definition**:
    ID of the AZ that the port belongs to.
    **Range**:
    N/A
  port.binding:migration_info
    object    **Definition**:
    Information about the destination node where the port is migrated, including **binding:vif_details** and **binding:vif_type** of the destination node.
    **Range**:
    N/A
  port.extra_dhcp_opts.[N].opt_name
    string    **Definition**:
    DHCP attribute name. This is the name of additional control information or network configuration parameter transmitted when the DHCP server allocates IP addresses to clients.
    **Range**:
    N/A.
  port.extra_dhcp_opts.[N].opt_value
    string    **Definition**:
    DHCP attribute value. This is the value of additional control information or network configuration parameter transmitted when the DHCP server allocates IP addresses to clients.
    **Range**:
    N/A.
  port.position_type
    string    **Definition**:
    Location type of the port in the edge scenario.
    **Range**:
    Default Value: **center**
  port.instance_info
    object    **Definition**:
    Information about the instance with the port bound.
    **Range**:
    N/A
  port.tags.[N].key
    string    **Definition**:
    Tag key.
    **Range**:
      - A tag key can contain a maximum of 128 Unicode characters and cannot be left blank.
      - Each tag key of a resource must be unique.
      - The value can contain: 
    	 - Letters
        - Digits
        - Special characters: underscores (_), periods (.), colons (:), plus signs (+), hyphens (-), and equal signs (=)
        - Chinese characters
  port.tags.[N].value
    string    **Definition**:
    Tag value.
    **Range**:
      - Each value can contain a maximum of 255 Unicode characters and can be left blank.
      - The value can contain: 
    	 - Letters
        - Digits
        - Special characters: underscores (_), periods (.), colons (:), plus signs (+), hyphens (-), and equal signs (=)
        - Chinese characters
  port.allowed_address_pairs.[N].ip_address
    string    IP address.
    The value can be an IP address or CIDR block.
    You cannot set it to 0.0.0.0/0. Configure an independent security group for the port if parameter allowed_address_pairs has a CIDR block with a netmask length less than 24.
    If the value of parameter allowed_address_pairs is specified, parameter ip_address is mandatory.
  port.allowed_address_pairs.[N].mac_address
    string    MAC address
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "port": {
    "admin_state_up": true,
    "allowed_address_pairs": [],
    "binding:host_id": "",
    "binding:migration_info": {},
    "binding:profile": {},
    "binding:vif_details": {},
    "binding:vif_type": "unbound",
    "binding:vnic_type": "normal",
    "created_at": "2023-05-10T01:35:02",
    "description": "",
    "device_id": "",
    "device_owner": "",
    "ecs_flavor": "",
    "enable_efi": false,
    "extra_dhcp_opts": [],
    "id": "99fd0c77-56b4-4bf6-8365-df352e45d5fc",
    "instance_id": "",
    "instance_info": null,
    "instance_type": "",
    "mac_address": "fa:16:3e:1f:17:df",
    "name": "",
    "port_security_enabled": true,
    "position_type": "center",
    "private_ips": [
      {
        "ip_address": "192.168.158.228",
        "subnet_cidr_id": "ffe98087-6d4f-45cd-988b-1c87f75d2d53"
      }
    ],
    "project_id": "f5dab68cd75740e68c599e9af5fe0aed",
    "scope": "center",
    "security_groups": [
      "567be4e3-d171-46ce-9e8a-c15e91cfe86a",
      "8edd3747-ccd4-49a1-82b9-a165eec314b4",
      "6c2d4540-3b7d-4207-a319-a7231b439995",
      "4940b983-5992-4663-bed9-d1d1e15d1009"
    ],
    "status": "DOWN",
    "tags": [],
    "updated_at": "2023-05-10T01:35:02",
    "virsubnet_id": "3847b263-2370-45c0-8236-38a1de568049",
    "vpc_id": null,
    "vpc_tenant_id": null,
    "vtep_ip": null,
    "zone_id": ""
  },
  "request_id": "458691c0-7db2-43d8-9400-053800c5ff53"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
