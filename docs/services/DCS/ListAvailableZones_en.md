# ListAvailableZones

This API is used to query the AZ information of the current region.

- Service: DCS (DCS)
- API Version: v2
- Request: `GET /v2/available-zones`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
```

## Examples

```bash
hcloud DCS ListAvailableZones --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  region_id
    string    Region ID.
  available_zones.[N].code
    string    AZ code.
  available_zones.[N].port
    string    AZ port.
  available_zones.[N].name
    string    AZ name.
  available_zones.[N].id
    string    AZ ID.
  available_zones.[N].resource_availability
    string    Whether the AZ has available resources.
     - **true**: There are available resources in the AZ.
     - **false**: All resources have been used up in the AZ.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "available_zones": [
    {
      "code": "cn-north-4a",
      "id": "effdcbc7d4d64a02aa1fa26b42f56533",
      "name": "AZ1",
      "port": "8403",
      "resource_availability": "true"
    },
    {
      "code": "cn-north-4b",
      "id": "a0865121f83b41cbafce65930a22a6e8",
      "name": "AZ2",
      "port": "8404",
      "resource_availability": "true"
    },
    {
      "code": "cn-north-4c",
      "id": "2dcb154ac2724a6d92e9bcc859657c1e",
      "name": "AZ3",
      "port": "8408",
      "resource_availability": "true"
    }
  ],
  "region_id": "cn-north-4"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
