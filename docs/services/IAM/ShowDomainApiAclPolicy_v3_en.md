# ShowDomainApiAclPolicy

This API is used to query the ACL for API access.

 The API can be called using both the global endpoint and region-specific endpoints. For IAM endpoints, see [Regions and Endpoints](https://developer.huaweicloud.com/en-us/endpoint?IAM).

- Service: IAM (IAM)
- API Version: v3
- Request: `GET /v3.0/OS-SECURITYPOLICY/domains/{{domain_id}}/api-acl-policy`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --domain_id
    required    string    path    Account ID. For details about how to obtain the account ID, see [Obtaining Account, IAM User, Group, Project, and Agency Information](https://support.huaweicloud.com/en-us/api-iam/iam_17_0002.html).
```

## Examples

```bash
hcloud IAM ShowDomainApiAclPolicy/v3 --cli-profile=profileName --domain_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
        "address_netmask": "192.168.0.1/24",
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
        "ip_range": "0.0.0.0-255.255.255.255"
      }
    ],
    "allow_vpc_endpoints": [
      {
        "description": "",
        "vpc_endpoint_id": "8di3jdu38d7jhfa7df68adyfiadfia6d"
      },
      {
        "description": "",
        "vpc_endpoint_id": "23i3jdu38d7jhfa7df68adyfiadfia8j"
      }
    ]
  }
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "IAM.0002",
  "error_msg": "You are not authorized to perform the requested action."
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "IAM.0004",
  "error_msg": "Could not find %(target)s: %(target_id)s."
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
