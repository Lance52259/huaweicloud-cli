# UpdateFollow302Switch

If this function is enabled, and a CDN node receives a response with status code 302 after sending a content retrieval request to the origin server, the CDN code will jump to the address specified in the response, obtain and cache the content, and forward the content to users.

- Service: CDN (CDN)
- API Version: v1
- Request: `PUT /v1.0/cdn/domains/{{domain_id}}/follow302-switch`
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
  --follow302_status
    required    string    body    Status of 302 redirect. Possible values: **off** (disabled) and **on** (enabled).
```

## Examples

```bash
hcloud CDN UpdateFollow302Switch/v1 --cli-profile=profileName --domain_id=value --follow302_status=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  follow_status.domain_id
    string    Domain name ID.
  follow_status.follow_status
    string    Status of 302 redirect. Possible values: **off** (disabled) and **on** (enabled).
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "follow_status": {
    "domain_id": "ff1a*********************00ea",
    "follow_status": "off"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
