# NeutronShowSubnet

This API is used to query details about a subnet.

- Service: VPC (VPC)
- API Version: v2
- Request: `GET /v2.0/subnets/{{subnet_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --subnet_id
    required    string    path    Subnet ID
```

## Examples

```bash
hcloud VPC NeutronShowSubnet/v2 --cli-profile=profileName --subnet_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  subnet.allocation_pools.[N].end
    string    End IP address of a network pool
  subnet.allocation_pools.[N].start
    string    Start IP address of a network pool
  subnet.cidr
    string    Subnet CIDR block.
    The value is in CIDR format. Only IP address ranges on the 10.0.0.0/8, 172.16.0.0/12, and 192.168.0.0/16 are supported. The netmask length cannot be greater than 28.
    This parameter cannot be set if the value of ip_version is 6.
  subnet.dns_nameservers.[N]
    array<string>    DNS servers associated with the subnet.
    The value is the format of IP addresses, for example, "dns_nameservers": ["8.xx.xx.8","8.xx.xx.4"]
    If the value is not specified, the default value will be left blank and the private DNS function cannot be used.
  subnet.enable_dhcp
    boolean    Whether to enable DHCP.
    The value can only be true.
  subnet.gateway_ip
    string    Subnet gateway IP address.
    Value range: Available IP addresses in the subnet.
    Constraints: The IP address cannot conflict with the value of allocation_pools. When ip_version is set to 6, this parameter cannot be set. 
    Default value: The first available IP address in the subnet.
  subnet.host_routes.[N].destination
    string    Destination subnet of a route.
  subnet.host_routes.[N].nexthop
    string    Next-hop IP address of a route.
  subnet.id
    string    Subnet ID
  subnet.ip_version
    integer    IP protocol version
    The value can be 4 or 6 (if it is supported).
  subnet.ipv6_address_mode
    string    IPv6 addressing mode.
    Only dhcpv6-stateful is supported.
  subnet.ipv6_ra_mode
    string    IPv6 route broadcast mode.
    Only dhcpv6-stateful is supported.
  subnet.name
    string    Subnet name.
    The value can contain no more than 255 characters.
  subnet.network_id
    string    ID of the network.
  subnet.tenant_id
    string    Project ID
  subnet.project_id
    string    Project ID
  subnet.created_at
    string    Time (UTC) when the resource is created.
    Format: yyyy-MM-ddTHH:mm:ss
  subnet.updated_at
    string    Time (UTC) when the resource is updated.
    Format: yyyy-MM-ddTHH:mm:ss
  subnet.subnetpool_id
    string    Subnet pool ID.
    Currently, only IPv6 is supported.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "subnet": {
    "allocation_pools": [
      {
        "end": "172.16.2.252",
        "start": "172.16.2.2"
      }
    ],
    "cidr": "172.16.2.0/24",
    "created_at": "2019-05-08T02:20:04",
    "dns_nameservers": [],
    "enable_dhcp": true,
    "gateway_ip": "172.16.2.1",
    "host_routes": [],
    "id": "66ef9989-4c38-4249-bd6e-86277aa954ca",
    "ip_version": 4,
    "name": "subnet-test",
    "network_id": "7b1ff976-bb29-4718-b348-2c4c2da54b75",
    "project_id": "6e9dfd51d1124e8d8498dce894923a0d",
    "tenant_id": "6e9dfd51d1124e8d8498dce894923a0d",
    "updated_at": "2019-05-08T02:20:04"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
