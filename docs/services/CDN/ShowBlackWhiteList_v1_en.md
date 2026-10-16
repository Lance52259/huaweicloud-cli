# ShowBlackWhiteList

This API is used to query the access control list (ACL) configured for a domain name.

- Service: CDN (CDN)
- API Version: v1
- Request: `GET /v1.0/cdn/domains/{{domain_id}}/ip-acl`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --domain_id
    required    string    path    Specifies the ID of the domain name whose ACL is to be queried. For details, see *Querying Details About a Domain Name*.
  --enterprise_project_id
    optional    string    query    Enterprise project that the resource belongs to. This parameter is valid only when the enterprise project function is enabled. The value **all** indicates all projects. This parameter is mandatory when you use an IAM user to call this API.
    
    Obtain the enterprise project ID by calling the ListEnterpriseProject API of Enterprise Project Management Service (EPS).
```

## Examples

```bash
hcloud CDN ShowBlackWhiteList/v1 --cli-profile=profileName --domain_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  type
    integer    Specifies the type of the IP address filtering rule. Possible values: **0** (no blacklist or whitelist), **1** (blacklist), and **2** (whitelist).
  ip_list.[N]
    array<string>    Specifies the blacklisted or whitelisted IP addresses. If the mask is supported and available, the IP address portion of the subnet must be the first IP address on that block.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "ip_list": [
    "10.23.3.3",
    "10.12.3.0/24"
  ],
  "type": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
