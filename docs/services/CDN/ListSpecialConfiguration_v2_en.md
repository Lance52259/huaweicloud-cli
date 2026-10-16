# ListSpecialConfiguration

This API is used to query special configurations of a domain name. Currently, memo information can be queried.
- A single tenant can call this API 15 times per second.

- Service: CDN (CDN)
- API Version: v2
- Request: `GET /v1.0/cdn/configuration/special-configurations`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --domain_name
    required    string    query    **Definition**
    Domain name.
    
    **Constraints**
    You can query only domain names that have been added to CDN.
    **Range**
    N/A
    **Default Value**
    N/A
  --page_number
    optional    integer    query    **Definition**
    Page number to be queried.
    **Constraints**
    N/A
    **Range**
    1 to 65,535
    **Default Value**
    1
  --page_size
    optional    integer    query    **Definition**
    Number of domain names on each page.
    **Constraints**
    N/A
    **Range**
    1 to 10,000
    **Default Value**
    30
```

## Examples

```bash
hcloud CDN ListSpecialConfiguration/v2 --cli-profile=profileName --domain_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "specialConfigurations": [
    {
      "create_time": 1735660800000,
      "note": "Memo."
    }
  ],
  "total": 1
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
