# ListExternalNetworks

Query the external network list in a cloud resource pool.

- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `GET /rest/serviceaccess/v3.0/external-networks`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --cloud_infra_id
    required    string    query    Indicates a cloud resource pool ID.
  --network_id
    optional    string    query    Indicates the external network ID.
```

## Examples

```bash
hcloud ManageOneOCHCS ListExternalNetworks --cli-profile=profileName --cloud_infra_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "external_networks": [
    {
      "az_tags": [
        "ironic.type2",
        "kvm.type2"
      ],
      "description": "",
      "group_tag": "group1",
      "id": "2f17556c-8a30-4983-8011-00c4a3e6dc80",
      "name": "extnet01",
      "outlet_tags": [
        "Internet"
      ],
      "physical_network": "physnet1",
      "status": "READY",
      "vlans": [
        0
      ]
    }
  ],
  "total": 1
}
```

## Common Error Codes

No built-in error code data for this service.
