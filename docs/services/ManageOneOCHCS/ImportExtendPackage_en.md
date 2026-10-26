# ImportExtendPackage

Import an extension package.
|SLA Item|Definition|
|-----|-----|
|Request Success Rate| ≥99.9%|
|Availability|Tier 1|
|Data Consistency|Whether data is consistent (the inconsistency duration is shorter than 1 minute).|
|Throughput|60 times/minute|
|TP50 request delay|500 ms|
|TP99.9 request Delay|1000 ms|


- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `POST /rest/moautoops/v1/extends/action/import`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --fileName
    required    string    query    Indicates the package name.The maximum length is 512 characters.
  --ascFile
    optional    string    body    Signature file for the extension file to be uploaded. This parameter is mandatory when you need to upload an extension file. The signature file cannot exceed 2 MB.
  --file
    optional    string    body    Extension file to be uploaded. This parameter is mandatory when you need to upload an extension file. The extension file cannot exceed 2 MB.
```

## Examples

```bash
hcloud ManageOneOCHCS ImportExtendPackage --cli-profile=profileName --fileName=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "code": 0,
  "detail": null,
  "message": null,
  "status": "200"
}
```

## Common Error Codes

No built-in error code data for this service.
