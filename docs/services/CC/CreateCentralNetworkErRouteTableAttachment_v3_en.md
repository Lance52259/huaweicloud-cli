# CreateCentralNetworkErRouteTableAttachment

This API is used to add a route table of an enterprise router as an attachment on a central network.

- Service: CC (CC)
- API Version: v3
- Request: `POST /v3/{{domain_id}}/gcn/central-network/{{central_network_id}}/er-route-table-attachments`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CC CreateCentralNetworkErRouteTableAttachment/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CC CreateCentralNetworkErRouteTableAttachment/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "central_network_er_route_table_attachment": {
      "attached_er_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
      "attached_er_table_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
      "attached_er_table_project_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
      "attached_er_table_region_id": "region-abc",
      "attachment_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
      "auto_associate_route_enabled": true,
      "auto_propagate_route_enabled": true,
      "central_network_plane_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
      "description": "description",
      "enterprise_router_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
      "enterprise_router_project_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
      "enterprise_router_region_id": "region-abc",
      "enterprise_router_table_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
      "hosted_cloud": "HWCloud",
      "name": "name"
    }
  },
  "path": {
    "central_network_id": "b3983675-4c10-46b0-b451-ab2280b025d5",
    "domain_id": "f87a4b574ba18fbc43fcbdccdcdf48944caa"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CC CreateCentralNetworkErRouteTableAttachment/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 202) fields:

```text
  request_id
    string    Request ID.
  central_network_er_route_table_attachment.id
    string    Instance ID.
  central_network_er_route_table_attachment.name
    string    Instance name.
  central_network_er_route_table_attachment.description
    string    Resource description. Angle brackets (<>) are not allowed.
  central_network_er_route_table_attachment.domain_id
    string    ID of the account that the instance belongs to.
  central_network_er_route_table_attachment.state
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
  central_network_er_route_table_attachment.created_at
    string    Time when the resource was created. The UTC time is in the *yyyy-MM-ddTHH:mm:ss* format.
  central_network_er_route_table_attachment.updated_at
    string    Time when the resource was updated. The UTC time must be in the *yyyy-MM-ddTHH:mm:ss* format.
  central_network_er_route_table_attachment.central_network_id
    string    Central network ID.
  central_network_er_route_table_attachment.central_network_plane_id
    string    ID of the central network plane.
  central_network_er_route_table_attachment.global_connection_bandwidth_id
    string    Global connection bandwidth ID.
  central_network_er_route_table_attachment.is_frozen
    boolean    Whether the resource is frozen.
  central_network_er_route_table_attachment.bandwidth_type
    string    Bandwidth type. The bandwidth types are as follows:
    
    - **BandwidthPackage**: A global connection bandwidth billed by fixed bandwidth is required, and cross-site connection bandwidths are assigned from the global connection bandwidth.
    - **TestBandwidth**: The test bandwidth is free. Only the minimum bandwidth is used for testing cross-region connectivity.
  central_network_er_route_table_attachment.bandwidth_size
    integer    Bandwidth capacity, in Mbit/s.
  central_network_er_route_table_attachment.enterprise_router_id
    string    Enterprise router ID.
  central_network_er_route_table_attachment.enterprise_router_project_id
    string    Project ID of the enterprise router.
  central_network_er_route_table_attachment.enterprise_router_region_id
    string    Region ID of an enterprise router.
  central_network_er_route_table_attachment.enterprise_router_attachment_id
    string    Attachment ID of the enterprise router.
  central_network_er_route_table_attachment.auto_associate_route_enabled
    boolean    Whether to enable Default Route Table Association.
  central_network_er_route_table_attachment.auto_propagate_route_enabled
    boolean    Whether to enable Default Route Table Propagation.
  central_network_er_route_table_attachment.enterprise_router_table_id
    string    ID of the enterprise router route table.
  central_network_er_route_table_attachment.enterprise_router_site_code
    string    Site code of the enterprise router on a central network.
  central_network_er_route_table_attachment.attached_er_table_project_id
    string    Project ID of an enterprise router added to a central network.
  central_network_er_route_table_attachment.attached_er_table_region_id
    string    Region ID of an enterprise router.
  central_network_er_route_table_attachment.attached_er_id
    string    ID of an enterprise router added to a central network.
  central_network_er_route_table_attachment.attached_er_table_id
    string    Route table ID of an enterprise router added to a central network.
  central_network_er_route_table_attachment.attached_er_attachment_id
    string    Attachment ID of an enterprise router added to a central network.
  central_network_er_route_table_attachment.attached_er_table_site_code
    string    Site code of an enterprise router added to a central network.
  central_network_er_route_table_attachment.hosted_cloud
    string    - **HWCloud**: Huawei Cloud
    - **Ireland**: Ireland site
  central_network_er_route_table_attachment.approved_state
    string    Approval status.
    
    - **APPROVING**: Approving
    - **APPROVED**: Approved
    - **UNAPPROVED**: Approval failed
  central_network_er_route_table_attachment.reason
    string    Reason for rejecting an enterprise router route table as an attachment.
```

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
