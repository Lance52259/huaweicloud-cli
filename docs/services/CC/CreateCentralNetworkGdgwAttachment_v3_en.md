# CreateCentralNetworkGdgwAttachment

This API is used to add a global DC gateway to a central network as an attachment.

- Service: CC (CC)
- API Version: v3
- Request: `POST /v3/{{domain_id}}/gcn/central-network/{{central_network_id}}/gdgw-attachments`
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
  --central_network_gdgw_attachment.enterprise_router_id
    required    string    body    Enterprise router ID.
  --central_network_gdgw_attachment.enterprise_router_project_id
    required    string    body    Project ID of the enterprise router.
  --central_network_gdgw_attachment.enterprise_router_region_id
    required    string    body    Region ID of an enterprise router.
  --central_network_gdgw_attachment.global_dc_gateway_id
    required    string    body    Global DC gateway ID.
  --central_network_gdgw_attachment.global_dc_gateway_project_id
    required    string    body    Project ID of the global DC gateway.
  --central_network_gdgw_attachment.global_dc_gateway_region_id
    required    string    body    Region ID of the global DC gateway.
  --central_network_gdgw_attachment.name
    required    string    body    Instance name.
  --central_network_gdgw_attachment.auto_associate_route_enabled
    optional    boolean    body    Whether to enable Default Route Table Association.
  --central_network_gdgw_attachment.auto_propagate_route_enabled
    optional    boolean    body    Whether to enable Default Route Table Propagation.
  --central_network_gdgw_attachment.central_network_plane_id
    optional    string    body    ID of the central network plane.
  --central_network_gdgw_attachment.description
    optional    string    body    Resource description. Angle brackets (<>) are not allowed.
```

## Examples

1. Run `hcloud CC CreateCentralNetworkGdgwAttachment/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CC CreateCentralNetworkGdgwAttachment/v3 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "central_network_gdgw_attachment": {
      "auto_associate_route_enabled": true,
      "auto_propagate_route_enabled": true,
      "central_network_plane_id": "value",
      "description": "value",
      "enterprise_router_id": "value",
      "enterprise_router_project_id": "value",
      "enterprise_router_region_id": "value",
      "global_dc_gateway_id": "value",
      "global_dc_gateway_project_id": "value",
      "global_dc_gateway_region_id": "value",
      "name": "value"
    }
  },
  "path": {
    "central_network_id": "value",
    "domain_id": "value"
  }
}
```

```bash
hcloud CC CreateCentralNetworkGdgwAttachment/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "central_network_gdgw_attachment": {
    "bandwidth_size": 20,
    "bandwidth_type": "BandwidthPackage",
    "central_network_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
    "central_network_plane_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
    "created_at": "2023-10-09T10:09:28.908Z",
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
    "updated_at": "2023-10-09T10:09:28.908Z"
  },
  "request_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
