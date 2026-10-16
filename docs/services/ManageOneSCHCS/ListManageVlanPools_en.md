# ListManageVlanPools

Query management VLAN information about a specified DVS.


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/orchestration/v3.0/fcvpc/manage-vlanpools`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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
hcloud ManageOneSCHCS ListManageVlanPools --cli-profile=profileName --cloud_infra_id=value --dvs_urn=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "manage_vlanpools": [
    {
      "end": 102,
      "start": 101
    },
    {
      "end": 303,
      "start": 301
    }
  ]
}
```

## Common Error Codes

No built-in error code data for this service.
