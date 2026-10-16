# CreateCentralNetworkErRouteTableAttachment

This API is used to add a route table of an enterprise router as an attachment on a central network.

- Service: CC (CC)
- API Version: v3
- Request: `POST /v3/{{domain_id}}/gcn/central-network/{{central_network_id}}/er-route-table-attachments`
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
  --central_network_er_route_table_attachment.attached_er_id
    required    string    body    ID of an enterprise router added to a central network.
  --central_network_er_route_table_attachment.attached_er_table_id
    required    string    body    Route table ID of an enterprise router added to a central network.
  --central_network_er_route_table_attachment.attached_er_table_project_id
    required    string    body    Project ID of an enterprise router added to a central network.
  --central_network_er_route_table_attachment.attached_er_table_region_id
    required    string    body    Region ID of an enterprise router.
  --central_network_er_route_table_attachment.central_network_plane_id
    required    string    body    ID of the central network plane.
  --central_network_er_route_table_attachment.enterprise_router_id
    required    string    body    Enterprise router ID.
  --central_network_er_route_table_attachment.enterprise_router_project_id
    required    string    body    Project ID of the enterprise router.
  --central_network_er_route_table_attachment.enterprise_router_region_id
    required    string    body    Region ID of an enterprise router.
  --central_network_er_route_table_attachment.enterprise_router_table_id
    required    string    body    ID of the enterprise router route table.
  --central_network_er_route_table_attachment.hosted_cloud
    required    string    body    - **HWCloud**: Huawei Cloud
    - **Ireland**: Ireland site
  --central_network_er_route_table_attachment.name
    required    string    body    Instance name.
  --central_network_er_route_table_attachment.attachment_id
    optional    string    body    Attachment ID of the enterprise router or peer link ID of the global DC gateway.
  --central_network_er_route_table_attachment.auto_associate_route_enabled
    optional    boolean    body    Whether to enable Default Route Table Association.
  --central_network_er_route_table_attachment.auto_propagate_route_enabled
    optional    boolean    body    Whether to enable Default Route Table Propagation.
  --central_network_er_route_table_attachment.description
    optional    string    body    Resource description. Angle brackets (<>) are not allowed.
```

## Examples

1. Run `hcloud CC CreateCentralNetworkErRouteTableAttachment/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CC CreateCentralNetworkErRouteTableAttachment/v3 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "central_network_er_route_table_attachment": {
      "attached_er_id": "value",
      "attached_er_table_id": "value",
      "attached_er_table_project_id": "value",
      "attached_er_table_region_id": "value",
      "attachment_id": "value",
      "auto_associate_route_enabled": true,
      "auto_propagate_route_enabled": true,
      "central_network_plane_id": "value",
      "description": "value",
      "enterprise_router_id": "value",
      "enterprise_router_project_id": "value",
      "enterprise_router_region_id": "value",
      "enterprise_router_table_id": "value",
      "hosted_cloud": "value",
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
hcloud CC CreateCentralNetworkErRouteTableAttachment/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "central_network_er_route_table_attachment": {
    "approved_state": "APPROVING",
    "attached_er_attachment_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
    "attached_er_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
    "attached_er_table_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
    "attached_er_table_project_id": "XXX",
    "attached_er_table_region_id": "region-abc",
    "attached_er_table_site_code": "site-abc",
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
    "enterprise_router_table_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
    "global_connection_bandwidth_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
    "hosted_cloud": "HWCloud",
    "id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
    "is_frozen": false,
    "name": "name",
    "reason": "APPROVING",
    "state": "AVAILABLE",
    "updated_at": "2023-10-09T10:09:28.908Z"
  },
  "request_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
