# NeutronUpdateSubnet

This API is used to update a subnet.

- Service: VPC (VPC)
- API Version: v2
- Request: `PUT /v2.0/subnets/{{subnet_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --subnet_id
    required    string    path    Subnet ID
  --subnet.allocation_pools.[N].end
    optional    string    body    End IP address of a network pool
  --subnet.allocation_pools.[N].start
    optional    string    body    Start IP address of a network pool
  --subnet.dns_nameservers.[N]
    optional    array<string>    body    DNS server.
    The value is the format of IP addresses, for example, "dns_nameservers": ["8.xx.xx.8","8.xx.xx.4"]. A maximum of five IP addresses can be specified.
    If the value is not specified, the default value will be left blank and the private DNS function cannot be used.
    [For details about the private DNS server addresses, see] (https://support.huaweicloud.com/en-us/dns_faq/dns_faq_002.html)
    [For details about how to obtain DNS server addresses using APIs, see] (https://support.huaweicloud.com/en-us/api-dns/dns_api_69001.html)
  --subnet.enable_dhcp
    optional    boolean    body    Whether to enable the DHCP function. Value false indicates that the DHCP function is not enabled.
    The value can only be true.
  --subnet.host_routes.[N].destination
    optional    string    body    Destination subnet of a route.
  --subnet.host_routes.[N].nexthop
    optional    string    body    Next-hop IP address of a route.
  --subnet.name
    optional    string    body    Subnet name.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VPC NeutronUpdateSubnet/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VPC NeutronUpdateSubnet/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "subnet": {
      "allocation_pools": [
        {
          "end": "string",
          "start": "string"
        }
      ],
      "dns_nameservers": [
        {}
      ],
      "enable_dhcp": true,
      "host_routes": [
        {
          "destination": "string",
          "nexthop": "string"
        }
      ],
      "name": "string"
    }
  },
  "path": {
    "subnet_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud VPC NeutronUpdateSubnet/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
        "end": "172.16.2.251",
        "start": "172.16.2.2"
      }
    ],
    "cidr": "172.16.2.0/24",
    "created_at": "2018-09-20T02:02:16",
    "dns_nameservers": [],
    "enable_dhcp": true,
    "gateway_ip": "172.16.2.1",
    "host_routes": [],
    "id": "98bac90c-0ba7-4a63-8995-097da9bead1c",
    "ip_version": 4,
    "name": "subnet-test",
    "network_id": "0133cd73-34d4-4d4c-bf1f-e65b24603206",
    "project_id": "bbfe8c41dd034a07bebd592bf03b4b0c",
    "tenant_id": "bbfe8c41dd034a07bebd592bf03b4b0c",
    "updated_at": "2018-09-20T02:03:03"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
