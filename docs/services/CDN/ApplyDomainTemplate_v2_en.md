# ApplyDomainTemplate

Applying a Domain Name Template.

- Service: CDN (CDN)
- API Version: v2
- Request: `POST /v1.0/cdn/configuration/templates/{{tml_id}}/apply`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --tml_id
    required    string    path    **Definition**
    Domain name template ID, which can be obtained by calling the API for listing domain name templates.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --resources
    optional    string    body    **Definition**
    Domain name list. Domain names are separated by commas (,).
    **Constraints**
    N/A
    **Range**
    Up to 50 domain names at a go.
    **Default Value**
    N/A
```

## Examples

```bash
hcloud CDN ApplyDomainTemplate/v2 --cli-profile=profileName --tml_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "detail": [
    {
      "domain_name": "www.example.com",
      "status": "success"
    }
  ],
  "id": "example********************tmli",
  "status": "success"
}
```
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
