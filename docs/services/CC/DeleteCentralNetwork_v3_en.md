# DeleteCentralNetwork

This API is used to delete a central network. Remove the attachments before deleting the central network.

- Service: CC (CC)
- API Version: v3
- Request: `DELETE /v3/{{domain_id}}/gcn/central-networks/{{central_network_id}}`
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
```

## Examples

```bash
hcloud CC DeleteCentralNetwork/v3 --cli-profile=profileName --central_network_id=value --domain_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 202) fields:

```text
  request_id
    string    Request ID.
  central_network
    string    -
  central_network.id
    string    -
  central_network.name
    string    -
  central_network.description
    string    Resource description. Angle brackets (<>) are not allowed.
  central_network.created_at
    string    Time when the resource was created. The UTC time is in the *yyyy-MM-ddTHH:mm:ss* format.
  central_network.updated_at
    string    Time when the resource was updated. The UTC time must be in the *yyyy-MM-ddTHH:mm:ss* format.
  central_network.domain_id
    string    -
  central_network.state
    string    -
  central_network.enterprise_project_id
    string    ID of the enterprise project that the resource belongs to.
  central_network.tags
    array    Resource tags.
  central_network.tags.key
    string    -
  central_network.tags.value
    string    -
  central_network.default_plane_id
    string    ID of the default central network plane.
  central_network.auto_associate_route_enabled
    boolean    Whether to enable Default Route Table Association.
  central_network.auto_propagate_route_enabled
    boolean    Whether to enable Default Route Table Propagation.
  central_network.connections
    array    List of the enterprise router attachments on a central network.
  central_network.connections.id
    string    -
  central_network.connections.plane_id
    string    ID of the central network plane.
  central_network.connections.global_connection_bandwidth_id
    string    Global connection bandwidth ID.
  central_network.connections.bandwidth_size
    string    -
  central_network.connections.connection_type
    string    -
  central_network.connections.index
    integer    Multi-connection index code.
  central_network.connections.connection_point_pair
    array    Both ends of a central network connection. The length is fixed to an array of 2.
  central_network.connections.connection_point_pair.id
    string    -
  central_network.connections.connection_point_pair.project_id
    string    -
  central_network.connections.connection_point_pair.region_id
    string    -
  central_network.connections.connection_point_pair.site_code
    string    -
  central_network.connections.connection_point_pair.instance_id
    string    Instance ID at an end of a connection.
  central_network.connections.connection_point_pair.parent_instance_id
    string    Parent resource ID of the instance at an end of a connection.
  central_network.connections.connection_point_pair.type
    string    -
  central_network.connections.state
    string    -
  central_network.er_instances
    array    List of enterprise routers on a central network.
  central_network.er_instances.id
    string    -
  central_network.er_instances.enterprise_router_id
    string    Enterprise router ID.
  central_network.er_instances.project_id
    string    -
  central_network.er_instances.region_id
    string    -
  central_network.er_instances.asn
    integer    ASN of the network instance when BGP is used for routing.
  central_network.er_instances.site_code
    string    -
  central_network.planes
    array    List of central network planes.
  central_network.planes.id
    string    -
  central_network.planes.name
    string    -
  central_network.planes.associate_er_tables
    array    List of the enterprise routers on a central network.
  central_network.planes.associate_er_tables.project_id
    string    -
  central_network.planes.associate_er_tables.region_id
    string    -
  central_network.planes.associate_er_tables.enterprise_router_id
    string    Enterprise router ID.
  central_network.planes.associate_er_tables.enterprise_router_table_id
    string    ID of the enterprise router route table.
  central_network.planes.custom_er_connections
    array    Custom attachment on an enterprise router added to a central network.
  central_network.planes.custom_er_connections.index
    integer    Connection number.
  central_network.planes.custom_er_connections.connection
    string    -
  central_network.planes.custom_er_connections.connection.project_id
    string    -
  central_network.planes.custom_er_connections.connection.region_id
    string    -
  central_network.planes.custom_er_connections.connection.enterprise_router_id
    string    Enterprise router ID.
  central_network.planes.custom_er_connections.connection.enterprise_router_table_id
    string    ID of the enterprise router route table.
  central_network.planes.exclude_er_connections
    array    Whether to exclude the connections to enterprise routers on the central network.
  central_network.planes.exclude_er_connections.enterprise_router_id
    string    Enterprise router ID.
  central_network.planes.exclude_er_connections.project_id
    string    -
  central_network.planes.exclude_er_connections.region_id
    string    -
  central_network.planes.is_full_mesh
    boolean    Whether the full mesh is used.
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "central_network": {
    "auto_associate_route_enabled": true,
    "auto_propagate_route_enabled": true,
    "connections": [
      {
        "bandwidth_size": 20,
        "connection_point_pair": [
          {
            "id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
            "instance_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
            "parent_instance_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
            "project_id": "32f7402e18154ce5861c9989df956394",
            "region_id": "region-abc",
            "site_code": "site-abc",
            "type": "ER"
          }
        ],
        "connection_type": "ER-ER",
        "global_connection_bandwidth_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
        "id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
        "index": 1,
        "plane_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
        "state": "AVAILABLE"
      }
    ],
    "created_at": "string",
    "default_plane_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
    "description": "description",
    "domain_id": "521bb3d98bed4c6c9ee8669bd0620f76",
    "enterprise_project_id": "0c478f9e-73a4-4c45-b9bc-b2c3bfc0d4c0",
    "er_instances": [
      {
        "asn": 64512,
        "enterprise_router_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
        "id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
        "project_id": "32f7402e18154ce5861c9989df956394",
        "region_id": "region-abc",
        "site_code": "site-abc"
      }
    ],
    "id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
    "name": "name",
    "planes": [
      {
        "associate_er_tables": [
          {
            "enterprise_router_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
            "enterprise_router_table_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
            "project_id": "32f7402e18154ce5861c9989df956394",
            "region_id": "region-abc"
          }
        ],
        "custom_er_connections": [
          {
            "connection": [
              {
                "enterprise_router_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
                "enterprise_router_table_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
                "project_id": null,
                "region_id": null
              }
            ],
            "index": 1
          }
        ],
        "exclude_er_connections": [
          [
            {
              "enterprise_router_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
              "project_id": "32f7402e18154ce5861c9989df956394",
              "region_id": "region-abc"
            }
          ]
        ],
        "id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
        "is_full_mesh": true,
        "name": "name"
      }
    ],
    "state": "AVAILABLE",
    "tags": [
      {
        "key": "key",
        "value": "value"
      }
    ],
    "updated_at": "string"
  },
  "request_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
