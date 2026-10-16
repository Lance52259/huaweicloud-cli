# ShowNetworkIpAvailabilities

This API is used to query the IPv4 address usage on a specified network.
The obtained information includes the total number of IP addresses on the network, the number of in-use IP addresses on the network, the total number of IP addresses on each subnet, and the number of in-use IP addresses on the subnet.

> NOTICE

- The first and the last four IP addresses on each subnet are reserved by the system for the gateway and DHCP service.
- The total number of IP addresses and the number of in-use IP addresses do not include the IP addresses reserved by the system.
- When assigning an IP address, you can specify reserved IP addresses for the system. However, they will not be included in the number of in-use IP addresses and the total number of IP addresses no matter how they are assigned.

- Service: VPC (VPC)
- API Version: v2
- Request: `GET /v2.0/network-ip-availabilities/{{network_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --network_id
    required    string    path    Network ID
```

## Examples

```bash
hcloud VPC ShowNetworkIpAvailabilities/v2 --cli-profile=profileName --network_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  network_ip_availability.network_id
    string    Network ID
  network_ip_availability.network_name
    string    Network name
  network_ip_availability.tenant_id
    string    Project ID
  network_ip_availability.total_ips
    integer    Total number of IP addresses on a network. (Reserved IP addresses are not included.)
  network_ip_availability.used_ips
    integer    Number of in-use IP addresses on a network. (Reserved IP addresses are not included.)
  network_ip_availability.subnet_ip_availability.[N].used_ips
    integer    Number of in-use IP addresses on a subnet. (Reserved IP addresses are not included.)
  network_ip_availability.subnet_ip_availability.[N].subnet_id
    string    Subnet ID
  network_ip_availability.subnet_ip_availability.[N].subnet_name
    string    Subnet name.
  network_ip_availability.subnet_ip_availability.[N].ip_version
    integer    IP version of the subnet. The value can be 4 or 6.
  network_ip_availability.subnet_ip_availability.[N].cidr
    string    Subnet CIDR block.
  network_ip_availability.subnet_ip_availability.[N].total_ips
    integer    Total number of IP addresses on a subnet. (Reserved IP addresses are not included.)
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "network_ip_availability": {
    "network_id": "6b50d967-779c-40c9-a157-de1df3c17043",
    "network_name": "pch_test_003",
    "subnet_ip_availability": [
      {
        "cidr": "10.0.0.0/8",
        "ip_version": 4,
        "subnet_id": "98e343d1-3cb8-4f69-9cd1-00569819480f",
        "subnet_name": "",
        "total_ips": 300,
        "used_ips": 4
      }
    ],
    "tenant_id": "7c4b23cb125d481c95cbe4f91b2c11cd",
    "total_ips": 300,
    "used_ips": 4
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
