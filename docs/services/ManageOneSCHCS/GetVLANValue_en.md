# GetVLANValue

Querying the VLAN pools that are not in use in the DVS.


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/orchestration/v3.0/fcvpc/available-vlanpools`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Language
    optional    string    header    Indicates a language information.
  --cloud_infra_id
    required    string    query    Indicates the cloud resource pool ID.
  --dvs_urn
    required    string    query    Indicates the DVS URN.
```

## Examples

```bash
hcloud ManageOneSCHCS GetVLANValue --cli-profile=profileName --cloud_infra_id=value --dvs_urn=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "vlan_pools": [
    {
      "end_id": 18,
      "start_id": 15
    }
  ]
}
```

## Common Error Codes

No built-in error code data for this service.
