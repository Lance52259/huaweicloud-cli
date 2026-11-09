# CreateClouddcnSubnet

This API is used to create a CloudDCN subnet.

- Service: VPC (VPC)
- API Version: v3
- Request: `POST /v3/{{project_id}}/vpc/clouddcn-subnets`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --clouddcn_subnet.cidr
    required    string    body    Definition: CloudDCN subnet CIDR block.
    Range: The value must be within the VPC CIDR block. The CloudDCN subnet cannot conflict with the CIDR block of other common subnets in the same VPC.
    Constraints: The value must be in CIDR format. The subnet mask cannot be greater than 29.
  --clouddcn_subnet.gateway_ip
    required    string    body    Specifies the gateway address of the CloudDCN subnet.
    Value range: an IP address in the CloudDCN subnet.
    Constraints: The value must be a valid IP address.
  --clouddcn_subnet.name
    required    string    body    Specifies the name of the CloudDCN subnet.
    The value can contain 1 to 64 characters, including letters, digits, underscores (_), hyphens (-), and periods (.).
  --clouddcn_subnet.vpc_id
    required    string    body    Specifies the ID of the VPC where the CloudDCN subnet is located.
  --clouddcn_subnet.availability_zone
    optional    string    body    Specifies the AZ where the CloudDCN subnet is located.
  --clouddcn_subnet.description
    optional    string    body    Provides supplementary information about the CloudDCN subnet.
    The value can contain no more than 255 characters and cannot contain angle brackets (< or >).
  --clouddcn_subnet.dns_nameservers.[N]
    optional    array<string>    body    Specifies the DNS server addresses of the CloudDCN subnet. This field is required if you want to use more than two DNS servers.
    Constraints: This parameter value is the superset of both DNS server address 1 and DNS server address 2. IPv6 addresses are not supported.
    If this parameter is not specified, the private DNS function cannot be used.
    [See available private DNS server addresses.](https://support.huaweicloud.com/en-us/dns_faq/dns_faq_002.html)
    [Obtain DNS server addresses using APIs.](https://support.huaweicloud.com/en-us/api-dns/dns_api_69001.html)
  --clouddcn_subnet.tags.[N].key
    optional    string    body    Tag key.
  --clouddcn_subnet.tags.[N].value
    optional    string    body    Tag value.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VPC CreateClouddcnSubnet/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VPC CreateClouddcnSubnet/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "clouddcn_subnet": {
      "availability_zone": "string",
      "cidr": "string",
      "description": "string",
      "dns_nameservers": [
        {}
      ],
      "gateway_ip": "string",
      "name": "string",
      "tags": [
        {
          "key": "string",
          "value": "string"
        }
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
hcloud VPC CreateClouddcnSubnet/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  clouddcn_subnet.id
    string    Specifies the ID of the CloudDCN subnet.
  clouddcn_subnet.project_id
    string    Specifies the ID of the project where the VPC is used.
  clouddcn_subnet.name
    string    Specifies the name of the CloudDCN subnet.
    The value can contain 1 to 64 characters, including letters, digits, underscores (_), hyphens (-), and periods (.).
  clouddcn_subnet.description
    string    Provides supplementary information about the CloudDCN subnet.
    The value can contain no more than 255 characters and cannot contain angle brackets (< or >).
  clouddcn_subnet.cidr
    string    Specifies the CIDR block of the CloudDCN subnet.
    Value range: a CIDR block of the VPC.
    Constraints: The value must be in CIDR format, and its netmask length cannot be greater than 28.
  clouddcn_subnet.gateway_ip
    string    Specifies the gateway address of the CloudDCN subnet.
    Value range: an IP address in the CloudDCN subnet.
    Constraints: The value must be a valid IP address.
  clouddcn_subnet.dns_nameservers.[N]
    array<string>    Specifies the IP addresses of DNS servers on the CloudDCN subnet.
  clouddcn_subnet.vpc_id
    string    Specifies the ID of the VPC where the CloudDCN subnet is located.
  clouddcn_subnet.created_at
    string    Specifies the time (UTC) when the CloudDCN subnet is created.
    Format: *yyyy-MM-ddTHH:mm:ss*.
  clouddcn_subnet.updated_at
    string    Specifies the time (UTC) when the CloudDCN subnet is updated.
    Format: *yyyy-MM-ddTHH:mm:ss*.
  clouddcn_subnet.availability_zone
    string    Specifies the AZ where the CloudDCN subnet is located.
  clouddcn_subnet.tags.[N].key
    string    Tag key.
  clouddcn_subnet.tags.[N].value
    string    Tag value.
  clouddcn_subnet.enterprise_project_id
    string    Specifies the enterprise project ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "clouddcn_subnet": {
    "availability_zone": "az1",
    "cidr": "192.168.20.0/24",
    "description": "",
    "dns_nameservers": [
      "114.xx.xx.114",
      "1114.xx.xx.115"
    ],
    "enterprise_project_id": "4wwfd521-9433-b168-3df1-953c64b8f930",
    "gateway_ip": "192.168.20.1",
    "id": "4779ab1c-7c1a-44b1-a02e-93dfc361b32d",
    "name": "clouddcn-subnet01",
    "project_id": "087679f0aa80d32a2f4ec0172f5e902b",
    "tags": [
      {
        "key": "test_key",
        "value": "test_value"
      }
    ],
    "vpc_id": "3ec3b33f-ac1c-4630-ad1c-7dba1ed79d85"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
