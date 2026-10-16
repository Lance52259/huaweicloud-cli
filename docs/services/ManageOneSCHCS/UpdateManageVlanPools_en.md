# UpdateManageVlanPools

Set management VLANs for a DVS.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `POST /rest/orchestration/v3.0/fcvpc/manage-vlanpools`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Language
    optional    string    header    Indicates a language information.
  --cloud_infra_id
    required    string    body    Indicates the cloud resource pool ID.
  --dvs_urn
    required    string    body    Indicates the DVS URN.
  --manage_vlanpools.[N].end
    optional    integer    body    Indicates the end VLAN ID.
  --manage_vlanpools.[N].start
    optional    integer    body    Indicates the start VLAN ID.
```

## Examples

1. Run `hcloud ManageOneSCHCS UpdateManageVlanPools --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS UpdateManageVlanPools --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "cloud_infra_id": "value",
    "dvs_urn": "value",
    "manage_vlanpools": [
      {
        "end": 1,
        "start": 1
      }
    ]
  }
}
```

```bash
hcloud ManageOneSCHCS UpdateManageVlanPools --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

No built-in error code data for this service.
