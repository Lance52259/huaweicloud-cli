# RegisterAvailableZoneInfo

This interface is used to register AZ information for the interconnected system.

- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `POST /rest/system/v1/available-zone/register`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --[N].availableZones.[N].az_id
    optional    string    body    Indicates the AZ ID. The value can contain 0 to 128 characters.
  --[N].availableZones.[N].cloud_infra_id
    optional    string    body    Indicates the cloud resource pool ID. The value can contain 0 to 64 characters.
  --[N].availableZones.[N].extend_param
    optional    string    body    Indicates the AZ attribute. The value can contain 0 to 512 characters.
  --[N].availableZones.[N].name
    optional    string    body    Indicates the AZ name. The value can contain 0 to 254 characters. Only letters, hyphens (-), underscores (_), and periods (.) are allowed.
  --[N].availableZones.[N].region_id
    optional    string    body    Indicates the region ID. The value can contain 0 to 32 characters.
  --[N].availableZones.[N].status
    optional    string    body    Indicates the AZ status. The value can be normal or abnormal.
  --[N].availableZones.[N].type
    optional    string    body    Indicates the AZ type. The value can contain 0 to 32 characters.
  --[N].cloudInfraId
    optional    string    body    Indicates the native ID of the resource pool.
  --[N].regionId
    optional    string    body    Indicates the native ID of a region.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneOCHCS RegisterAvailableZoneInfo --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneOCHCS RegisterAvailableZoneInfo --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "availableZones": [
      {
        "az_id": "value",
        "cloud_infra_id": "value",
        "extend_param": "value",
        "name": "value",
        "region_id": "value",
        "status": "value",
        "type": "value"
      }
    ],
    "cloudInfraId": "value",
    "regionId": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneOCHCS RegisterAvailableZoneInfo --cli-profile=profileName --cli-jsonInput=request.json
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
