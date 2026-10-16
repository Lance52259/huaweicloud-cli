# KeystoneListRegions

This API is used to list all regions.

 The API can be called using both the global endpoint and region-specific endpoints. For IAM endpoints, see [Regions and Endpoints](https://developer.huaweicloud.com/en-us/endpoint?IAM).

- Service: IAM (IAM)
- API Version: v3
- Request: `GET /v3/regions`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
```

## Examples

```bash
hcloud IAM KeystoneListRegions/v3 --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  links.self
    string    Resource link.
  links.previous
    string    Previous resource link.
  links.next
    string    Next resource link.
  regions.[N].description
    string    Description of the region.
  regions.[N].parent_region_id
    string    null.
  regions.[N].links.self
    string    Resource link.
  regions.[N].locales.zh-cn
    string    Region name in Chinese.
  regions.[N].locales.en-us
    string    Region name in English.
  regions.[N].locales.pt-br
    string    Region name in Portuguese.
  regions.[N].locales.es-us
    string    Region name in American Spanish.
  regions.[N].locales.es-es
    string    Region name in Spanish.
  regions.[N].id
    string    Region ID.
  regions.[N].type
    string    Region type.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "links": {
    "next": null,
    "previous": null,
    "self": "https://iam.myhuaweicloud.com/v3/regions"
  },
  "regions": [
    {
      "description": "",
      "id": "cn-north-1",
      "links": {
        "self": "https://iam.myhuaweicloud.com/v3/regions/cn-north-1"
      },
      "locales": {
        "en-us": "CN North-Beijing1",
        "zh-cn": "华北-北京一"
      },
      "parent_region_id": null,
      "type": "public"
    },
    {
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
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
