# GetAvailableZone

Query details about an AZ in a resource pool based on a specific ID.


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/orchestration/v3.0/fcserviceaccess/available-zones/{{id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Language
    optional    string    header    Indicates the language information.
  --id
    required    string    path    Indicates the AZ ID.
  --cloud_infra_id
    required    string    query    Indicates the cloud resource pool ID.
```

## Examples

```bash
hcloud ManageOneSCHCS GetAvailableZone --cli-profile=profileName --id=value --cloud_infra_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "az_id": "3B2796AB138C3F818902A7755E438382",
  "clusters": [
    {
      "fc_id": "urn:sites:516F0A5E:clusters:364",
      "hypervisorType": "kvm",
      "id": "7D0DCF788D4E359CBA664209FD76E451",
      "name": "CNACluster2",
      "osVendor": "euler"
    }
  ],
  "name": "AZ01",
  "status": "normal",
  "type": "FC"
}
```

## Common Error Codes

No built-in error code data for this service.
