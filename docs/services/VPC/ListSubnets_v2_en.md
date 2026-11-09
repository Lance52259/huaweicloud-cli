# ListSubnets

This API is used to query subnets.

- Service: VPC (VPC)
- API Version: v2
- Request: `GET /v1/{{project_id}}/subnets`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    integer    query    Number of records on each page.
  --marker
    optional    string    query    Start resource ID of pagination query. If the parameter is left blank, only resources on the first page are queried.
  --scope
    optional    string    query    Where the subnet is used.
  --vpc_id
    optional    string    query    Filter by VPC ID.
    
    This field is mandatory in the fine-grained authorization scenario based on enterprise projects.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VPC ListSubnets/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VPC ListSubnets/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "marker": "value",
    "scope": "value",
    "vpc_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud VPC ListSubnets/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  subnets.[N].id
    string    Subnet ID
  subnets.[N].name
    string    Subnet name.
    The value can contain 1 to 64 characters, including letters, digits, underscores (_), hyphens (-), and periods (.).
  subnets.[N].description
    string    Subnet description.
    The value can contain no more than 255 characters and cannot contain angle brackets (< or >).
  subnets.[N].cidr
    string    Subnet CIDR block.
    The value must be within the VPC CIDR block.
    Constraints: The value must be in CIDR format. The subnet mask cannot be greater than 28.
  subnets.[N].gateway_ip
    string    Gateway of the subnet.
    The value must be an IP address in the subnet.
    The value must be a valid IP address.
  subnets.[N].ipv6_enable
    boolean    Whether an IPv6 CIDR block can be created.
    The value can be true or false.
  subnets.[N].cidr_v6
    string    IPv6 subnet CIDR block. If the subnet is an IPv4 subnet, this parameter is not returned.
  subnets.[N].gateway_ip_v6
    string    IPv6 subnet gateway. If the subnet is an IPv4 subnet, this parameter is not returned.
  subnets.[N].dhcp_enable
    boolean    Whether the DHCP function is enabled for the subnet.
  subnets.[N].primary_dns
    string    IP address of DNS server 1 on the subnet.
  subnets.[N].secondary_dns
    string    IP address of DNS server 2 on the subnet.
  subnets.[N].dnsList.[N]
    array<string>    IP addresses of DNS servers on the subnet.
  subnets.[N].availability_zone
    string    AZ that the subnet belongs to.
  subnets.[N].vpc_id
    string    ID of the VPC that the subnet belongs to.
  subnets.[N].status
    string    Status of the subnet.
    The value can be:
    - ACTIVE: indicates that the subnet has been attached to the router.
    - UNKNOWN: indicates that the subnet has not been attached to the router.
    - ERROR: indicates that the subnet is abnormal.
  subnets.[N].neutron_network_id
    string    Network (OpenStack Neutron API) ID
  subnets.[N].neutron_subnet_id
    string    Subnet (OpenStack Neutron API) ID
  subnets.[N].neutron_subnet_id_v6
    string    ID of the IPv6 subnet (OpenStack Neutron API). If the subnet is an IPv4 subnet, this parameter is not returned.
  subnets.[N].extra_dhcp_opts.[N].opt_name
    string    NTP server address name or DHCP lease expiration time name configured for the subnet.
    Currently, the value can be set to ntp or addresstime.
  subnets.[N].extra_dhcp_opts.[N].opt_value
    string    The option ntp for opt_name indicates the NTP server configured for the subnet. 
    Currently, only IPv4 addresses are supported. A maximum of four IP addresses can be configured, 
    and each address must be unique. Multiple IP addresses must be separated using commas (,). 
    The option null for opt_name indicates that no NTP server is configured for the subnet. 
    The parameter value cannot be an empty string.
    The option addresstime for opt_name indicates the DHCP lease expiration time. The value can be -1, 
    which indicates unlimited lease time, or Number+h. The number ranges from 1 to 30,000. For example, 
    the value can be 5h. The default value is 24h.
  subnets.[N].scope
    string    Where the subnet is used.
    The value can be center (the subnet is used in a central AZ.) or {azId} (the subnet is used in an edge AZ).
  subnets.[N].tenant_id
    string    Project ID
  subnets.[N].created_at
    string    Time (UTC) when the resource is created.
    Format: yyyy-MM-ddTHH:mm:ss
  subnets.[N].updated_at
    string    Time (UTC) when the resource is updated.
    Format: yyyy-MM-ddTHH:mm:ss
  subnets.[N].enable_network_address_usage_metrics
    boolean    Definition: Whether to monitor the IPv4 address usage of the current subnet.
    Range:
    true: This function is enabled.
    false: This function is disabled.
  subnets.[N].available_ip_address_count
    integer    Definition: Number of available IPv4 addresses in a subnet.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "subnets": [
    {
      "availability_zone": "aa-bb-cc",
      "available_ip_address_count": 251,
      "cidr": "192.168.20.0/24",
      "cidr_v6": "2001:db8:a583::/64",
      "dhcp_enable": true,
      "dnsList": [
        "114.114.114.114",
        "114.114.115.115"
      ],
      "enable_network_address_usage_metrics": false,
      "extra_dhcp_opts": [
        {
          "opt_name": "ntp",
          "opt_value": "10.100.0.33,10.100.0.34"
        },
        {
          "opt_name": "addresstime",
          "opt_value": "24h"
        }
      ],
      "gateway_ip": "192.168.20.1",
      "gateway_ip_v6": "2001:db8:a583::1",
      "id": "4779ab1c-7c1a-44b1-a02e-93dfc361b32d",
      "ipv6_enable": "true",
      "name": "subnet",
      "neutron_network_id": "4779ab1c-7c1a-44b1-a02e-93dfc361b32d",
      "neutron_subnet_id": "213cb9d-3122-2ac1-1a29-91ffc1231a12",
      "neutron_subnet_id_v6": "e0fa7de1-a6e2-44c9-b052-b9d8cebe93c4",
      "primary_dns": "114.114.114.114",
      "secondary_dns": "114.114.115.115",
      "status": "ACTIVE",
      "vpc_id": "3ec3b33f-ac1c-4630-ad1c-7dba1ed79d85"
    },
    {
      "availability_zone": "aa-bb-cc",
      "available_ip_address_count": 251,
      "cidr": "192.168.1.0/24",
      "dhcp_enable": true,
      "dnsList": [
        "114.114.114.114",
        "114.114.115.115"
      ],
      "enable_network_address_usage_metrics": false,
      "extra_dhcp_opts": [
        {
          "opt_name": "ntp",
          "opt_value": "10.100.0.33,10.100.0.34"
        }
      ],
      "gateway_ip": "192.168.1.1",
      "id": "531dec0f-3116-411b-a21b-e612e42349fd",
      "ipv6_enable": "false",
      "name": "Subnet1",
      "neutron_network_id": "531dec0f-3116-411b-a21b-e612e42349fd",
      "neutron_subnet_id": "1aac193-a2ad-f153-d122-12d64c2c1d78",
      "primary_dns": "114.114.114.114",
      "secondary_dns": "114.114.115.115",
      "status": "ACTIVE",
      "vpc_id": "3ec3b33f-ac1c-4630-ad1c-7dba1ed79d85"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
