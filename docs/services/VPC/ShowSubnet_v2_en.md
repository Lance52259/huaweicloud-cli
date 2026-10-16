# ShowSubnet

This API is used to query details about a subnet. 

- Service: VPC (VPC)
- API Version: v2
- Request: `GET /v1/{{project_id}}/subnets/{{subnet_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --subnet_id
    required    string    path    Subnet ID
```

## Examples

```bash
hcloud VPC ShowSubnet/v2 --cli-profile=profileName --project_id=value --subnet_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  subnet.id
    string    Subnet ID
  subnet.name
    string    Subnet name.
    The value can contain 1 to 64 characters, including letters, digits, underscores (_), hyphens (-), and periods (.).
  subnet.description
    string    Subnet description.
    The value can contain no more than 255 characters and cannot contain angle brackets (< or >).
  subnet.cidr
    string    Subnet CIDR block.
    The value must be within the VPC CIDR block.
    Constraints: The value must be in CIDR format. The subnet mask cannot be greater than 28.
  subnet.gateway_ip
    string    Gateway of the subnet.
    The value must be an IP address in the subnet.
    The value must be a valid IP address.
  subnet.ipv6_enable
    boolean    Whether an IPv6 CIDR block can be created.
    The value can be true or false.
  subnet.cidr_v6
    string    IPv6 subnet CIDR block. If the subnet is an IPv4 subnet, this parameter is not returned.
  subnet.gateway_ip_v6
    string    IPv6 subnet gateway. If the subnet is an IPv4 subnet, this parameter is not returned.
  subnet.dhcp_enable
    boolean    Whether the DHCP function is enabled for the subnet.
  subnet.primary_dns
    string    IP address of DNS server 1 on the subnet.
  subnet.secondary_dns
    string    IP address of DNS server 2 on the subnet.
  subnet.dnsList.[N]
    array<string>    IP addresses of DNS servers on the subnet.
  subnet.availability_zone
    string    AZ that the subnet belongs to.
  subnet.vpc_id
    string    ID of the VPC that the subnet belongs to.
  subnet.status
    string    Status of the subnet.
    The value can be:
    - ACTIVE: indicates that the subnet has been attached to the router.
    - UNKNOWN: indicates that the subnet has not been attached to the router.
    - ERROR: indicates that the subnet is abnormal.
  subnet.neutron_network_id
    string    Network (OpenStack Neutron API) ID
  subnet.neutron_subnet_id
    string    Subnet (OpenStack Neutron API) ID
  subnet.neutron_subnet_id_v6
    string    ID of the IPv6 subnet (OpenStack Neutron API). If the subnet is an IPv4 subnet, this parameter is not returned.
  subnet.extra_dhcp_opts.[N].opt_name
    string    NTP server address name or DHCP lease expiration time name configured for the subnet.
    Currently, the value can be set to ntp or addresstime.
  subnet.extra_dhcp_opts.[N].opt_value
    string    The option ntp for opt_name indicates the NTP server configured for the subnet. 
    Currently, only IPv4 addresses are supported. A maximum of four IP addresses can be configured, 
    and each address must be unique. Multiple IP addresses must be separated using commas (,). 
    The option null for opt_name indicates that no NTP server is configured for the subnet. 
    The parameter value cannot be an empty string.
    The option addresstime for opt_name indicates the DHCP lease expiration time. The value can be -1, 
    which indicates unlimited lease time, or Number+h. The number ranges from 1 to 30,000. For example, 
    the value can be 5h. The default value is 24h.
  subnet.scope
    string    Where the subnet is used.
    The value can be center (the subnet is used in a central AZ.) or {azId} (the subnet is used in an edge AZ).
  subnet.tenant_id
    string    Project ID
  subnet.created_at
    string    Time (UTC) when the resource is created.
    Format: yyyy-MM-ddTHH:mm:ss
  subnet.updated_at
    string    Time (UTC) when the resource is updated.
    Format: yyyy-MM-ddTHH:mm:ss
  subnet.enable_network_address_usage_metrics
    boolean    Definition: Whether to monitor the IPv4 address usage of the current subnet.
    Range:
    true: This function is enabled.
    false: This function is disabled.
  subnet.available_ip_address_count
    integer    Definition: Number of available IPv4 addresses in a subnet.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "subnet": {
    "availability_zone": "aa-bb-cc",
    "cidr": "192.168.20.0/24",
    "description": "",
    "dhcp_enable": true,
    "dnsList": [
      "114.xx.xx.114",
      "114.xx.xx.115"
    ],
    "extra_dhcp_opts": [
      {
        "opt_name": "ntp",
        "opt_value": "10.100.0.33,10.100.0.34"
      }
    ],
    "gateway_ip": "192.168.20.1",
    "id": "4779ab1c-7c1a-44b1-a02e-93dfc361b32d",
    "ipv6_enable": false,
    "name": "subnet",
    "neutron_network_id": "4779ab1c-7c1a-44b1-a02e-93dfc361b32d",
    "neutron_subnet_id": "213cb9d-3122-2ac1-1a29-91ffc1231a12",
    "primary_dns": "114.xx.xx.114",
    "secondary_dns": "114.xx.xx.115",
    "status": "ACTIVE",
    "vpc_id": "3ec3b33f-ac1c-4630-ad1c-7dba1ed79d85"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
