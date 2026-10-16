# RegisterRegionInfo

Register system region information for 3rd.

- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `POST /rest/system/v1/region/register`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --isAddResourcePool
    optional    boolean    query    Indicates whether to add a resource pool.
  --globalId
    required    string    body    Indicates the ID of the region on Operation Management Portal.
  --locales
    required    string    body    Indicates the internationalization information of region names.
  --name
    required    string    body    Indicates the region name.
  --nativeId
    required    string    body    Indicates the region ID.
  --type
    required    string    body    Indicates the region type.
  --cloudPlatformType
    optional    string    body    Cloud Platform Type.
  --manufacturer
    optional    string    body    Manufacturer
  --remark
    optional    string    body    Description.
  --status
    optional    string    body    Indicates the region status.
  --version
    optional    string    body    Indicates the region ID.
```

## Examples

1. Run `hcloud ManageOneOCHCS RegisterRegionInfo --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneOCHCS RegisterRegionInfo --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "cloudPlatformType": "value",
    "globalId": "value",
    "locales": "value",
    "manufacturer": "value",
    "name": "value",
    "nativeId": "value",
    "remark": "value",
    "status": "value",
    "type": "value",
    "version": "value"
  },
  "query": {
    "isAddResourcePool": true
  }
}
```

```bash
hcloud ManageOneOCHCS RegisterRegionInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "description": "success",
  "language": "en_us"
}
```

## Common Error Codes

No built-in error code data for this service.
