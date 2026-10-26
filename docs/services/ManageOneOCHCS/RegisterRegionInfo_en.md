# RegisterRegionInfo

Register system region information for 3rd.

- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `POST /rest/system/v1/region/register`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneOCHCS RegisterRegionInfo --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneOCHCS RegisterRegionInfo --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneOCHCS RegisterRegionInfo --cli-profile=profileName --cli-jsonInput=request.json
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
