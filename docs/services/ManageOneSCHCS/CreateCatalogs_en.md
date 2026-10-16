# CreateCatalogs

Add service catalogs.

Example of curl calling:
```
curl -i -H "Content-Type: application/json" -H "Accept: application/json" -H "X-Auth-Token: xxxxxxx" -d "{"seqId": 2,"id": 0,"name": "Home","order": 0,"css": "Home","locale": "en-us"}" -X POST "https://{endpoint}/silvan/rest/v1.0/catalogs"
```


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `POST /silvan/rest/v1.0/catalogs`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Language
    optional    string    header    The language of the service catalog to be added. The value can be zh-cn (Chinese) or en-us (English).
  --css
    required    string    body    The CSS of the service catalog, The value is a string of 1 to 100 characters without < or > or 'or "
  --id
    required    integer    body    Id of service catalog
  --locale
    required    string    body    The language of service catalog, Chinese is "zh-cn", English is "en-us"
  --name
    required    string    body    Name of service catalog, The value is a string of 1 to 100 characters without < or > or 'or "
  --order
    required    integer    body    The order in which service catalogs are arranged
```

## Examples

1. Run `hcloud ManageOneSCHCS CreateCatalogs --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS CreateCatalogs --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "css": "value",
    "id": 1,
    "locale": "value",
    "name": "value",
    "order": 1
  }
}
```

```bash
hcloud ManageOneSCHCS CreateCatalogs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "operate": "success",
  "seqId": 101
}
```

## Common Error Codes

No built-in error code data for this service.
