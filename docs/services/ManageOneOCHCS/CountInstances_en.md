# CountInstances

Query the number of resource instances.

- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `GET /rest/tenant-resource/v1/instances/count/{{dimension-name}}/{{dimension-id}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --dimension-id
    required    string    path    Indicates the ID of the query dimension.
  --dimension-name
    required    string    path    Indicates the name of the query dimension.
  --inherit
    optional    string    query    Indicates the inherit relationship, that is, whether a subtree is involved. The default value is **false**.
```

## Examples

```bash
hcloud ManageOneOCHCS CountInstances --cli-profile=profileName --dimension-id=value --dimension-name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "objList": [
    {
      "count": 0,
      "serviceName": "ECS"
    },
    {
      "count": 0,
      "serviceName": "EVS"
    },
    {
      "count": 0,
      "serviceName": "VPC"
    },
    {
      "count": 0,
      "serviceName": "BMS"
    },
    {
      "count": 0,
      "serviceName": "ELB"
    },
    {
      "count": 0,
      "serviceName": "VFW"
    },
    {
      "count": 0,
      "serviceName": "EIP"
    },
    {
      "count": 0,
      "serviceName": "IMS"
    }
  ]
}
```

## Common Error Codes

No built-in error code data for this service.
