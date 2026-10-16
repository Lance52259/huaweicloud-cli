# UpdateBlackWhiteList

This API is used to set an ACL for your domain name.

- Service: CDN (CDN)
- API Version: v1
- Request: `PUT /v1.0/cdn/domains/{{domain_id}}/ip-acl`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --domain_id
    required    string    path    Specifies the ID of the domain name for which an ACL is to be set. For details, see *Querying Details About a Domain Name*.
  --enterprise_project_id
    optional    string    query    Enterprise project that the domain name to be modified belongs to. This parameter is valid only when the enterprise project function is enabled. The value **all** indicates all projects. This parameter is mandatory when you use an IAM user to call this API.
    
    Obtain the enterprise project ID by calling the ListEnterpriseProject API of Enterprise Project Management Service (EPS).
  --type
    required    integer    body    Specifies the type of the IP address filtering rule. Possible values: **0** (no blacklist or whitelist), **1** (blacklist), and **2** (whitelist).
  --ip_list.[N]
    optional    array<string>    body    Specifies the blacklisted or whitelisted IP addresses. If the mask is supported and available, the IP address portion of the subnet must be the first IP address on that block.
```

## Examples

1. Run `hcloud CDN UpdateBlackWhiteList/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CDN UpdateBlackWhiteList/v1 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "ip_list": [
      {}
    ],
    "type": 1
  },
  "path": {
    "domain_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

```bash
hcloud CDN UpdateBlackWhiteList/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  code
    string    Specifies the response code.
  result
    string    Specifies the response result.
  data
    object    Specifies the response data.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "code": "success",
  "data": {},
  "result": "operate success!"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
