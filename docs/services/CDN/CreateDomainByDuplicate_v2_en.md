# CreateDomainByDuplicate

This API is used to copy the configuration of an existing domain name to a new domain name.
- You have enabled CDN.
- If the service area of a domain name includes the Chinese mainland, the domain name must have been licensed by the Ministry of Industry and Information Technology (MIIT).
- A single tenant can call this API 20 times per minute.

- Service: CDN (CDN)
- API Version: v2
- Request: `POST /v1.0/cdn/configuration/domains/duplicate`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_name
    required    string    body    **Definition**
    Domain name to be added to the CDN console for acceleration.
    > Adding a wildcard domain name automatically enables CDN acceleration for all associated secondary domain names.
    
    **Constraints**
    An acceleration domain name must be unique.
    **Range**
    - A domain name can contain up to 200 characters.
    - A domain name can contain only letters, digits, hyphens (-), and periods (.). It cannot start or end with a hyphen or period.
    - Wildcard characters (\*) are supported. A wildcard domain name must start with a wildcard character (\*).
    - Each domain name label (for example, xxx in xxx.xxx.com) can contain up to 63 characters.
    
    **Default Value**
    N/A
  --reference_domain_name
    required    string    body    **Definition**
    Existing domain name whose configuration is copied to the new domain name.
    
    **Constraints**
    The domain name must have been added to CDN.
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

```bash
hcloud CDN CreateDomainByDuplicate/v2 --cli-profile=profileName --domain_name=value --reference_domain_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Error response example (HTTP 400)

```json
{
  "error": {
    "error_code": "CDN.0001",
    "error_msg": "Parameter error."
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
