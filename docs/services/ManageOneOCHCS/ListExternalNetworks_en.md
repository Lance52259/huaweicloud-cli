# ListExternalNetworks

Query the external network list in a cloud resource pool.

- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `GET /rest/serviceaccess/v3.0/external-networks`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

## Output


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
