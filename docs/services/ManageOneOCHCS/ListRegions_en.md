# ListRegions

Query all regions in the system.

- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `GET /rest/serviceaccess/v3.0/regions`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --name
    optional    string    query    Indicates the region name used for filtering regions. The value can contain 0 to 512 characters.
  --type
    optional    string    query    Indicates the region type used for filtering regions. The value can be private_cloud, CRS or HWS.
```

## Examples

```bash
hcloud ManageOneOCHCS ListRegions --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "records": [
    {
      "cloud_infras": [
        {
          "description": null,
          "id": "NFVI_xian-alpha-1",
          "name": "NFVI_xian-alpha-1",
          "services": [
            {
              "description": null,
              "id": "f0f3a2a3f6a5402c897608100056943b",
              "name": "fusionmanager",
              "type": "fusionmanager"
            },
            {
              "description": null,
              "id": "ae2142f4109e44148e86219636872d9d",
              "name": "nova_legacy",
              "type": "compute_legacy"
            }
          ],
          "type": "NFVI",
          "version": "V100R006C10"
        }
      ],
      "id": "xian-alpha-1",
      "locales": "{\"zh_cn\":\"alpha-1\",\"en_us\":\"xian-alpha-1\"}",
      "name": "xian-alpha-1",
      "type": "private_cloud"
    },
    {
      "cloud_infras": [
        {
          "description": null,
          "id": "NFVI_xian-alpha-2",
          "name": "NFVI_xian-alpha-2",
          "type": "NFVI",
          "version": "V100R006C10"
        }
      ],
      "id": "xian-alpha-2",
      "locales": "{\"zh_cn\":\"alpha-2\",\"en_us\":\"xian-alpha-2\"}",
      "name": "xian-alpha-2",
      "type": "private_cloud"
    }
  ],
  "total": 2
}
```

## Common Error Codes

No built-in error code data for this service.
