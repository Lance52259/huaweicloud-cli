# ActionExternalNetwork

Associate with an external network.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `PUT /rest/orchestration/v3.0/fcvpc/available-external-networks/action`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Language
    optional    string    header    Indicates a language information.
  --cloud_infra_id
    required    string    body    Indicates a cloud resource pool ID.
  --vdc_id
    required    string    body    Indicates the VDC ID.
  --associate_external_networks.[N]
    optional    array<string>    body    Indicates the IDs of external networks to be associated at a time.
  --unassociate_all
    optional    boolean    body    Indicates that all external networks are to be disassociated.
  --unassociate_external_networks.[N]
    optional    array<string>    body    Indicates the IDs of external networks to be disassociated at a time.
```

## Examples

1. Run `hcloud ManageOneSCHCS ActionExternalNetwork --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ActionExternalNetwork --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "associate_external_networks": [
      {}
    ],
    "cloud_infra_id": "value",
    "unassociate_all": true,
    "unassociate_external_networks": [
      {}
    ],
    "vdc_id": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS ActionExternalNetwork --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

No built-in error code data for this service.
