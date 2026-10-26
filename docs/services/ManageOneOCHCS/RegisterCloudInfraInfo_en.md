# RegisterCloudInfraInfo

Register system cloudInfra information for 3rd.

- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `POST /rest/system/v1/resourcepool/register`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneOCHCS RegisterCloudInfraInfo --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneOCHCS RegisterCloudInfraInfo --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneOCHCS RegisterCloudInfraInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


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
