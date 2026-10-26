# ShowEdgeSite

This API is used to view details about an edge site.
- This API supports fine-grained permissions for enterprise projects. For details, see ies:edgeSite:get.

- Service: CloudPond (CloudPond)
- API Version: v1
- Request: `GET /v1/{{domain_id}}/edge-sites/{{site_id}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_id
    required    string    path    Account ID in the path
  --site_id
    required    string    path    Edge site ID
```

## Examples

```bash
hcloud CloudPond ShowEdgeSite/v1 --cli-profile=profileName --domain_id=value --site_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "edge_site": {
    "availability_zone_id": null,
    "created_at": "2022-04-15T07:59:20.641Z",
    "description": "Location: Anhui",
    "domain_id": "2b76febbe5d34eac85d26435c1f15809",
    "id": "cc89b1e5-521d-4a85-be83-e6f7217fc63e",
    "location": {
      "address": "Location of the edge site: Nanshan District in Shenzhen, Guangdong",
      "city": "Shenzhen",
      "condition": {
        "environment": 0,
        "installation": "SUPPORT",
        "space": 0,
        "transport": 0
      },
      "description": "Site location",
      "district": "Nanshan",
      "province": "Guangdong",
      "zone_code": "CN"
    },
    "name": "Test site",
    "project_id": "060576838600d5762f2dc000470eb164",
    "region_id": "cn-north-4",
    "status": "initial",
    "updated_at": null
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
