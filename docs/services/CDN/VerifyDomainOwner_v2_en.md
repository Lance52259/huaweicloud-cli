# VerifyDomainOwner

This API is used to verify the ownership of a domain name.

- Service: CDN (CDN)
- API Version: v2
- Request: `POST /v1.0/cdn/configuration/domains/{{domain_name}}/verify-owner`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_name
    required    string    path    Domain name.
  --verify_type
    optional    string    body    Verification type.
    - **dns**: DNS record.
    - **file**: file upload.
    - **all**: DNS record and file upload.
```

## Examples

```bash
hcloud CDN VerifyDomainOwner/v2 --cli-profile=profileName --domain_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  result
    boolean    Whether the verification is successful. Possible values: **true** (yes) and **false** (no).
  status
    string    **Definition**
    Domain name verification status, indicating whether the domain name belongs to the current account.
    **Constraints**
    N/A
    **Range**
    - **DomainExist**: The domain name belongs to the account.
    - **DomainNotExist**: The domain name does not belong to the account.
    
    **Default Value**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": true,
  "status": "DomainExist"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
