# RegisterCloudInfraInfo

Register system cloudInfra information for 3rd.

- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `POST /rest/system/v1/resourcepool/register`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --locales
    required    string    body    Indicates the internationalization information of resource pool names.
  --logicalRegionNativeId
    required    string    body    Indicates the native ID of a region.
  --type
    required    string    body    Indicates the resource pool type.
  --cloudInfraAttrs.[N].attr
    optional    string    body    Indicates the resource pool attribute name.
  --cloudInfraAttrs.[N].value
    optional    string    body    Indicates the resource pool attribute value.
```

## Examples

1. Run `hcloud ManageOneOCHCS RegisterCloudInfraInfo --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneOCHCS RegisterCloudInfraInfo --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "cloudInfraAttrs": [
      {
        "attr": "value",
        "value": "value"
      }
    ],
    "locales": "value",
    "logicalRegionNativeId": "value",
    "type": "value"
  }
}
```

```bash
hcloud ManageOneOCHCS RegisterCloudInfraInfo --cli-profile=profileName --cli-jsonInput=request.json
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
