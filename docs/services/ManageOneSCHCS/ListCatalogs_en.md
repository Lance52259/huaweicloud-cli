# ListCatalogs

Query the catalogs of registered services.

Example of curl calling:
```
curl -i -H "Content-Type: application/json" -H "Accept: application/json" -X GET "https://{endpoint}/silvan/rest/v1.0/catalogs"
```


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /silvan/rest/v1.0/catalogs`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Language
    optional    string    header    The language based on which service catalogs are queried. The value can be zh-cn (Chinese) or en-us (English). If it is not specified, the service catalogs in all languages are queried.
  --id
    optional    integer    query    The service catalog ID. This parameter is optional. If it is not specified, all service catalogs are queried.
```

## Examples

```bash
hcloud ManageOneSCHCS ListCatalogs --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "catalogs": [
    {
      "css": "Network",
      "id": 3,
      "locale": "en-us",
      "name": "Network",
      "order": 1,
      "seqId": "4671751145141"
    }
  ],
  "total": 1
}
```

## Common Error Codes

No built-in error code data for this service.
