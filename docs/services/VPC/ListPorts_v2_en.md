# ListPorts

This API can be used to query all ports accessible to the tenant submitting the request. A maximum of 2000 records can be returned for each query. 

- Service: VPC (VPC)
- API Version: v2
- Request: `GET /v1/{{project_id}}/ports`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --admin_state_up
    optional    boolean    query    Filter by administrative state.
  --device_id
    optional    string    query    Filter by device ID.
  --device_owner
    optional    string    query    Filter by device owner.
  --enable_efi
    optional    boolean    query    Filter by whether to enable efi.
  --enterprise_project_id
    optional    string    query    Enterprise project ID, which is used for permissions management based on enterprise projects.
    
    The value is 0 or a string that contains a maximum of 36 characters in UUID format with hyphens (-). Value 0 indicates the default enterprise project.
    
    To obtain the ports bound to all enterprise projects of the user, set all_granted_eps.
  --fixed_ips
    optional    array<string>    query    Filter by fixed_ips=ip_address or fixed_ips=subnet_id.
  --id
    optional    array<string>    query    Filter by port ID.
  --limit
    optional    integer    query    Number of records on each page.
  --mac_address
    optional    string    query    Filter by MAC address.
  --marker
    optional    string    query    Start resource ID of pagination query. If the parameter is left blank, only resources on the first page are queried.
  --name
    optional    string    query    Filter by name.
    
    The name can contain a maximum of 255 characters.
  --network_id
    optional    string    query    Filter by network ID.
  --security_groups
    optional    array<string>    query    Filter by id of security groups.
  --status
    optional    string    query    Filter by status.
    
    The value can be ACTIVE, BUILD, or DOWN.
  --zone_id
    optional    string    query    AZ that the port belongs to.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VPC ListPorts/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VPC ListPorts/v2 --skeleton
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
    "device_id": "value",
    "device_owner": "value",
    "enable_efi": true,
    "enterprise_project_id": "value",
    "fixed_ips": [
      "value1"
    ],
    "id": [
      "value1"
    ],
    "limit": 1,
    "mac_address": "value",
    "marker": "value",
    "name": "value",
    "network_id": "value",
    "security_groups": [
      "value1"
    ],
    "status": "value",
    "zone_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud VPC ListPorts/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  ports.[N].id
    string    Port ID
  ports.[N].name
    string    Port name
    The value can contain 0 to 255 characters, including letters, underscores (_), and hyphens (-).
  ports.[N].network_id
    string    ID of the network that the port belongs to.
  ports.[N].admin_state_up
    boolean    Administrative state of the port.
    The value can only be true, and the default value is true.
  ports.[N].mac_address
    string    MAC address of a port.
    The system automatically sets this parameter, and you are not allowed to configure the parameter value.
  ports.[N].fixed_ips.[N].ip_address
    string    Port IP address. If both the subnet ID and IP address are specified, the system allocates the IP address on the subnet to the port.
    If only the subnet ID is specified, an available IP address on the subnet is allocated to the port.
    If only an IP address is specified, the system allocates the IP address (if the IP address is valid on any subnet of the specified network) to the port.
  ports.[N].fixed_ips.[N].subnet_id
    string    ID of the subnet that the port belongs to. If both the subnet ID and IP address are specified, the system allocates the IP address on the subnet to the port.
    If only the subnet ID is specified, an available IP address on the subnet is allocated to the port.
    If only an IP address is specified, the system allocates the IP address (if the IP address is valid on any subnet of the specified network) to the port.
  ports.[N].device_id
    string    ID of the device that the port belongs to.
    The system automatically sets this parameter, and you are not allowed to configure or change the parameter value.
  ports.[N].device_owner
    string    Belonged device.
    The value can be network:dhcp, neutron:VIP_PORT, network:router_interface_distributed, or network:router_centralized_snat.
    The system automatically sets this parameter, and you are not allowed to configure or change the parameter value.
  ports.[N].tenant_id
    string    Project ID
  ports.[N].status
    string    Port status. The status of a HANA SR-IOV VM port is always DOWN.
    The value can be ACTIVE, BUILD, or DOWN.
  ports.[N].security_groups.[N]
    array<string>    IDs of security groups
  ports.[N].allowed_address_pairs.[N].ip_address
    string    IP address
    The value can be an IP address or CIDR block.
    You cannot set it to 0.0.0.0/0. Configure an independent security group for the port if parameter allowed_address_pairs has a CIDR block with a netmask length less than 24.
    If the value of parameter allowed_address_pairs is specified, parameter ip_address is mandatory.
  ports.[N].allowed_address_pairs.[N].mac_address
    string    MAC address
  ports.[N].extra_dhcp_opts.[N].opt_name
    string    Option name.
  ports.[N].extra_dhcp_opts.[N].opt_value
    string    Option value.
  ports.[N].binding:vnic_type
    string    Type of the bound vNIC.
    The value can be:
     - normal: Softswitch
     - direct: SR-IOV PCIe passthrough (not supported)
  ports.[N].dns_assignment.[N].hostname
    string    Port host name.
  ports.[N].dns_assignment.[N].ip_address
    string    Port IP address.
  ports.[N].dns_assignment.[N].fqdn
    string    Private network fully qualified domain name (FQDN) of the port.
  ports.[N].dns_name
    string    Default private network DNS name of the primary NIC.
    The system automatically sets this parameter, and you are not allowed to configure or change the parameter value.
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
  ports.[N].binding:profile
    object    User-defined settings. This is an extended attribute.
  ports.[N].instance_id
    string    ID of the instance to which the port belongs, for example, RDS instance ID.
    The system automatically sets this parameter, and you are not allowed to configure or change the parameter value.
  ports.[N].instance_type
    string    Type of the instance to which the port belongs, for example, RDS.
    The system automatically sets this parameter, and you are not allowed to configure or change the parameter value.
  ports.[N].port_security_enabled
    boolean    Whether the security option is enabled for the port. If the option is not enabled, the security group and DHCP snooping do not take effect.
    The value can be true (enabled) or false (disabled).
  ports.[N].zone_id
    string    AZ that the port belongs to.
  ports.[N].enable_efi
    boolean    Whether to enable efi, if the value of enable_efi is true, the port supports vRoCE. The default value is false.
  ports.[N].ipv6_bandwidth_id
    string    ID of the shared bandwidth bound to the IPv6 NIC.
    This parameter is displayed only when the shared bandwidth is bound to the IPv6 NIC.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "ports": [
    {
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
    },
    {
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
          "ip_address": "192.168.10.10",
          "subnet_id": "061d3ca2-bd1f-4bd1-a01d-7a5155328c0e"
        }
      ],
      "id": "28ba8f45-7636-45e4-8c0a-675d7663717c",
      "mac_address": "fa:16:3e:3d:91:cd",
      "name": "test1",
      "network_id": "be2fe79a-3ee2-4d87-bd71-5afa78a5670d",
      "security_groups": [
        "0bfc8687-ca18-4c37-ac84-d2198baba585"
      ],
      "status": "DOWN",
      "tenant_id": "43f2d1cca56a40729dcb17212482f34d"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
