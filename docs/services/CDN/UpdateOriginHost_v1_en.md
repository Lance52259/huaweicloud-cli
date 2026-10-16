# UpdateOriginHost

This API is used to modify the configuration of a retrieval host. A retrieval host is the domain name accessed by CDN nodes when the nodes retrieve content from the origin server. It is specified in the header of an HTTP retrieval request.

- Service: CDN (CDN)
- API Version: v1
- Request: `PUT /v1.0/cdn/domains/{{domain_id}}/originhost`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --domain_id
    required    string    path    Domain name ID.
  --enterprise_project_id
    optional    string    query    Enterprise project that the domain name to be modified belongs to. This parameter is valid only when the enterprise project function is enabled. The value **all** indicates all projects. This parameter is mandatory when you use an IAM user to call this API.
    
    Obtain the enterprise project ID by calling the ListEnterpriseProject API of Enterprise Project Management Service (EPS).
  --origin_host.origin_host_type
    required    string    body    Host type. Possible values: **ipaddr** (origin server IP address), **domain** (origin server domain name), and **obs_bucket** (OBS bucket domain name).
  --origin_host.customize_domain
    optional    string    body    Specifies the custom domain name. This parameter is mandatory when **origin_host_type** is set to **customize**.
```

## Examples

1. Run `hcloud CDN UpdateOriginHost/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CDN UpdateOriginHost/v1 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "origin_host": {
      "customize_domain": "value",
      "origin_host_type": "value"
    }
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
hcloud CDN UpdateOriginHost/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  origin_host.domain_id
    string    Specifies the domain name ID. For details, see *Querying Details About a Domain Name*.
  origin_host.origin_host_type
    string    Host type. Possible values: **accelerate** (Select the acceleration domain name as the retrieval host domain name), **customize** (Use the user-defined domain name as the retrieval host domain name).
  origin_host.customize_domain
    string    Specifies the custom domain name of the retrieval host.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "origin_host": {
    "customize_domain": "www.example1.com",
    "domain_id": "ff80*************************d71",
    "origin_host_type": "customize"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
