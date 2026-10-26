# ShowAvailabilityZones

This API is used to query availability zones

- Service: CDM (CDM)
- API Version: v1
- Request: `GET /v1.1/{{project_id}}/regions/{{region_id}}/availability_zones`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --region_id
    required    string    path    Region ID
```

## Examples

```bash
hcloud CDM ShowAvailabilityZones --cli-profile=profileName --project_id=value --region_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  regionId
    string    Region ID
  defaultAZ
    string    Default availability zone
  availableZones.[N].availableZoneId
    string    Region ID
  availableZones.[N].availableZoneName
    string    AZ name
  availableZones.[N].availableZoneCode
    string    AZ code
  availableZones.[N].azStatus
    string    AZ status
  availableZones.[N].type
    string    AZ type
  availableZones.[N].tags
    object    AZ tags
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "availableZones": [
    {
      "availableZoneCode": "xxx-xxx-xxx",
      "availableZoneId": "xxx-xxx-xxx",
      "availableZoneName": "xxx-xxx-xxx",
      "azStatus": "Available",
      "tags": null,
      "type": null
    }
  ],
  "defaultAZ": "xxx-xxx-xxx",
  "regionId": "xxx-xxx-xxx"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
