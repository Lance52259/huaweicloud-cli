# ListRegions

This API is used to query regions.

- Service: RMS (RMS)
- API Version: v1
- Request: `GET /v1/resource-manager/domains/{{domain_id}}/regions`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Language
    optional    string    header    Specifies the language of the information to return. The default value is zh-cn.
  --domain_id
    required    string    path    Specifies the domain ID.
```

## Examples

```bash
hcloud RMS ListRegions --cli-profile=profileName --domain_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  value.[N].region_id
    string    Specifies the region ID.
  value.[N].display_name
    string    Specifies the display name of the region.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "value": [
    {
      "display_name": "cn-north-1",
      "region_id": "cn-north-1"
    },
    {
      "display_name": "cn-east-3",
      "region_id": "cn-east-3"
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
