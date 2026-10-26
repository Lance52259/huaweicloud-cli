# NeutronListPorts

This API is used to query all ports accessible to the tenant submitting the request. A maximum of 2000 records can be returned for each query operation. If the number of records exceeds 2000, the pagination marker will be returned. For details, see section Pagination. 

- Service: VPC (VPC)
- API Version: v2
- Request: `GET /v2.0/ports`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --admin_state_up
    optional    boolean    query    Filter by port admin status. The value can be true or false.
  --device_id
    optional    string    query    Filter by device ID of a port.
  --device_owner
    optional    string    query    Filter by device of a port.
  --fixed_ips
    optional    array<string>    query    Filter by IP address of a port. The value can be fixed_ips=ip_address or fixed_ips=subnet_id.
  --id
    optional    string    query    Filter by port ID.
  --limit
    optional    integer    query    Number of records on each page.
  --mac_address
    optional    string    query    Filter by MAC address of a port.
  --marker
    optional    string    query    Start resource ID of pagination query. If the parameter is left blank, only resources on the first page are queried.
  --name
    optional    string    query    Filter by port name.
  --network_id
    optional    string    query    Filter by network ID of a port.
  --security_groups
    optional    array<string>    query    Filter by id of security groups.
  --status
    optional    string    query    Filter by port status. The value can be ACTIVE, BUILD, or DOWN.
  --tenant_id
    optional    string    query    Filter by project ID of a port.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VPC NeutronListPorts/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VPC NeutronListPorts/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "admin_state_up": true,
    "device_id": "value",
    "device_owner": "value",
    "fixed_ips": [
      "value1"
    ],
    "id": "value",
    "limit": 1,
    "mac_address": "value",
    "marker": "value",
    "name": "value",
    "network_id": "value",
    "security_groups": [
      "value1"
    ],
    "status": "value",
    "tenant_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud VPC NeutronListPorts/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  ports.[N].admin_state_up
    boolean    Administrative state of the port.
    The value can only be true.
  ports.[N].allowed_address_pairs.[N].ip_address
    string    IP address
    The value can be an IP address or CIDR block.
    You cannot set it to 0.0.0.0/0. Configure an independent security group for the port if parameter allowed_address_pairs has a CIDR block with a netmask length less than 24.
    If the value of parameter allowed_address_pairs is specified, parameter ip_address is mandatory.
  ports.[N].allowed_address_pairs.[N].mac_address
    string    MAC address
  ports.[N].binding:profile
    object    User-defined settings. This is an extended attribute.
    [Instructions:]
    	internal_elb: This field is of the Boolean type and is visible to common tenants. Set the value of this parameter to true only when you assign a virtual IP address to a private network load balancer. Common tenants do not have the permission to change the value of this field, which is maintained by the system. 
    Example: {"internal_elb": true}
    	disable_security_groups: This field is of the Boolean type and is visible to common tenants. The default value is false. In high-performance communication scenarios, you can set the parameter value to true, which makes this parameter to be available to common tenants. You can specify the value when creating a port. Currently, the value of this parameter can only be set to true. 
    Example: {"disable_security_groups": true}. 
    Currently, the value can only be set to true. When the value is set to true, the FWaaS function does not take effect. 
    	In the region CN North-Beijing2, the values of udp_srvports and tcp_srvports fields are strings. By default, udp_srvports and tcp_srvports are not specified. You can set udp_srvports and tcp_srvports to port numbers, which indicates that the TCP and UDP packets support highly concurrently connections. These packets are not protected by network ACL and security group rules. The udp_srvports and tcp_srvports fields can be updated concurrently. 
    	Format: 
    {"tcp_srvports": "port1 port2 port3", "udp_srvports": "port1 port2 port3"}
    You can enter a maximum of 15 port numbers for each value. Use a space to separate port numbers. The port number ranges from 1 to 65535. 
    	Example: {"tcp_srvports": "80 443", "udp_srvports": "53"}
    This example indicates that inbound TCP packets to ports 80 and 443, and inbound UDP packets to port 53 support highly concurrent connections. These packets are not protected by network ACLs and security group rules.
  ports.[N].binding:vif_details.primary_interface
    boolean    Whether this is the primary network interface of the cloud server.
  ports.[N].binding:vif_details.port_filter
    boolean    Whether the network service provides port filtering features, such as security groups and anti-MAC/IP spoofing.
  ports.[N].binding:vif_details.ovs_hybrid_plug
    boolean    Whether the OVS/bridge hybrid mode is used.
  ports.[N].binding:vif_details.vlan_id
    integer    VLAN ID of a supplementary network interface.
  ports.[N].binding:vif_details.parent_id
    string    ID of the elastic network interface that a supplementary network interface is attached to.
  ports.[N].binding:vif_details.parent_device_id
    string    Device ID of the host network interface that a supplementary network interface is attached to.
  ports.[N].binding:vnic_type
    string    Type of the bound vNIC.
     - normal: Softswitch
  ports.[N].device_id
    string    ID of the device that the port belongs to.
    This value is automatically maintained by the system and cannot be set or updated manually. The port with this field specified cannot be deleted.
  ports.[N].device_owner
    string    Device that the port belongs to (such as DHCP/Router/Nova).
    This parameter value cannot be updated. You can only set device_owner to neutron:VIP_PORT for a virtual IP address port during port creation. If this parameter of a port is not left blank, the port can only be deleted when this parameter value is neutron:VIP_PORT. The port with this field specified cannot be deleted.
  ports.[N].dns_assignment.[N].hostname
    string    Port host name.
  ports.[N].dns_assignment.[N].ip_address
    string    Port IP address.
  ports.[N].dns_assignment.[N].fqdn
    string    Private network fully qualified domain name (FQDN) of the port.
  ports.[N].dns_name
    string    Default private network domain name of the primary NIC. This is an extended attribute.
    The system automatically sets this parameter, and you are not allowed to configure or change the parameter value. Before accessing the default private network domain name, ensure that the subnet uses the DNS provided by the current system.
  ports.[N].extra_dhcp_opts.[N].opt_name
    string    Option name.
  ports.[N].extra_dhcp_opts.[N].opt_value
    string    Option value.
  ports.[N].fixed_ips.[N].ip_address
    string    Port IP address. If both the subnet ID and IP address are specified, the system allocates the IP address on the subnet to the port.
    If only the subnet ID is specified, an available IP address on the subnet is allocated to the port.
    If only an IP address is specified, the system allocates the IP address (if the IP address is valid on any subnet of the specified network) to the port.
  ports.[N].fixed_ips.[N].subnet_id
    string    ID of the subnet that the port belongs to. If both the subnet ID and IP address are specified, the system allocates the IP address on the subnet to the port.
    If only the subnet ID is specified, an available IP address on the subnet is allocated to the port.
    If only an IP address is specified, the system allocates the IP address (if the IP address is valid on any subnet of the specified network) to the port.
  ports.[N].id
    string    Port ID
  ports.[N].mac_address
    string    Port MAC address
    This value can only be dynamically assigned by the system.
  ports.[N].name
    string    Port name.
    The value can contain no more than 255 characters.
  ports.[N].network_id
    string    ID of the network that the port belongs to.
  ports.[N].port_security_enabled
    boolean    Whether the security option is enabled for the port. If the option is not enabled, the security group and DHCP snooping do not take effect.
    The value can be true (enabled) or false (disabled).
  ports.[N].security_groups.[N]
    array<string>    IDs of security groups associated with the port.
    This parameter cannot be left blank.
  ports.[N].status
    string    Port status.
    The value can be ACTIVE, BUILD, or DOWN.
    The status of a HANA SR-IOV VM port is always DOWN.
  ports.[N].tenant_id
    string    Project ID
  ports.[N].project_id
    string    Project ID
  ports.[N].created_at
    string    Time (UTC) when the resource is created.
    Format: yyyy-MM-ddTHH:mm:ss
  ports.[N].updated_at
    string    Time (UTC) when the resource is updated.
    Format: yyyy-MM-ddTHH:mm:ss
  ports_links.[N].href
    string    API link
  ports_links.[N].rel
    string    Relationship between the API link and the API version.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "ports": [
    {
      "admin_state_up": true,
      "allowed_address_pairs": [],
      "binding:vnic_type": "normal",
      "device_id": "e6c05704-c907-4cc1-8106-69b0996c43b9",
      "device_owner": "compute:az3.dc1",
      "dns_assignment": [
        {
          "fqdn": "ip-172-16-0-37.xxx.compute.internal.",
          "hostname": "ip-172-16-0-37",
          "ip_address": "172.16.0.37"
        }
      ],
      "dns_name": "ip-172-16-0-37",
      "extra_dhcp_opts": [],
      "fixed_ips": [
        {
          "ip_address": "172.16.0.37",
          "subnet_id": "b3ac1347-63f2-4e82-b853-3d86416a0db5"
        }
      ],
      "id": "7bb64706-6e46-4f94-a28a-4bc7caaab87d",
      "mac_address": "fa:16:3e:f1:0b:09",
      "name": "port_vm_50_3",
      "network_id": "a54e1b19-ce78-4b7e-b28b-d2d716cdc161",
      "port_security_enabled": true,
      "security_groups": [
        "ef69bc60-2f4b-4f97-b95b-e3b68df0c0b2"
      ],
      "status": "ACTIVE",
      "tenant_id": "6c9298ec8c874f7f99688489ab65f90e"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
