# GetDVS

Query details about a specified DVS.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/orchestration/v3.0/fcvpc/dvswitchs/{{dvs_switch_id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Language
    optional    string    header    Indicates a language information.
  --dvs_switch_id
    required    string    path    Indicates the DVS ID.
  --cloud_infra_id
    required    string    query    Indicates the cloud resource pool ID.
```

## Examples

```bash
hcloud ManageOneSCHCS GetDVS --cli-profile=profileName --dvs_switch_id=value --cloud_infra_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "name": "string",
  "vlanPoolSet": [
    {
      "end_vlan_id": 0,
      "start_vlan_id": 0
    }
  ]
}
```

## Common Error Codes

No built-in error code data for this service.
