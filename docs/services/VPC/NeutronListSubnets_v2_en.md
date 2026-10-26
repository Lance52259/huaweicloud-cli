# NeutronListSubnets

This API is used to query all subnets accessible to the tenant submitting the request. A maximum of 2000 records can be returned for each query operation. If the number of records exceeds 2000, the pagination marker will be returned. For details, see section Pagination. 

- Service: VPC (VPC)
- API Version: v2
- Request: `GET /v2.0/subnets`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --cidr
    optional    string    query    Filter by subnet CIDR block.
  --enable_dhcp
    optional    boolean    query    Filter by whether the subnet DHCP is enabled. The value can be true or false.
  --gateway_ip
    optional    string    query    Filter by gateway IP address of a subnet.
  --id
    optional    string    query    Filter by subnet ID.
  --ip_version
    optional    integer    query    Filter by IP address version of a subnet.
  --limit
    optional    integer    query    Number of records on each page.
  --marker
    optional    string    query    Start resource ID of pagination query. If the parameter is left blank, only resources on the first page are queried.
  --name
    optional    string    query    Filter by subnet name.
  --network_id
    optional    string    query    Filter by the network ID of a subnet.
  --tenant_id
    optional    string    query    Filter by project ID of a subnet.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VPC NeutronListSubnets/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VPC NeutronListSubnets/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "cidr": "value",
    "enable_dhcp": true,
    "gateway_ip": "value",
    "id": "value",
    "ip_version": 1,
    "limit": 1,
    "marker": "value",
    "name": "value",
    "network_id": "value",
    "tenant_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud VPC NeutronListSubnets/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  subnets.[N].allocation_pools.[N].end
    string    End IP address of a network pool
  subnets.[N].allocation_pools.[N].start
    string    Start IP address of a network pool
  subnets.[N].cidr
    string    Subnet CIDR block.
    The value is in CIDR format. Only IP address ranges on the 10.0.0.0/8, 172.16.0.0/12, and 192.168.0.0/16 are supported. The netmask length cannot be greater than 28.
    This parameter cannot be set if the value of ip_version is 6.
  subnets.[N].dns_nameservers.[N]
    array<string>    DNS servers associated with the subnet.
    The value is the format of IP addresses, for example, "dns_nameservers": ["8.xx.xx.8","8.xx.xx.4"]
    If the value is not specified, the default value will be left blank and the private DNS function cannot be used.
  subnets.[N].enable_dhcp
    boolean    Whether to enable DHCP.
    The value can only be true.
  subnets.[N].gateway_ip
    string    Subnet gateway IP address.
    Value range: Available IP addresses in the subnet.
    Constraints: The IP address cannot conflict with the value of allocation_pools. When ip_version is set to 6, this parameter cannot be set. 
    Default value: The first available IP address in the subnet.
  subnets.[N].host_routes.[N].destination
    string    Destination subnet of a route.
  subnets.[N].host_routes.[N].nexthop
    string    Next-hop IP address of a route.
  subnets.[N].id
    string    Subnet ID
  subnets.[N].ip_version
    integer    IP protocol version
    The value can be 4 or 6 (if it is supported).
  subnets.[N].ipv6_address_mode
    string    IPv6 addressing mode.
    Only dhcpv6-stateful is supported.
  subnets.[N].ipv6_ra_mode
    string    IPv6 route broadcast mode.
    Only dhcpv6-stateful is supported.
  subnets.[N].name
    string    Subnet name.
    The value can contain no more than 255 characters.
  subnets.[N].network_id
    string    ID of the network.
  subnets.[N].tenant_id
    string    Project ID
  subnets.[N].project_id
    string    Project ID
  subnets.[N].created_at
    string    Time (UTC) when the resource is created.
    Format: yyyy-MM-ddTHH:mm:ss
  subnets.[N].updated_at
    string    Time (UTC) when the resource is updated.
    Format: yyyy-MM-ddTHH:mm:ss
  subnets.[N].subnetpool_id
    string    Subnet pool ID.
    Currently, only IPv6 is supported.
  subnets_links.[N].href
    string    API link
  subnets_links.[N].rel
    string    Relationship between the API link and the API version.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "subnets": [
    {
      "allocation_pools": [
        {
          "end": "172.16.236.251",
          "start": "172.16.236.2"
        }
      ],
      "cidr": "172.16.236.0/24",
      "created_at": "2018-03-26T08:23:43",
      "dns_nameservers": [],
      "enable_dhcp": true,
      "gateway_ip": "172.16.236.1",
      "host_routes": [],
      "id": "011fc878-5521-4654-a1ad-f5b0b5820302",
      "ip_version": 4,
      "name": "kesmdemeet",
      "network_id": "48efad0c-079d-4cc8-ace0-dce35d584124",
      "project_id": "bbfe8c41dd034a07bebd592bf03b4b0c",
      "tenant_id": "bbfe8c41dd034a07bebd592bf03b4b0c",
      "updated_at": "2018-03-26T08:23:44"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
