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

Successful response (HTTP 200) fields:

```text
  dns_verify_type
    string    DNS record type. Possible values:
    - **TXT**: TXT record
  dns_verify_name
    string    Name of the host record resolved by DNS.
  file_verify_url
    string    File upload URL.
  domain_name
    string    Domain name.
  verify_domain_name
    string    Verified domain name.
  file_verify_filename
    string    Name of the uploaded file.
  verify_content
    string    Verification value, which is the DNS record value or file content.
  file_verify_domains.[N]
    array<string>    List of domain names verified using file upload.
```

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
