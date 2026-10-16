# ShowCentralNetworkGdgwAttachment

This API is used to query the details about a global DC gateway on the central network.

- Service: CC (CC)
- API Version: v3
- Request: `GET /v3/{{domain_id}}/gcn/central-network/{{central_network_id}}/gdgw-attachments/{{gdgw_attachment_id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --central_network_id
    required    string    path    Central network ID.
  --domain_id
    required    string    path    Account ID.
  --gdgw_attachment_id
    required    string    path    ID of the global DC gateway attachment on the central network.
```

## Examples

```bash
hcloud CC ShowCentralNetworkGdgwAttachment/v3 --cli-profile=profileName --central_network_id=value --domain_id=value --gdgw_attachment_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "central_network_gdgw_attachment": {
    "bandwidth_size": 20,
    "bandwidth_type": "BandwidthPackage",
    "central_network_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
    "central_network_plane_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
    "created_at": "2023-10-09T10:12:28.127Z",
    "description": "description",
    "domain_id": "XXX",
    "enterprise_router_attachment_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
    "enterprise_router_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
    "enterprise_router_project_id": "XXX",
    "enterprise_router_region_id": "region-abc",
    "enterprise_router_site_code": "site-abc",
    "global_connection_bandwidth_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
    "global_dc_gateway_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
    "global_dc_gateway_peer_link_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
    "global_dc_gateway_project_id": "XXX",
    "global_dc_gateway_region_id": "region-abc",
    "global_dc_gateway_site_code": "site-abc",
    "id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
    "is_frozen": false,
    "name": "name",
    "state": "AVAILABLE",
    "updated_at": "2023-10-09T10:12:28.127Z"
  },
  "request_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
