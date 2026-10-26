# ListPorts

This API is used to query information about all ports, including the port ID, IP address, and associated cloud service instance.

- Service: VPC (VPC)
- API Version: v3
- Request: `GET /v3/{{project_id}}/ports`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --admin_state_up
    optional    boolean    query    **Definition**:
    Administrative status of the port.
    **Range**:
    The value can be **true** (default) or **false**.
  --allowed_address_pairs
    optional    array<string>    query    **Definition**:
    IP address and MAC address pairs of the port.
    **Range**:
    - allowed_address_pairs=ip_address={ip_address}, where {ip_address} is an IP address, for example, 192.168.21.22.
    - allowed_address_pairs=mac_address={mac_address}, where {mac_address} is a MAC address, for example, fa:16:3e:b1:da:62.
  --binding:host_id
    optional    array<string>    query    **Definition**:
    ID of the host where the port is located.
    **Range**:
    N/A
  --description
    optional    array<string>    query    **Definition**:
    Port description.
    **Range**:
    The value can contain 0 to 255 characters and cannot contain angle brackets (< or >).
  --device_id
    optional    array<string>    query    **Definition**:
    ID of the device that the port belongs to.
    **Range**:
    The value is in UUID format with hyphens (-).
  --device_owner
    optional    array<string>    query    **Definition**:
    Name of the device that the port belongs to.
    **Range**:
    - **network:dhcp**: DHCP service
    - **network:router_interface_distributed**: Subnet gateway address
    - compute:xxx: Private IP address of a cloud server network interface. *xxx* specifies the AZ name. For example, **compute:aa-bb-cc** indicates that the private IP address is used by a cloud server in the AZ aa-bb-cc.
    - **neutron:VIP_PORT**: Virtual IP address
    - **neutron:LOADBALANCERV2**: Shared load balancer
    - **neutron:LOADBALANCERV3**: Dedicated load balancer
    - **network:endpoint_interface**: VPC endpoint
    - **network:nat_gateway**: NAT gateway
    - **network:ucmp**: UCMP port, which is used by Enterprise Router
  --device_owner_prefixlike
    optional    string    query    **Definition**:
    Name prefix of the device that the port belongs to.
    **Range**:
    - **network**: Ports whose **device_owner** prefix is **network** will be filtered, such as DHCP ports.
    - **compute**: Ports whose **device_owner** prefix is **compute** will be filtered, such as network interfaces of cloud servers.
    - **neutron**: Ports whose **device_owner** prefix is **compute** will be filtered, such as virtual IP addresses.
  --fixed_ips
    optional    string    query    -
  --id
    optional    array<string>    query    **Definition**:
    Port ID.
    **Range**:
    The value is in UUID format with hyphens (-).
  --instance_id
    optional    string    query    **Definition**:
    ID of the instance that the port belongs to, for example, RDS instance ID.
    **Range**:
    N/A
  --instance_type
    optional    string    query    **Definition**:
    The type of instance that the port belongs to, for example, RDS.
    **Range**:
    N/A
  --limit
    optional    integer    query    **Definition**:
    Number of records displayed on each page.
    **Range**:
    0 to 2000
  --mac_address
    optional    array<string>    query    **Definition**:
    MAC address of the port.
    **Range**:
    N/A
  --marker
    optional    string    query    **Definition**:
    Start resource ID of pagination query. If the parameter is left blank, only resources on the first page are queried.
    **Range**:
    The value is in UUID format with hyphens (-).
  --name
    optional    array<string>    query    **Definition**:
    Port name.
    **Range**:
    The value can contain no more than 255 characters. This parameter is left blank by default.
  --network_id
    optional    string    query    **Definition**:
    ID of the network that the port belongs to.
    **Range**:
    The value is in UUID format with hyphens (-).
  --private_ips
    optional    array<string>    query    **Definition**:
    Private IP address of a port.
    **Range**:
    - private_ips=ip_address={ip_address}, where {ip_address} is an IP address, for example, 192.168.21.22.
    - private_ips=subnet_cidr_id={subnet_id}, where {subnet_id} is the ID of an IPv4 or IPv6 subnet, for example, 011fc878-5521-4654-a1ad-f5b0b5820302.
  --security_groups
    optional    array<string>    query    **Definition**:
    Security groups associated with a port.
    **Range**:
    N/A
  --status
    optional    string    query    **Definition**:
    Port status.
    **Range**:
    - **ACTIVE**: The port is active and can be used for communications.
    - **BUILD**: The port is being created or configured.
    - **DOWN**: The port is inactive and cannot be used for communications. The status of a HANA SR-IOV VM port is always **DOWN**.
  --virsubnet_id
    optional    array<string>    query    **Definition**:
    ID of the virtual subnet that the port belongs to.
    **Range**:
    The value is in UUID format with hyphens (-).
  --vpc_id
    optional    array<string>    query    **Definition**:
    ID of the VPC that the port belongs to.
    **Range**:
    The value is in UUID format with hyphens (-).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VPC ListPorts/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VPC ListPorts/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "admin_state_up": true,
    "allowed_address_pairs": [
      "value1"
    ],
    "binding:host_id": [
      "value1"
    ],
    "description": [
      "value1"
    ],
    "device_id": [
      "value1"
    ],
    "device_owner": [
      "value1"
    ],
    "device_owner_prefixlike": "value",
    "fixed_ips": "value",
    "id": [
      "value1"
    ],
    "instance_id": "value",
    "instance_type": "value",
    "limit": 1,
    "mac_address": [
      "value1"
    ],
    "marker": "value",
    "name": [
      "value1"
    ],
    "network_id": "value",
    "private_ips": [
      "value1"
    ],
    "security_groups": [
      "value1"
    ],
    "status": "value",
    "virsubnet_id": [
      "value1"
    ],
    "vpc_id": [
      "value1"
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud VPC ListPorts/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  ports.[N].admin_state_up
    boolean    **Definition**:
    Administrative state of this port.
    **Range**:
    The value can be **true** (default) or **false**
  ports.[N].binding:host_id
    string    **Definition**:
    ID of the host where the port is located.
    **Range**:
    N/A
  ports.[N].binding:profile
    object    **Definition**:
    User-defined information of the port.
    **Range**:
    N/A
  ports.[N].binding:vif_details.primary_interface
    boolean    **Definition**:
    Whether this is the primary network interface of the cloud server.
    **Range**:
    - true: This is the primary network interface of the cloud server.
    - false: This is not the primary network interface of the cloud server.
  ports.[N].binding:vif_details.port_filter
    boolean    **Definition**:
    Whether the network service provides port filtering features, such as security groups and anti-MAC/IP spoofing.
    **Range**:
    - true: The network service provides port filtering features.
    - false: The network service does not provide port filtering features.
  ports.[N].binding:vif_details.ovs_hybrid_plug
    boolean    **Definition**:
    Whether the OVS/bridge hybrid mode is used.
    **Range**:
    - true: The OVS/bridge hybrid mode is used.
    - false: The OVS/bridge hybrid mode is not used.
  ports.[N].binding:vif_details.vlan_id
    integer    **Definition**:
    VLAN ID of a supplementary network interface.
    **Range**:
    N/A
  ports.[N].binding:vif_details.parent_id
    string    **Definition**:
    ID of the elastic network interface that a supplementary network interface is attached to.
    **Range**:
    N/A
  ports.[N].binding:vif_details.parent_device_id
    string    **Definition**:
    Device ID of the host network interface that a supplementary network interface is attached to.
    **Range**:
    N/A
  ports.[N].binding:vif_type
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
  ports.[N].binding:vnic_type
    string    **Definition**:
    Type of the bound vNIC.
    **Range**:
    - normal: softswitch.
    - direct: SR-IOV PCIe passthrough (not supported).
    - baremetal: used for bare metal servers.
  ports.[N].created_at
    string    **Definition**:
    Time when the port was created.
    **Range**:
    The value is a UTC time in the format of *yyyy-MM-ddTHH:mm:ss*.
  ports.[N].updated_at
    string    **Definition**:
    Time when the port was last updated.
    **Range**:
    The value is a UTC time in the format of *yyyy-MM-ddTHH:mm:ss*.
  ports.[N].description
    string    **Definition**:
    Port description.
    **Range**:
    The value can contain 0 to 255 characters and cannot contain angle brackets (< or >).
  ports.[N].device_id
    string    **Definition**:
    ID of the device that the port belongs to.
    **Range**:
    The value is in UUID format with hyphens (-).
  ports.[N].device_owner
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
  ports.[N].ecs_flavor
    string    **Definition**:
    Flavor of the ECS that the port belongs to.
    **Range**:
    N/A
  ports.[N].id
    string    **Definition**:
    Port ID.
    **Range**:
    The value is in UUID format with hyphens (-).
  ports.[N].instance_id
    string    **Definition**:
    ID of the instance that the port belongs to, for example, RDS instance ID.
    **Range**:
    N/A
  ports.[N].instance_type
    string    **Definition**:
    The type of instance that the port belongs to, for example, RDS.
    **Range**:
    N/A
  ports.[N].mac_address
    string    **Definition**:
    MAC address of the port.
    **Range**:
    N/A
  ports.[N].name
    string    **Definition**:
    Port name.
    **Range**:
    The value can contain no more than 255 characters. This parameter is left blank by default.
  ports.[N].port_security_enabled
    boolean    **Definition**:
    Whether the security option is enabled for a port. If the option is not enabled, the security group and DHCP snooping do not take effect.
    **Range**:
    - true: The security option is enabled for a port.
    - false: The security option is not enabled for a port.
  ports.[N].private_ips.[N].subnet_cidr_id
    string    ID of the subnet that the port belongs to.
  ports.[N].private_ips.[N].ip_address
    string    Port IP address.
  ports.[N].project_id
    string    **Definition**:
    ID of the project that the port belongs to.
    **Range**:
    N/A
  ports.[N].security_groups.[N]
    array<string>    **Definition**:
    Security groups bound to a port.
    **Range**:
    N/A
  ports.[N].status
    string    **Definition**:
    Port status.
    **Range**:
    - ACTIVE: The port is active and can be used for communications.
    - BUILD: The port is being created or configured.
    - DOWN: The port is inactive and cannot be used for communications. The status of a HANA SR-IOV VM port is always **DOWN**.
  ports.[N].tenant_id
    string    **Definition**:
    ID of the tenant that the port belongs to.
    **Range**:
    N/A
  ports.[N].virsubnet_id
    string    **Definition**:
    ID of the virtual subnet that the port belongs to.
    **Range**:
    The value is in UUID format with hyphens (-).
  ports.[N].vpc_id
    string    **Definition**:
    ID of the VPC that the port belongs to.
    **Range**:
    The value is in UUID format with hyphens (-).
  ports.[N].vpc_tenant_id
    string    **Definition**:
    Tenant ID of the VPC that the port belongs to.
    **Range**:
    N/A
  ports.[N].vtep_ip
    string    **Definition**:
    VTEP IP address of the port, that is, the IP address of the virtual tunnel endpoint.
    **Range**:
    N/A
  ports.[N].enable_efi
    boolean    **Definition**:
    Whether to enable **efi**. If **efi** is enabled, the port supports vRoCE.
    **Range**:
    - true: **efi** is enabled.
    - false: **efi** is disabled.
  ports.[N].scope
    string    **Definition**:
    Scope of the subnet where the port is located (edge cloud scenario).
    **Range**:
    - center: The subnet is in a central AZ.
    - {publicBorderGroup}: The subnet is in a public border group. The public border group limits the AZs of a subnet but it can have multiple edge AZs associated.
  ports.[N].zone_id
    string    **Definition**:
    ID of the AZ that the port belongs to.
    **Range**:
    N/A
  ports.[N].binding:migration_info
    object    **Definition**:
    Information about the destination node where the port is migrated, including **binding:vif_details** and **binding:vif_type** of the destination node.
    **Range**:
    N/A
  ports.[N].extra_dhcp_opts.[N].opt_name
    string    **Definition**:
    DHCP attribute name. This is the name of additional control information or network configuration parameter transmitted when the DHCP server allocates IP addresses to clients.
    **Range**:
    N/A.
  ports.[N].extra_dhcp_opts.[N].opt_value
    string    **Definition**:
    DHCP attribute value. This is the value of additional control information or network configuration parameter transmitted when the DHCP server allocates IP addresses to clients.
    **Range**:
    N/A.
  ports.[N].position_type
    string    **Definition**:
    Location type of the port in the edge scenario.
    **Range**:
    Default Value: **center**
  ports.[N].instance_info
    object    **Definition**:
    Information about the instance with the port bound.
    **Range**:
    N/A
  ports.[N].tags.[N].key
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
  ports.[N].tags.[N].value
    string    **Definition**:
    Tag value.
    **Range**:
      - Each value can contain a maximum of 255 Unicode characters and can be left blank.
      - The value can contain: 
    	 - Letters
        - Digits
        - Special characters: underscores (_), periods (.), colons (:), plus signs (+), hyphens (-), and equal signs (=)
        - Chinese characters
  ports.[N].allowed_address_pairs.[N].ip_address
    string    IP address.
    The value can be an IP address or CIDR block.
    You cannot set it to 0.0.0.0/0. Configure an independent security group for the port if parameter allowed_address_pairs has a CIDR block with a netmask length less than 24.
    If the value of parameter allowed_address_pairs is specified, parameter ip_address is mandatory.
  ports.[N].allowed_address_pairs.[N].mac_address
    string    MAC address
  request_id
    string    **Definition**:
    Request ID.
    **Range**:
    N/A.
  page_info.previous_marker
    string    First record on the current page
  page_info.current_count
    integer    Total number of records on the current page
  page_info.next_marker
    string    Last record on the current page. This parameter does not exist if the page is the last one.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "page_info": {
    "current_count": 2,
    "previous_marker": "b48145e3-3d89-4dbc-a2f3-98dfac3fbce5"
  },
  "ports": [
    {
      "admin_state_up": true,
      "allowed_address_pairs": [],
      "binding:host_id": "",
      "binding:migration_info": {},
      "binding:profile": {},
      "binding:vif_details": {},
      "binding:vif_type": "unbound",
      "binding:vnic_type": "normal",
      "created_at": "2025-11-27T02:19:40",
      "description": "",
      "device_id": "",
      "device_owner": "",
      "ecs_flavor": "",
      "enable_efi": false,
      "extra_dhcp_opts": [],
      "id": "b48145e3-3d89-4dbc-a2f3-98dfac3fbce5",
      "instance_id": "",
      "instance_type": "",
      "mac_address": "fa:16:3e:66:d5:93",
      "name": "port-1",
      "port_security_enabled": true,
      "position_type": "center",
      "private_ips": [
        {
          "ip_address": "192.168.23.213",
          "subnet_cidr_id": "0ab40e38-edd2-46ff-bfec-d092d417275b"
        }
      ],
      "project_id": "11e8dd119c77479db890e266e68c1ecf",
      "scope": "center",
      "security_groups": [
        "dc0c44a8-4336-4f6d-a31a-b299ff2f394b"
      ],
      "status": "DOWN",
      "tags": [],
      "updated_at": "2025-11-27T02:19:40",
      "virsubnet_id": "26c31230-6c2e-4dc3-b423-97ea75abac7c",
      "vpc_id": "1e8a8ea6-c641-4461-810c-5851868f98be",
      "vpc_tenant_id": "11e8dd119c77479db890e266e68c1ecf",
      "zone_id": ""
    },
    {
      "admin_state_up": true,
      "allowed_address_pairs": [
        {
          "ip_address": "1.1.1.1/0",
          "mac_address": "fa:16:3e:74:f9:04"
        }
      ],
      "binding:host_id": "",
      "binding:migration_info": {},
      "binding:profile": {},
      "binding:vif_details": {},
      "binding:vif_type": "unbound",
      "binding:vnic_type": "normal",
      "created_at": "2023-07-31T07:16:08",
      "description": "",
      "device_id": "",
      "device_owner": "",
      "ecs_flavor": "",
      "enable_efi": false,
      "extra_dhcp_opts": [],
      "id": "96af0e0b-b4cc-43b3-95b7-0860995bd09f",
      "instance_id": "",
      "instance_type": "",
      "mac_address": "fa:16:3e:74:f9:04",
      "name": "port-2",
      "port_security_enabled": true,
      "position_type": "center",
      "private_ips": [
        {
          "ip_address": "192.168.45.56",
          "subnet_cidr_id": "d369c69b-d648-4989-87be-e2c493d96f9b"
        }
      ],
      "project_id": "11e8dd119c77479db890e266e68c1ecf",
      "scope": "center",
      "security_groups": [
        "bec88803-676d-4f20-a0b2-e231e9474e80"
      ],
      "status": "DOWN",
      "tags": [],
      "updated_at": "2025-07-03T11:40:53",
      "virsubnet_id": "1bcac697-e9e4-4d46-bf53-02053a98e299",
      "vpc_id": "a86319e7-8c6e-4d3c-aebc-6227a19debcc",
      "vpc_tenant_id": "11e8dd119c77479db890e266e68c1ecf",
      "zone_id": ""
    }
  ],
  "request_id": "45c58a32dd0619b9ba6ee29fd1d09fa2"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
