# DeleteCentralNetworkAttachment

This API is used to remove an attachment from a central network.

- Service: CC (CC)
- API Version: v3
- Request: `DELETE /v3/{{domain_id}}/gcn/central-network/{{central_network_id}}/attachments/{{attachment_id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --attachment_id
    required    string    path    ID of the attachment on the central network.
  --central_network_id
    required    string    path    Central network ID.
  --domain_id
    required    string    path    Account ID.
```

## Examples

```bash
hcloud CC DeleteCentralNetworkAttachment/v3 --cli-profile=profileName --attachment_id=value --central_network_id=value --domain_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "central_network_attachment": {
    "attachment_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
    "attachment_instance_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
    "attachment_instance_project_id": "XXX",
    "attachment_instance_region_id": "region-abc",
    "attachment_instance_site_code": "site-abc",
    "attachment_instance_type": "GDGW",
    "bandwidth_size": 20,
    "bandwidth_type": "BandwidthPackage",
    "central_network_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
    "central_network_plane_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
    "created_at": "2023-10-09T10:15:32.134Z",
    "description": "description",
    "domain_id": "XXX",
    "enterprise_router_attachment_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
    "enterprise_router_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
    "enterprise_router_project_id": "XXX",
    "enterprise_router_region_id": "region-abc",
    "enterprise_router_site_code": "site-abc",
    "global_connection_bandwidth_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
    "id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
    "is_frozen": false,
    "name": "name",
    "specification_value": {
      "approved_state": "APPROVING",
      "attached_er_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
      "enterprise_router_table_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
      "hosted_cloud": "HWCloud",
      "reason": "string"
    },
    "state": "AVAILABLE",
    "updated_at": "2023-10-09T10:15:32.134Z"
  },
  "request_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
