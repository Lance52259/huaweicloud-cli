# ListFusionCloudProviders

Query the HUAWEI CLOUD Stack CPS physical network list. Only supported in version 6.3.1, will be deprecated in subsequent version.

- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `GET /rest/serviceaccess/v3.0/fusioncloud-providers`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --region_id
    required    string    query    HUAWEI CLOUD Stack region ID.
```

## Examples

```bash
hcloud ManageOneOCHCS ListFusionCloudProviders --cli-profile=profileName --region_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "provider": [
    {
      "description": "default physical network.",
      "name": "physnet1",
      "om_vlan": null,
      "vlanpool": {
        "end": "4000",
        "start": "1"
      }
    },
    {
      "description": null,
      "name": "123",
      "om_vlan": "",
      "vlanpool": {
        "end": "4000",
        "start": "1"
      }
    },
    {
      "description": null,
      "name": "vf001",
      "om_vlan": "",
      "vlanpool": {
        "end": "4000",
        "start": "1"
      }
    }
  ]
}
```

## Common Error Codes

No built-in error code data for this service.
