# UpdateDomainApiAclPolicy

This API is provided for the [administrator](https://support.huaweicloud.com/en-us/usermanual-iam/iam_01_0001.html) to modify the ACL for API access.

 The API can be called using both the global endpoint and region-specific endpoints. For IAM endpoints, see [Regions and Endpoints](https://developer.huaweicloud.com/en-us/endpoint?IAM).

- Service: IAM (IAM)
- API Version: v3
- Request: `PUT /v3.0/OS-SECURITYPOLICY/domains/{{domain_id}}/api-acl-policy`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_id
    required    string    path    Account ID. For details about how to obtain the account ID, see [Obtaining the Account ID](https://support.huaweicloud.com/en-us/api-iam/iam_17_0002.html).
  --api_acl_policy.allow_address_netmasks.[N].address_netmask
    optional    string    body    IPv4 CIDR block, for example, 192.168.0.1/24.
  --api_acl_policy.allow_address_netmasks.[N].description
    optional    string    body    Description.
  --api_acl_policy.allow_ip_ranges.[N].description
    optional    string    body    Description.
  --api_acl_policy.allow_ip_ranges.[N].ip_range
    optional    string    body    IP address range, for example, 0.0.0.0-255.255.255.255.
  --api_acl_policy.allow_vpc_endpoints.[N].description
    optional    string    body    Description.
  --api_acl_policy.allow_vpc_endpoints.[N].vpc_endpoint_id
    optional    string    body    VPC Endpoints, for example, 8di3jdu38d7jhfa7df68adyfiadfia6d.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IAM UpdateDomainApiAclPolicy/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IAM UpdateDomainApiAclPolicy/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "api_acl_policy": {
      "allow_address_netmasks": [
        {
          "address_netmask": "192.168.0.1/24",
          "description": "string"
        }
      ],
      "allow_ip_ranges": [
        {
          "description": "string",
          "ip_range": "0.0.0.0-255.255.255.255"
        }
      ],
      "allow_vpc_endpoints": [
        {
          "description": "string",
          "vpc_endpoint_id": "8di3jdu38d7jhfa7df68adyfiadfia6d"
        }
      ]
    }
  },
  "path": {
    "domain_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud IAM UpdateDomainApiAclPolicy/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  api_acl_policy.allow_address_netmasks.[N].address_netmask
    string    IPv4 CIDR block, for example, 192.168.0.1/24.
  api_acl_policy.allow_address_netmasks.[N].description
    string    Description.
  api_acl_policy.allow_ip_ranges.[N].description
    string    Description.
  api_acl_policy.allow_ip_ranges.[N].ip_range
    string    IP address range, for example, 0.0.0.0-255.255.255.255.
  api_acl_policy.allow_vpc_endpoints.[N].description
    string    Description.
  api_acl_policy.allow_vpc_endpoints.[N].vpc_endpoint_id
    string    VPC Endpoints, for example, 8di3jdu38d7jhfa7df68adyfiadfia6d.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "api_acl_policy": {
    "allow_address_netmasks": [
      {
        "address_netmask": "192.168.0.1/23",
        "description": ""
      },
      {
        "address_netmask": "192.168.0.1/24",
        "description": ""
      }
    ],
    "allow_ip_ranges": [
      {
        "description": "",
        "ip_range": "0.0.0.0-255.255.255.255"
      },
      {
        "description": "",
        "ip_range": "0.0.0.0-255.255.255.253"
      }
    ]
  }
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "IAM.0072",
  "error_msg": "'%(key)s' is a required property."
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "IAM.0006",
  "error_msg": "An unexpected error prevented the server from fulfilling your request."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
