# CreateSubnet

This API is used to create a subnet. 

- Service: VPC (VPC)
- API Version: v2
- Request: `POST /v1/{{project_id}}/subnets`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --subnet.cidr
    required    string    body    Subnet CIDR block.
    The value must be within the VPC CIDR block.
    Constraints: The value must be in CIDR format. The subnet mask cannot be greater than 28.
  --subnet.gateway_ip
    required    string    body    Gateway of the subnet.
    The value must be an IP address in the subnet.
    The value must be a valid IP address.
  --subnet.name
    required    string    body    Subnet name.
    The value can contain 1 to 64 characters, including letters, digits, underscores (_), hyphens (-), and periods (.).
  --subnet.vpc_id
    required    string    body    ID of the VPC that the subnet belongs to.
  --subnet.availability_zone
    optional    string    body    AZ that the subnet belongs to.
    The value must be an existing AZ in the system.
  --subnet.description
    optional    string    body    Subnet description.
    The value can contain no more than 255 characters and cannot contain angle brackets (< or >).
  --subnet.dhcp_enable
    optional    boolean    body    Whether the DHCP function is enabled.
    The value can be true (enabled) or false (disabled).
    If this parameter is left blank, the system automatically sets it to true by default. If this parameter is set to false, newly created ECSs cannot obtain IP addresses, and usernames and passwords cannot be injected using Cloud-init.
  --subnet.dnsList.[N]
    optional    array<string>    body    DNS server address list of a subnet. This field is required if you need to use more than two DNS servers.
    This parameter value is the superset of both DNS server address 1 and DNS server address 2. IPv6 addresses are not supported.
    If the value is not specified, the default value will be left blank and the private DNS function cannot be used.
    [For details about the private DNS server addresses, see] (https://support.huaweicloud.com/en-us/dns_faq/dns_faq_002.html)
    [For details about how to obtain DNS server addresses using APIs, see] (https://support.huaweicloud.com/en-us/api-dns/dns_api_69001.html)
  --subnet.enable_network_address_usage_metrics
    optional    boolean    body    Definition: Whether to monitor the IPv4 address usage of the current subnet.
    Range:
    true: This function is enabled.
    false: This function is disabled.
  --subnet.extra_dhcp_opts.[N].opt_name
    optional    string    body    NTP server address name or DHCP lease expiration time name configured for the subnet.
    Currently, the value can be set to ntp or addresstime.
  --subnet.extra_dhcp_opts.[N].opt_value
    optional    string    body    The option ntp for opt_name indicates the NTP server configured for the subnet. 
    Currently, only IPv4 addresses are supported. A maximum of four IP addresses can be configured, 
    and each address must be unique. Multiple IP addresses must be separated using commas (,). 
    The option null for opt_name indicates that no NTP server is configured for the subnet. 
    The parameter value cannot be an empty string.
    The option addresstime for opt_name indicates the DHCP lease expiration time. The value can be -1, 
    which indicates unlimited lease time, or Number+h. The number ranges from 1 to 30,000. For example, 
    the value can be 5h. The default value is 24h.
  --subnet.ipv6_enable
    optional    boolean    body    Whether an IPv6 CIDR block can be created.
    The value can be true or false.
    If this parameter is left blank, the system automatically sets it to false by default.
    > Note
    This parameter is available only in the CN North-Beijing4 region and can be set only when you have the permissions for IPv6 OBT.
  --subnet.primary_dns
    optional    string    body    IP address of DNS server 1 on the subnet.
    The value must be a valid IP address. IPv6 addresses are not supported.
    If the value is not specified, the default value will be left blank.
    [For details about the private DNS server addresses, see] (https://support.huaweicloud.com/en-us/dns_faq/dns_faq_002.html)
    [For details about how to obtain DNS server addresses using APIs, see] (https://support.huaweicloud.com/en-us/api-dns/dns_api_69001.html)
  --subnet.secondary_dns
    optional    string    body    IP address of DNS server 2 on the subnet.
    The value must be a valid IP address. IPv6 addresses are not supported.
    If the value is not specified, the default value will be left blank.
    [For details about the private DNS server addresses, see] (https://support.huaweicloud.com/en-us/dns_faq/dns_faq_002.html)
    [For details about how to obtain DNS server addresses using APIs, see] (https://support.huaweicloud.com/en-us/api-dns/dns_api_69001.html)
  --subnet.tags.[N]
    optional    array<string>    body    Subnet resource tag. When creating a Subnet, add a resource tag to the Subnet.
    A maximum of 10 tags can be configured. key: tag name. value: tag value.
    [key*value]: The key and value of each tag are separated by asterisks (*).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VPC CreateSubnet/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VPC CreateSubnet/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "subnet": {
      "availability_zone": "string",
      "cidr": "string",
      "description": "string",
      "dhcp_enable": true,
      "dnsList": [
        {}
      ],
      "enable_network_address_usage_metrics": true,
      "extra_dhcp_opts": [
        {
          "opt_name": "ntp",
          "opt_value": "string"
        }
      ],
      "gateway_ip": "string",
      "ipv6_enable": true,
      "name": "string",
      "primary_dns": "string",
      "secondary_dns": "string",
      "tags": [
        {}
      ],
      "vpc_id": "string"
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
hcloud VPC CreateSubnet/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
    "cidr_v6": "2001:db8:a583::/64",
    "description": "",
    "dhcp_enable": true,
    "dnsList": [
      "114.xx.xx.114",
      "1114.xx.xx.115"
    ],
    "extra_dhcp_opts": [
      {
        "opt_name": "ntp",
        "opt_value": "10.100.0.33,10.100.0.34"
      }
    ],
    "gateway_ip": "192.168.20.1",
    "gateway_ip_v6": "2001:db8:a583::1",
    "id": "4779ab1c-7c1a-44b1-a02e-93dfc361b32d",
    "ipv6_enable": true,
    "name": "subnet",
    "neutron_network_id": "4779ab1c-7c1a-44b1-a02e-93dfc361b32d",
    "neutron_subnet_id": "213cb9d-3122-2ac1-1a29-91ffc1231a12",
    "neutron_subnet_id_v6": "e0fa7de1-a6e2-44c9-b052-b9d8cebe93c4",
    "primary_dns": "114.xx.xx.114",
    "secondary_dns": "114.xx.xx.115",
    "status": "UNKNOWN",
    "vpc_id": "3ec3b33f-ac1c-4630-ad1c-7dba1ed79d85"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
