# UpdateSubnet

This API is used to update a subnet. 

- Service: VPC (VPC)
- API Version: v2
- Request: `PUT /v1/{{project_id}}/vpcs/{{vpc_id}}/subnets/{{subnet_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --subnet_id
    required    string    path    Subnet ID
  --vpc_id
    required    string    path    VPC ID of the subnet
  --subnet.name
    required    string    body    Subnet name.
    The value can contain 1 to 64 characters, including letters, digits, underscores (_), hyphens (-), and periods (.).
  --subnet.description
    optional    string    body    Subnet description.
    The value can contain no more than 255 characters and cannot contain angle brackets (< or >).
  --subnet.dhcp_enable
    optional    boolean    body    Whether the DHCP function is enabled.
    The value can be true (enabled) or false (disabled).
    If this parameter is left blank, the system automatically sets it to true by default. If this parameter is set to false, newly created ECSs cannot obtain IP addresses, and usernames and passwords cannot be injected using Cloud-init.
  --subnet.dnsList.[N]
    optional    array<string>    body    DNS server address list of a subnet. This field is required if you need to use more than two DNS servers.
    This parameter value is the superset of both DNS server address 1 and DNS server address 2.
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
    optional    boolean    body    Whether IPv6 is enabled. If IPv6 is enabled, you can use IPv6 CIDR blocks.
    The value can be true (enabled) or false (disabled).
  --subnet.primary_dns
    optional    string    body    IP address of DNS server 1 on the subnet.
    The value must be a valid IP address.
    If the value is not specified, the default value will be left blank.
    [For details about the private DNS server addresses, see] (https://support.huaweicloud.com/en-us/dns_faq/dns_faq_002.html)
    [For details about how to obtain DNS server addresses using APIs, see] (https://support.huaweicloud.com/en-us/api-dns/dns_api_69001.html)
  --subnet.secondary_dns
    optional    string    body    IP address of DNS server 2 on the subnet.
    The value must be a valid IP address.
    If the value is not specified, the default value will be left blank.
    [For details about the private DNS server addresses, see] (https://support.huaweicloud.com/en-us/dns_faq/dns_faq_002.html)
    [For details about how to obtain DNS server addresses using APIs, see] (https://support.huaweicloud.com/en-us/api-dns/dns_api_69001.html)
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VPC UpdateSubnet/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VPC UpdateSubnet/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "subnet": {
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
      "ipv6_enable": true,
      "name": "string",
      "primary_dns": "string",
      "secondary_dns": "string"
    }
  },
  "path": {
    "project_id": "value",
    "subnet_id": "value",
    "vpc_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud VPC UpdateSubnet/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  subnet.id
    string    Resource ID in UUID format.
  subnet.status
    string    Status of the subnet. 
    The value can be ACTIVE, UNKNOWN, or ERROR.
     ACTIVE: indicates that the subnet has been attached to the router. 
     UNKNOWN: indicates that the subnet has not been attached to the router. 
     ERROR: indicates that the subnet is abnormal.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "subnet": {
    "availability_zone": "aa-bb-cc",
    "cidr": "192.168.20.0/24",
    "description": "",
    "dhcp_enable": false,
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
    "name": "subnet02",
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
