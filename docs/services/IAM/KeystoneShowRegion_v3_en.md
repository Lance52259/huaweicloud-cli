# KeystoneShowRegion

This API is used to query region details.

 The API can be called using both the global endpoint and region-specific endpoints. For IAM endpoints, see [Regions and Endpoints](https://developer.huaweicloud.com/en-us/endpoint?IAM).

- Service: IAM (IAM)
- API Version: v3
- Request: `GET /v3/regions/{{region_id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --region_id
    required    string    path    ID of the region to be queried. You can obtain a region ID by using the API described in [Listing Regions](https://support.huaweicloud.com/en-us/api-iam/iam_05_0001.html) or [using the console](https://console.huaweicloud.com/iam/?agencyId=d15f57bd355d4514bd9618bd648dd432®ion=cn-east-2&locale=en-us).
```

## Examples

```bash
hcloud IAM KeystoneShowRegion/v3 --cli-profile=profileName --region_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  region.description
    string    Description of the region.
  region.parent_region_id
    string    null.
  region.links.self
    string    Resource link.
  region.locales.zh-cn
    string    Region name in Chinese.
  region.locales.en-us
    string    Region name in English.
  region.locales.pt-br
    string    Region name in Portuguese.
  region.locales.es-us
    string    Region name in American Spanish.
  region.locales.es-es
    string    Region name in Spanish.
  region.id
    string    Region ID.
  region.type
    string    Region type.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "region": {
    "description": "",
    "id": "la-south-2",
    "links": {
      "self": "https://iam.myhuaweicloud.com/v3/regions/la-south-2"
    },
    "locales": {
      "en-us": "LA-Santiago",
      "es-es": "LA-Santiago",
      "es-us": "AL-Santiago de Chile1",
      "pt-br": "AL-Santiago",
      "zh-cn": "拉美-圣地亚哥"
    },
    "parent_region_id": null,
    "type": "public"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
