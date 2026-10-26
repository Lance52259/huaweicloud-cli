# ShowVerifyDomainOwnerInfo

This API is used to query the ownership verification information of a domain name.

- Service: CDN (CDN)
- API Version: v2
- Request: `GET /v1.0/cdn/configuration/domains/{{domain_name}}/domain-verifies`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_name
    required    string    path    Domain name.
```

## Examples

```bash
hcloud CDN ShowVerifyDomainOwnerInfo/v2 --cli-profile=profileName --domain_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "dns_verify_name": "cdn_verification",
  "dns_verify_type": "TXT",
  "domain_name": "image.example.com",
  "file_verify_domains": [
    "example.com",
    "image.example.com"
  ],
  "file_verify_filename": "verification.html",
  "file_verify_url": "http://example.com/verification.html",
  "verify_content": "202************9e36",
  "verify_domain_name": "example.com"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
