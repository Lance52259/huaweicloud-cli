# QueryRegionDetail

This API is used to query region details.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /v3/regions/{{region_id}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --region_id
    required    string    path    ID of a specified region
```

## Examples

```bash
hcloud ManageOneSCHCS QueryRegionDetail --cli-profile=profileName --region_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "region": {
    "description": "",
    "id": "test-pusb999999991",
    "links": {
      "self": "None/v3/regions/test-pusb999999991"
    },
    "locales": {
      "en-us": "region_name",
      "es-es": "tsdss",
      "pt-br": "we4sd",
      "zh-cn": "nl"
    },
    "parent_region_id": null,
    "type": "public"
  }
}
```
### Error response example (HTTP 401)

```json
{
  "error": {
    "code": 401,
    "message": "token is not found or expired.",
    "title": "Unauthorized"
  }
}
```
### Error response example (HTTP 404)

```json
{
  "error_msg": "404 Route Not Found"
}
```
### Error response example (HTTP 500)

```json
{
  "error": {
    "code": 500,
    "message": "Internal Exception",
    "title": "Internal Server Error"
  }
}
```

## Common Error Codes

No built-in error code data for this service.
