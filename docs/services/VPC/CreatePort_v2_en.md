# CreatePort

This API is used to create a port. 

- Service: VPC (VPC)
- API Version: v2
- Request: `POST /v1/{{project_id}}/ports`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --port.network_id
    required    string    body    ID of the network that the port belongs to.
    The network ID must be a real one in the network environment.
  --port.admin_state_up
    optional    boolean    body    Administrative state.
    The value can only be true. The default value is true.
  --port.allowed_address_pairs.[N].ip_address
    optional    string    body    IP address
    The value can be an IP address or CIDR block.
    You cannot set it to 0.0.0.0/0. Configure an independent security group for the port if parameter allowed_address_pairs has a CIDR block with a netmask length less than 24.
    If the value of parameter allowed_address_pairs is specified, parameter ip_address is mandatory.
  --port.allowed_address_pairs.[N].mac_address
    optional    string    body    MAC address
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
    optional    string    body    Port name
    The value can contain 0 to 255 characters, including letters, underscores (_), and hyphens (-). By default, this parameter is left blank.
  --port.security_groups.[N]
    optional    array<string>    body    Security group IDs, for example, "security_groups": ["a0608cbf-d047-4f54-8b28-cd7b59853fff"]
    The default value is the default security group.
  --port.tenant_id
    optional    string    body    ID of the project that the port belongs to.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VPC CreatePort/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VPC CreatePort/v2 --skeleton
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
      "name": "string",
      "network_id": "string",
      "security_groups": [
        {}
      ],
      "tenant_id": "string"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud VPC CreatePort/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  port.id
    string    Port ID
  port.name
    string    Port name
    The value can contain 0 to 255 characters, including letters, underscores (_), and hyphens (-).
  port.network_id
    string    ID of the network that the port belongs to.
  port.admin_state_up
    boolean    Administrative state of the port.
    The value can only be true, and the default value is true.
  port.mac_address
    string    MAC address of a port.
    The system automatically sets this parameter, and you are not allowed to configure the parameter value.
  port.fixed_ips.[N].ip_address
    string    Port IP address. If both the subnet ID and IP address are specified, the system allocates the IP address on the subnet to the port.
    If only the subnet ID is specified, an available IP address on the subnet is allocated to the port.
    If only an IP address is specified, the system allocates the IP address (if the IP address is valid on any subnet of the specified network) to the port.
  port.fixed_ips.[N].subnet_id
    string    ID of the subnet that the port belongs to. If both the subnet ID and IP address are specified, the system allocates the IP address on the subnet to the port.
    If only the subnet ID is specified, an available IP address on the subnet is allocated to the port.
    If only an IP address is specified, the system allocates the IP address (if the IP address is valid on any subnet of the specified network) to the port.
  port.device_id
    string    ID of the device that the port belongs to.
    The system automatically sets this parameter, and you are not allowed to configure or change the parameter value.
  port.device_owner
    string    Belonged device.
    The value can be network:dhcp, neutron:VIP_PORT, network:router_interface_distributed, or network:router_centralized_snat.
    The system automatically sets this parameter, and you are not allowed to configure or change the parameter value.
  port.tenant_id
    string    Project ID
  port.status
    string    Port status. The status of a HANA SR-IOV VM port is always DOWN.
    The value can be ACTIVE, BUILD, or DOWN.
  port.security_groups.[N]
    array<string>    IDs of security groups
  port.allowed_address_pairs.[N].ip_address
    string    IP address
    The value can be an IP address or CIDR block.
    You cannot set it to 0.0.0.0/0. Configure an independent security group for the port if parameter allowed_address_pairs has a CIDR block with a netmask length less than 24.
    If the value of parameter allowed_address_pairs is specified, parameter ip_address is mandatory.
  port.allowed_address_pairs.[N].mac_address
    string    MAC address
  port.extra_dhcp_opts.[N].opt_name
    string    Option name.
  port.extra_dhcp_opts.[N].opt_value
    string    Option value.
  port.binding:vnic_type
    string    Type of the bound vNIC.
    The value can be:
     - normal: Softswitch
     - direct: SR-IOV PCIe passthrough (not supported)
  port.dns_assignment.[N].hostname
    string    Port host name.
  port.dns_assignment.[N].ip_address
    string    Port IP address.
  port.dns_assignment.[N].fqdn
    string    Private network fully qualified domain name (FQDN) of the port.
  port.dns_name
    string    Default private network DNS name of the primary NIC.
    The system automatically sets this parameter, and you are not allowed to configure or change the parameter value.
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
  port.binding:profile
    object    User-defined settings. This is an extended attribute.
  port.instance_id
    string    ID of the instance to which the port belongs, for example, RDS instance ID.
    The system automatically sets this parameter, and you are not allowed to configure or change the parameter value.
  port.instance_type
    string    Type of the instance to which the port belongs, for example, RDS.
    The system automatically sets this parameter, and you are not allowed to configure or change the parameter value.
  port.port_security_enabled
    boolean    Whether the security option is enabled for the port. If the option is not enabled, the security group and DHCP snooping do not take effect.
    The value can be true (enabled) or false (disabled).
  port.zone_id
    string    AZ that the port belongs to.
  port.enable_efi
    boolean    Whether to enable efi, if the value of enable_efi is true, the port supports vRoCE. The default value is false.
  port.ipv6_bandwidth_id
    string    ID of the shared bandwidth bound to the IPv6 NIC.
    This parameter is displayed only when the shared bandwidth is bound to the IPv6 NIC.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "port": {
    "admin_state_up": "true",
    "allowed_address_pairs": [],
    "binding:vnic_type": "normal",
    "device_id": "",
    "device_owner": "",
    "dns_name": "",
    "enable_efi": "false",
    "extra_dhcp_opts": [],
    "fixed_ips": [
      {
        "ip_address": "10.128.1.10",
        "subnet_id": "70f2e74b-e660-410a-b754-0ca46744348a"
      }
    ],
    "id": "d00f9c13-412f-4855-8af3-de5d8c24cd60",
    "mac_address": "fa:16:3e:d7:f2:6c",
    "name": "test",
    "network_id": "5b808927-13c9-4e60-a4f4-ed6ffe225167",
    "security_groups": [
      "02b4e8ee-74fa-4a31-802e-5490df11245e"
    ],
    "status": "DOWN",
    "tenant_id": "43f2d1cca56a40729dcb17212482f34d"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
