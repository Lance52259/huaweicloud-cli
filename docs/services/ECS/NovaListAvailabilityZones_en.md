# NovaListAvailabilityZones

This API is used to query AZs.

- Service: ECS (ECS)
- API Version: v2
- Request: `GET /v2.1/{{project_id}}/os-availability-zone`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
```

## Examples

```bash
hcloud ECS NovaListAvailabilityZones --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  availabilityZoneInfo.[N].hosts.[N]
    array<string>    The parameter is set to null.
  availabilityZoneInfo.[N].zoneName
    string    Specifies the AZ name.
  availabilityZoneInfo.[N].zoneState.available
    boolean    Specifies the AZ status.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "availabilityZoneInfo": [
    {
      "hosts": null,
      "zoneName": "az1.dc1",
      "zoneState": {
        "available": true
      }
    },
    {
      "hosts": null,
      "zoneName": "vmware.az1",
      "zoneState": {
        "available": true
      }
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
