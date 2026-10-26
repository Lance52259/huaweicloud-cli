# ShowInspectPackagesInfo

Querying service inspect packages info

- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `GET /oc/fusioncare/v1/inspect-packages/info`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --regionName
    required    string    query    region name.
  --pageNo
    optional    string    query    page no
  --pageSize
    optional    string    query    page size
```

## Examples

```bash
hcloud ManageOneOCHCS ShowInspectPackagesInfo --cli-profile=profileName --regionName=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "inspectionPackageInfo": [
    {
      "addTime": "202209161215",
      "cloudService": "ECS",
      "cloudServiceVersion": "8.1.0",
      "index": 1,
      "packageVersion": "202209161215",
      "regionId": "cn-region-1",
      "status": 1
    }
  ]
}
```

## Common Error Codes

No built-in error code data for this service.
