# DeleteDomain

This API is used to delete an accelerated domain name.

- Service: CDN (CDN)
- API Version: v2
- Request: `DELETE /v1.0/cdn/domains/{{domain_id}}`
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
```

## Examples

```bash
hcloud CDN DeleteDomain/v2 --cli-profile=profileName --domain_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "domain": {
    "auto_refresh_preheat": 0,
    "business_type": "web",
    "cname": "example1.example2.com.c.example3.com",
    "create_time": 1532405584521,
    "disabled": 0,
    "domain_name": "example1.example2.com",
    "domain_origin_host": {
      "customize_domain": "example1.example2.com",
      "domain_id": "ff80808***********************07d",
      "origin_host_type": "accelerate"
    },
    "domain_status": "deleting",
    "follow_status": "off",
    "https_status": 2,
    "id": "ff80808***********************07d",
    "locked": 0,
    "modify_time": 1532406543021,
    "origin_status": "on",
    "range_status": "off",
    "service_area": "mainland_china",
    "sources": [
      {
        "active_standby": 1,
        "domain_id": "ff80808***********************07d",
        "http_port": 80,
        "https_port": 443,
        "ip_or_domain": "1.2.3.4",
        "origin_type": "ipaddr"
      }
    ],
    "user_domain_id": "6e3********************************441"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
