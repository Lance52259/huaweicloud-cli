# NeutronCreatePort

This API is used to create a port. 

- Service: VPC (VPC)
- API Version: v2
- Request: `POST /v2.0/ports`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --port.network_id
    required    string    body    ID of the network that the port belongs to.
  --port.admin_state_up
    optional    boolean    body    Specifies the administrative status.
    The value can only be true.
  --port.allowed_address_pairs.[N].ip_address
    optional    string    body    IP address
    The value can be an IP address or CIDR block.
    You cannot set it to 0.0.0.0/0. Configure an independent security group for the port if parameter allowed_address_pairs has a CIDR block with a netmask length less than 24.
    If the value of parameter allowed_address_pairs is specified, parameter ip_address is mandatory.
  --port.allowed_address_pairs.[N].mac_address
    optional    string    body    MAC address
  --port.binding:profile.{*}
    optional    object    body    User-defined settings. This is an extended attribute.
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
  --port.binding:vnic_type
    optional    string    body    Type of the bound vNIC.
     - normal: Softswitch
  --port.device_owner
    optional    string    body    Device that the port belongs to.
    Currently, only "" and neutron:VIP_PORT are supported. neutron:VIP_PORT indicates a virtual IP address.
  --port.extra_dhcp_opts.[N].opt_name
    optional    string    body    Option name.
  --port.extra_dhcp_opts.[N].opt_value
    optional    string    body    Option value.
  --port.fixed_ips.[N].ip_address
    optional    string    body    Port IP address. If both the subnet ID and IP address are specified, the system allocates the IP address on the subnet to the port.
    If only the subnet ID is specified, an available IP address on the subnet is allocated to the port.
    If only an IP address is specified, the system allocates the IP address (if the IP address is valid on any subnet of the specified network) to the port.
  --port.fixed_ips.[N].subnet_id
    optional    string    body    ID of the subnet that the port belongs to. If both the subnet ID and IP address are specified, the system allocates the IP address on the subnet to the port.
    If only the subnet ID is specified, an available IP address on the subnet is allocated to the port.
    If only an IP address is specified, the system allocates the IP address (if the IP address is valid on any subnet of the specified network) to the port.
  --port.name
    optional    string    body    Port name.
    The value can contain no more than 255 characters.
  --port.port_security_enabled
    optional    boolean    body    Whether the security option is enabled for the port. If the option is not enabled, the security group and DHCP snooping do not take effect.
    The value can be true (enabled) or false (disabled).
  --port.security_groups.[N]
    optional    array<string>    body    IDs of security groups associated with the port.
    This parameter cannot be left blank.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VPC NeutronCreatePort/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VPC NeutronCreatePort/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "port": {
      "admin_state_up": true,
      "allowed_address_pairs": [
        {
          "ip_address": "string",
          "mac_address": "string"
        }
      ],
      "binding:profile": {
        "{*}": "value"
      },
      "binding:vnic_type": "string",
      "device_owner": "string",
      "extra_dhcp_opts": [
        {
          "opt_name": "string",
          "opt_value": "string"
        }
      ],
      "fixed_ips": [
        {
          "ip_address": "192.168.0.24",
          "subnet_id": "string"
        }
      ],
      "name": "port-test",
      "network_id": "string",
      "port_security_enabled": true,
      "security_groups": [
        {}
      ]
    }
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud VPC NeutronCreatePort/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  port.admin_state_up
    boolean    Administrative state of the port.
    The value can only be true.
  port.allowed_address_pairs.[N].ip_address
    string    IP address
    The value can be an IP address or CIDR block.
    You cannot set it to 0.0.0.0/0. Configure an independent security group for the port if parameter allowed_address_pairs has a CIDR block with a netmask length less than 24.
    If the value of parameter allowed_address_pairs is specified, parameter ip_address is mandatory.
  port.allowed_address_pairs.[N].mac_address
    string    MAC address
  port.binding:profile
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
  port.binding:vif_details.primary_interface
    boolean    Whether this is the primary network interface of the cloud server.
  port.binding:vif_details.port_filter
    boolean    Whether the network service provides port filtering features, such as security groups and anti-MAC/IP spoofing.
  port.binding:vif_details.ovs_hybrid_plug
    boolean    Whether the OVS/bridge hybrid mode is used.
  port.binding:vif_details.vlan_id
    integer    VLAN ID of a supplementary network interface.
  port.binding:vif_details.parent_id
    string    ID of the elastic network interface that a supplementary network interface is attached to.
  port.binding:vif_details.parent_device_id
    string    Device ID of the host network interface that a supplementary network interface is attached to.
  port.binding:vnic_type
    string    Type of the bound vNIC.
     - normal: Softswitch
  port.device_id
    string    ID of the device that the port belongs to.
    This value is automatically maintained by the system and cannot be set or updated manually. The port with this field specified cannot be deleted.
  port.device_owner
    string    Device that the port belongs to (such as DHCP/Router/Nova).
    This parameter value cannot be updated. You can only set device_owner to neutron:VIP_PORT for a virtual IP address port during port creation. If this parameter of a port is not left blank, the port can only be deleted when this parameter value is neutron:VIP_PORT. The port with this field specified cannot be deleted.
  port.dns_assignment.[N].hostname
    string    Port host name.
  port.dns_assignment.[N].ip_address
    string    Port IP address.
  port.dns_assignment.[N].fqdn
    string    Private network fully qualified domain name (FQDN) of the port.
  port.dns_name
    string    Default private network domain name of the primary NIC. This is an extended attribute.
    The system automatically sets this parameter, and you are not allowed to configure or change the parameter value. Before accessing the default private network domain name, ensure that the subnet uses the DNS provided by the current system.
  port.extra_dhcp_opts.[N].opt_name
    string    Option name.
  port.extra_dhcp_opts.[N].opt_value
    string    Option value.
  port.fixed_ips.[N].ip_address
    string    Port IP address. If both the subnet ID and IP address are specified, the system allocates the IP address on the subnet to the port.
    If only the subnet ID is specified, an available IP address on the subnet is allocated to the port.
    If only an IP address is specified, the system allocates the IP address (if the IP address is valid on any subnet of the specified network) to the port.
  port.fixed_ips.[N].subnet_id
    string    ID of the subnet that the port belongs to. If both the subnet ID and IP address are specified, the system allocates the IP address on the subnet to the port.
    If only the subnet ID is specified, an available IP address on the subnet is allocated to the port.
    If only an IP address is specified, the system allocates the IP address (if the IP address is valid on any subnet of the specified network) to the port.
  port.id
    string    Port ID
  port.mac_address
    string    Port MAC address
    This value can only be dynamically assigned by the system.
  port.name
    string    Port name.
    The value can contain no more than 255 characters.
  port.network_id
    string    ID of the network that the port belongs to.
  port.port_security_enabled
    boolean    Whether the security option is enabled for the port. If the option is not enabled, the security group and DHCP snooping do not take effect.
    The value can be true (enabled) or false (disabled).
  port.security_groups.[N]
    array<string>    IDs of security groups associated with the port.
    This parameter cannot be left blank.
  port.status
    string    Port status.
    The value can be ACTIVE, BUILD, or DOWN.
    The status of a HANA SR-IOV VM port is always DOWN.
  port.tenant_id
    string    Project ID
  port.project_id
    string    Project ID
  port.created_at
    string    Time (UTC) when the resource is created.
    Format: yyyy-MM-ddTHH:mm:ss
  port.updated_at
    string    Time (UTC) when the resource is updated.
    Format: yyyy-MM-ddTHH:mm:ss
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "port": {
    "admin_state_up": true,
    "allowed_address_pairs": [],
    "binding:profile": {},
    "binding:vif_details": {},
    "binding:vnic_type": "normal",
    "created_at": "2018-09-20T01:45:26",
    "device_id": "",
    "device_owner": "",
    "extra_dhcp_opts": [],
    "fixed_ips": [],
    "id": "a7d98f3c-b42f-460b-96a1-07601e145961",
    "mac_address": "fa:16:3e:01:f7:90",
    "name": "port-test",
    "network_id": "00ae08c5-f727-49ab-ad4b-b069398aa171",
    "port_security_enabled": true,
    "project_id": "db82c9e1415a464ea68048baa8acc6b8",
    "security_groups": [
      "d0d58aa9-cda9-414c-9c52-6c3daf8534e6"
    ],
    "status": "DOWN",
    "tenant_id": "db82c9e1415a464ea68048baa8acc6b8",
    "updated_at": "2018-09-20T01:45:26"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
