# UpdateBlackWhiteList

This API is used to set an ACL for your domain name.

- Service: CDN (CDN)
- API Version: v1
- Request: `PUT /v1.0/cdn/domains/{{domain_id}}/ip-acl`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CDN UpdateBlackWhiteList/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CDN UpdateBlackWhiteList/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "ip_list": [
      {}
    ],
    "type": 0
  },
  "path": {
    "domain_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CDN UpdateBlackWhiteList/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
