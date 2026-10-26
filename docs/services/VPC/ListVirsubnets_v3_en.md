# ListVirsubnets

This API is used to query information about all subnets, including the subnet name and ID.

- Service: VPC (VPC)
- API Version: v3
- Request: `GET /v3/{{project_id}}/vpc/virsubnets`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --description
    optional    array<string>    query    **Definition**:
    Description of the subnet, which can be used to filter the subnet. Multiple descriptions can be specified for filtering.
    **Range**:
    N/A
  --id
    optional    array<string>    query    **Definition**:
    ID of the subnet, which can be used to filter the subnet. Multiple IDs can be specified for filtering.
    **Range**:
    N/A
  --limit
    optional    integer    query    **Definition**:
    Number of resources on each page.
    **Range**:
    0 to 2000
  --marker
    optional    string    query    **Definition**:
    Start resource ID of pagination query. If the parameter is left blank, only resources on the first page are queried.
    **Range**:
    Subnet ID.
  --name
    optional    array<string>    query    **Definition**:
    Subnet name, which can be used to filter the subnet. Multiple names can be specified for filtering.
    **Range**:
    N/A
  --scope
    optional    array<string>    query    **Definition**:
    Scope of the subnet. If this parameter is specified, the subnet can be filtered by scope. Multiple scopes can be specified for filtering.
    **Range**:
    - **center**: The subnet is in a central AZ.
    - **{publicBorderGroup}**: The subnet is in a public border group. The public border group limits the AZs of a subnet but it can have multiple edge AZs associated.
  --status
    optional    string    query    **Definition**:
    Subnet status, which can be used to filter the subnet. Only one status can be specified for filtering.
    **Range**:
    - **ACTIVE**: The subnet has been associated with a VPC.
    - **UNKNOWN**: The subnet has not been associated with a VPC.
    - **ERROR**: The subnet is abnormal.
  --vpc_id
    optional    array<string>    query    **Definition**:
    ID of the VPC that the subnet belongs to, which can be used to filter the subnet. Multiple IDs can be specified for filtering.
    **Range**:
    N/A
  --zone_id
    optional    array<string>    query    **Definition**:
    AZ ID of the subnet. If this parameter is specified, the subnet can be filtered by AZ ID. Multiple AZ IDs can be specified for filtering.
    **Range**:
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VPC ListVirsubnets/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VPC ListVirsubnets/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "description": [
      "value1"
    ],
    "id": [
      "value1"
    ],
    "limit": 1,
    "marker": "value",
    "name": [
      "value1"
    ],
    "scope": [
      "value1"
    ],
    "status": "value",
    "vpc_id": [
      "value1"
    ],
    "zone_id": [
      "value1"
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud VPC ListVirsubnets/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    **Definition**:
    Request ID.
    **Range**:
    N/A.
  virsubnets.[N].id
    string    **Definition**:
    Subnet ID. After a subnet is created, a subnet ID is generated, which uniquely identifies the subnet.
    **Range**:
    The value is in UUID format with hyphens (-).
  virsubnets.[N].name
    string    **Definition**:
    Subnet name.
    **Range**:
    The value can contain 1 to 64 characters, including letters, digits, underscores (_), hyphens (-), and periods (.).
  virsubnets.[N].description
    string    **Definition**:
    Supplementary information about a subnet.
    **Range**:
    The value can contain 0 to 255 characters and cannot contain angle brackets (< or >).
  virsubnets.[N].dns_nameservers.[N]
    array<string>    **Definition**:
    DNS server addresses of a subnet.
    **Range**:
    N/A.
  virsubnets.[N].zone_id
    string    **Definition**:
    ID of the AZ that the subnet belongs to.
    **Range**:
    N/A
  virsubnets.[N].vpc_id
    string    **Definition**:
    ID of the VPC that the subnet belongs to.
    **Range**:
    N/A
  virsubnets.[N].status
    string    **Definition**:
    Subnet status.
    **Range**:
    - **ACTIVE**: The subnet has been associated with a VPC.
    - **UNKNOWN**: The subnet has not been associated with a VPC.
    - **ERROR**: The subnet is abnormal.
  virsubnets.[N].project_id
    string    **Definition**:
    ID of the project that the subnet belongs to.
    **Range**:
    N/A
  virsubnets.[N].scope
    string    **Definition**:
    Scope of the subnet (edge cloud scenario).
    **Range**:
    - **center**: The subnet is in a central AZ.
    - **{publicBorderGroup}**: The subnet is in a public border group. The public border group limits the AZs of a subnet but it can have multiple edge AZs associated.
  virsubnets.[N].subnet_cidrs.[N].id
    string    **Definition**:
    ID of the OpenStack Neutron subnet.
    **Range**:
    The value is in UUID format with hyphens (-).
  virsubnets.[N].subnet_cidrs.[N].ip_version
    string    **Definition**:
    IP address version of the OpenStack Neutron subnet.
    **Range**:
    - **4**: IPv4 subnet.
    - **6**: IPv6 subnet.
  virsubnets.[N].subnet_cidrs.[N].cidr
    string    **Definition**:
    IP address range of the OpenStack Neutron subnet.
    **Range**:
    The value is in CIDR format, for example, 192.168.23.0/24 for IPv4 and 2420:2023:410:d5d::/64 for IPv6.
  virsubnets.[N].subnet_cidrs.[N].gateway_ip
    string    **Definition**:
    Gateway IP address of the OpenStack Neutron subnet.
    **Range**:
    N/A
  virsubnets.[N].subnet_cidrs.[N].enable_dhcp
    boolean    **Definition**:
    Whether the DHCP function is enabled for the OpenStack Neutron subnet.
    **Range**:
    - **true**: The DHCP function is enabled.
    - **false**: The DHCP function is disabled.
  virsubnets.[N].tags.[N].key
    string    **Definition**:
    Tag key.
    **Range**:
      - A tag key can contain a maximum of 128 Unicode characters and cannot be left blank.
      - Each tag key of a resource must be unique.
      - The value can contain: 
    	 - Letters
        - Digits
        - Special characters: underscores (_), periods (.), colons (:), plus signs (+), hyphens (-), and equal signs (=)
        - Chinese characters
  virsubnets.[N].tags.[N].value
    string    **Definition**:
    Tag value.
    **Range**:
      - Each value can contain a maximum of 255 Unicode characters and can be left blank.
      - The value can contain: 
    	 - Letters
        - Digits
        - Special characters: underscores (_), periods (.), colons (:), plus signs (+), hyphens (-), and equal signs (=)
        - Chinese characters
  virsubnets.[N].extra_dhcp_opts.[N].opt_name
    string    **Definition**:
    Name of the NTP server address, domain name, or DHCP lease expiration time configured for the subnet.
    **Range**:
    - **42**: NTP server address of the subnet.
    - **15**: DNS domain name, which is used to obtain the IP address from the DNS server.
    - **51**: DHCP lease expiration time of the IPv4 subnet.
    - **651**: DHCP lease expiration time of the IPv6 subnet.
  virsubnets.[N].extra_dhcp_opts.[N].opt_value
    string    **Definition**:
    NTP server address, domain name, or DHCP lease expiration time configured for the subnet.
    **Range**:
    - If **opt_name** is set to **42**, the value indicates the NTP server address configured for the subnet. Currently, only IPv4 addresses are supported. A maximum of four IP addresses can be configured, and each address must be unique. Multiple IP addresses must be separated using commas (,).
    - If **opt_name** is set to **15**, the value is the DNS domain name and is used to obtain the IP address from the DNS server. A domain name can contain only letters, digits, and hyphens (-) and cannot start or end with a hyphen (-). A domain name can contain multiple character strings separated by periods (.). Each character string can contain up to 63 characters. The total length of a domain name cannot exceed 254 characters.
    - The option **51** for **opt_name** indicates the DHCP lease expiration time of the IPv4 subnet. The value can be **-1**, which indicates unlimited lease time, or *Number*h. The number ranges from **1** to **175200**. For example, the value can be **5h**. The default value is **87600h**.
    - The option **651** for **opt_name** indicates the DHCP lease expiration time of the IPv6 subnet. The value can be **-1**, which indicates unlimited lease time, or *Number*h. The number ranges from **1** to **175200**. For example, the value can be **5h**. The default value is **2h**.
  virsubnets.[N].extra_dhcp_opts.[N].ip_version
    integer    **Definition**:
    IP address version of a subnet.
    **Range**:
    - **4**: IPv4 (default value)
    - **6**: IPv6 (only when **opt_name** is **651**)
  virsubnets.[N].created_at
    string    **Definition**:
    Time when a subnet was created.
    **Range**:
    The value is a UTC time in the format of *yyyy-MM-ddTHH:mm:ss*.
  virsubnets.[N].updated_at
    string    **Definition**:
    Time when a subnet was updated.
    **Range**:
    The value is a UTC time in the format of *yyyy-MM-ddTHH:mm:ss*.
  virsubnets.[N].available_ipv4_address_count
    integer    **Definition**:
    Number of available IPv4 addresses in a subnet.
    **Range**:
    N/A.
  virsubnets.[N].enable_network_address_usage_metrics
    boolean    **Definition**:
    Whether to monitor the IPv4 address usage of the current subnet.
    **Range**:
    - **true**: enabled
    - **false**: disabled
  page_info.previous_marker
    string    First record on the current page
  page_info.current_count
    integer    Total number of records on the current page
  page_info.next_marker
    string    Last record on the current page. This parameter does not exist if the page is the last one.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "page_info": "string",
  "request_id": "string",
  "virsubnets": [
    {
      "available_ipv4_address_count": 0,
      "created_at": "string",
      "description": "string",
      "dns_nameservers": [
        "string"
      ],
      "enable_network_address_usage_metrics": true,
      "extra_dhcp_opts": [
        {
          "ip_version": 0,
          "opt_name": "string",
          "opt_value": "string"
        }
      ],
      "id": "string",
      "name": "string",
      "project_id": "string",
      "scope": "string",
      "status": "string",
      "subnet_cidrs": [
        {
          "cidr": "string",
          "enable_dhcp": true,
          "gateway_ip": "string",
          "id": "string",
          "ip_version": "string"
        }
      ],
      "tags": [
        {
          "key": "string",
          "value": "string"
        }
      ],
      "updated_at": "string",
      "vpc_id": "string",
      "zone_id": "string"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
