# ListClouddcnSubnets

This API is used to query CloudDCN subnets.

- Service: VPC (VPC)
- API Version: v3
- Request: `GET /v3/{{project_id}}/vpc/clouddcn-subnets`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    integer    query    Number of records returned on each page.
  --marker
    optional    string    query    Start resource ID of pagination query. If the parameter is left blank, only resources on the first page are queried.
  --vpc_id
    optional    string    query    Specifies the vpc_id value for filtering. This field is mandatory for the fine-grained authorization by enterprise project.
```

## Examples

```bash
hcloud VPC ListClouddcnSubnets/v3 --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  clouddcn_subnets.[N].id
    string    Specifies the ID of the CloudDCN subnet.
  clouddcn_subnets.[N].project_id
    string    Specifies the ID of the project where the VPC is used.
  clouddcn_subnets.[N].name
    string    Specifies the name of the CloudDCN subnet.
    The value can contain 1 to 64 characters, including letters, digits, underscores (_), hyphens (-), and periods (.).
  clouddcn_subnets.[N].description
    string    Provides supplementary information about the CloudDCN subnet.
    The value can contain no more than 255 characters and cannot contain angle brackets (< or >).
  clouddcn_subnets.[N].cidr
    string    Specifies the CIDR block of the CloudDCN subnet.
    Value range: a CIDR block of the VPC.
    Constraints: The value must be in CIDR format, and its netmask length cannot be greater than 28.
  clouddcn_subnets.[N].gateway_ip
    string    Specifies the gateway address of the CloudDCN subnet.
    Value range: an IP address in the CloudDCN subnet.
    Constraints: The value must be a valid IP address.
  clouddcn_subnets.[N].dns_nameservers.[N]
    array<string>    Specifies the IP addresses of DNS servers on the CloudDCN subnet.
  clouddcn_subnets.[N].vpc_id
    string    Specifies the ID of the VPC where the CloudDCN subnet is located.
  clouddcn_subnets.[N].created_at
    string    Specifies the time (UTC) when the CloudDCN subnet is created.
    Format: *yyyy-MM-ddTHH:mm:ss*.
  clouddcn_subnets.[N].updated_at
    string    Specifies the time (UTC) when the CloudDCN subnet is updated.
    Format: *yyyy-MM-ddTHH:mm:ss*.
  clouddcn_subnets.[N].availability_zone
    string    Specifies the AZ where the CloudDCN subnet is located.
  clouddcn_subnets.[N].tags.[N].key
    string    Tag key.
  clouddcn_subnets.[N].tags.[N].value
    string    Tag value.
  clouddcn_subnets.[N].enterprise_project_id
    string    Specifies the enterprise project ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "clouddcn_subnets": [
    {
      "availability_zone": "az1",
      "cidr": "192.168.20.0/24",
      "created_at": "2021-04-16T01:25:20",
      "dns_nameservers": [
        "114.114.114.114",
        "114.114.115.115"
      ],
      "enterprise_project_id": "4b9fd521-9433-b168-3df1-953c64b84321",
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
      "updated_at": "2021-08-08T02:18:02",
      "vpc_id": "3ec3b33f-ac1c-4630-ad1c-7dba1ed79d85"
    },
    {
      "availability_zone": "az1",
      "cidr": "192.168.1.0/24",
      "created_at": "2023-04-16T01:25:20",
      "dns_nameservers": [
        "114.114.114.114",
        "114.114.115.115"
      ],
      "enterprise_project_id": "4wwfd521-9433-b168-3df1-953c64b8f930",
      "gateway_ip": "192.168.1.1",
      "id": "531dec0f-3116-411b-a21b-e612e42349fd",
      "name": "clouddcn-subnet02",
      "project_id": "087679f0aa80d32a2f4ec0172f5e902b",
      "tags": [
        {
          "key": "test_key",
          "value": "test_value"
        }
      ],
      "updated_at": "2023-08-08T02:18:02",
      "vpc_id": "3ec3b33f-ac1c-4630-ad1c-7dba1ed79d85"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
