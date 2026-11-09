# DeleteCentralNetworkAttachment

This API is used to remove an attachment from a central network.

- Service: CC (CC)
- API Version: v3
- Request: `DELETE /v3/{{domain_id}}/gcn/central-network/{{central_network_id}}/attachments/{{attachment_id}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

## Output

Successful response (HTTP 202) fields:

```text
  request_id
    string    Request ID.
  central_network_attachment.id
    string    Instance ID.
  central_network_attachment.name
    string    Instance name.
  central_network_attachment.description
    string    Resource description. Angle brackets (<>) are not allowed.
  central_network_attachment.domain_id
    string    ID of the account that the instance belongs to.
  central_network_attachment.state
    string    Central network connection status.
    
    - **AVAILABLE**: The connection is available.
    - **CREATING**: The connection is being created.
    - **UPDATING**: The connection is being updated.
    - **DELETING**: The connection is being deleted.
    - **FREEZING**: The connection is being frozen.
    - **UNFREEZING**: The connection is being unfrozen.
    - **RECOVERING**: The connection is being recovered.
    - **FAILED**: The operation on the connection failed.
    - **DELETED**: The connection is deleted.
    - **APPROVING**: The connection is being approved.
    - **APPROVED**: The connection is approved.
    - **UNAPPROVED**: The approval failed.
  central_network_attachment.created_at
    string    Time when the resource was created. The UTC time is in the *yyyy-MM-ddTHH:mm:ss* format.
  central_network_attachment.updated_at
    string    Time when the resource was updated. The UTC time must be in the *yyyy-MM-ddTHH:mm:ss* format.
  central_network_attachment.central_network_id
    string    Central network ID.
  central_network_attachment.central_network_plane_id
    string    ID of the central network plane.
  central_network_attachment.global_connection_bandwidth_id
    string    Global connection bandwidth ID.
  central_network_attachment.bandwidth_type
    string    Bandwidth type. The bandwidth types are as follows:
    
    - **BandwidthPackage**: A global connection bandwidth billed by fixed bandwidth is required, and cross-site connection bandwidths are assigned from the global connection bandwidth.
    - **TestBandwidth**: The test bandwidth is free. Only the minimum bandwidth is used for testing cross-region connectivity.
  central_network_attachment.bandwidth_size
    integer    Bandwidth capacity, in Mbit/s.
  central_network_attachment.is_frozen
    boolean    Whether the resource is frozen.
  central_network_attachment.enterprise_router_id
    string    Enterprise router ID.
  central_network_attachment.enterprise_router_project_id
    string    Project ID of the enterprise router.
  central_network_attachment.enterprise_router_region_id
    string    Region ID of an enterprise router.
  central_network_attachment.enterprise_router_attachment_id
    string    Attachment ID of the enterprise router.
  central_network_attachment.attachment_instance_type
    string    Type of the resource that can be added to a central network as an attachment. The value can be **GDGW** (global DC gateway) or **ER_ROUTE_TABLE** (enterprise router route table).
  central_network_attachment.attachment_instance_id
    string    ID of the resource used as an attachment on the central network, for example, enterprise router route table ID or global DC gateway ID.
  central_network_attachment.attachment_id
    string    Attachment ID of the enterprise router or peer link ID of the global DC gateway.
  central_network_attachment.attachment_instance_project_id
    string    Project ID of the resource used as an attachment on the central network.
  central_network_attachment.attachment_instance_region_id
    string    Region ID of the resource used as an attachment on the central network.
  central_network_attachment.attachment_instance_site_code
    string    Site code of the resource used as an attachment on the central network.
  central_network_attachment.enterprise_router_site_code
    string    Site code of the enterprise router on a central network.
  central_network_attachment.specification_value.auto_associate_route_enabled
    boolean    Whether to enable Default Route Table Association.
  central_network_attachment.specification_value.auto_propagate_route_enabled
    boolean    Whether to enable Default Route Table Propagation.
  central_network_attachment.specification_value.enterprise_router_table_id
    string    ID of the enterprise router route table.
  central_network_attachment.specification_value.attachment_parent_instance_id
    string    ID of the parent resource of an attachment. Here it is the ID of the enterprise router.
  central_network_attachment.specification_value.hosted_cloud
    string    - **HWCloud**: Huawei Cloud
    - **Ireland**: Ireland site
  central_network_attachment.specification_value.approved_state
    string    Approval status.
    
    - **APPROVING**: Approving
    - **APPROVED**: Approved
    - **UNAPPROVED**: Approval failed
  central_network_attachment.specification_value.reason
    string    Reason for rejecting attachment creation.
```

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
