# ListTenantResourceStatistics

Query the statistics of resource instances.This interface is only provided for users of the operation plane of ManageOne 6.0.X. Other users are not advised to use this interface.

- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `GET /rest/tenant-resource/v1/instances/allocate-statistics/{{dimension-name}}/{{dimension-id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --dimension-id
    required    string    path    Indicates the ID of the query dimension.
  --dimension-name
    required    string    path    Indicates the name of the query dimension. Only **vdc** is supported.
```

## Examples

```bash
hcloud ManageOneOCHCS ListTenantResourceStatistics --cli-profile=profileName --dimension-id=value --dimension-name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "objList": [
    {
      "azones": [
        {
          "allocatedDisk": [
            {
              "size": 3,
              "volumeTypeId": "volumeType01",
              "volumeTypeName": "volumeType01"
            },
            {
              "size": 4,
              "volumeTypeId": "volumeType02",
              "volumeTypeName": "volumeType02"
            }
          ],
          "allocatedEcs": 1,
          "allocatedMemory": 3,
          "allocatedVcpu": 2,
          "azoneId": "azone01",
          "azoneName": "azone01"
        },
        {
          "allocatedDisk": [
            {
              "size": 2,
              "volumeTypeId": "volumeType01",
              "volumeTypeName": "volumeType01"
            },
            {
              "size": 1,
              "volumeTypeId": "volumeType02",
              "volumeTypeName": "volumeType02"
            }
          ],
          "allocatedEcs": 4,
          "allocatedMemory": 6,
          "allocatedVcpu": 5,
          "azoneId": "azone02",
          "azoneName": "azone02"
        }
      ],
      "regionId": "region01",
      "regionName": "region01"
    },
    {
      "azones": [
        {
          "allocatedDisk": [
            {
              "size": 3,
              "volumeTypeId": "volumeType01",
              "volumeTypeName": "volumeType01"
            },
            {
              "size": 4,
              "volumeTypeId": "volumeType02",
              "volumeTypeName": "volumeType02"
            }
          ],
          "allocatedEcs": 32,
          "allocatedMemory": 32,
          "allocatedVcpu": 32,
          "azoneId": "azone02",
          "azoneName": "azone02"
        }
      ],
      "regionId": "region02",
      "regionName": "region02"
    }
  ]
}
```

## Common Error Codes

No built-in error code data for this service.
