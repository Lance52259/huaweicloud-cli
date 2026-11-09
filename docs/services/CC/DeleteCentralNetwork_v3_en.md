# DeleteCentralNetwork

This API is used to delete a central network. Remove the attachments before deleting the central network.

- Service: CC (CC)
- API Version: v3
- Request: `DELETE /v3/{{domain_id}}/gcn/central-networks/{{central_network_id}}`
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
```

## Examples

```bash
hcloud CC DeleteCentralNetwork/v3 --cli-profile=profileName --central_network_id=value --domain_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 202) fields:

```text
  request_id
    string    Request ID.
  central_network.id
    string    Instance ID.
  central_network.name
    string    Instance name.
  central_network.description
    string    Resource description. Angle brackets (<>) are not allowed.
  central_network.created_at
    string    Time when the resource was created. The UTC time is in the *yyyy-MM-ddTHH:mm:ss* format.
  central_network.updated_at
    string    Time when the resource was updated. The UTC time must be in the *yyyy-MM-ddTHH:mm:ss* format.
  central_network.domain_id
    string    ID of the account that the instance belongs to.
  central_network.state
    string    Central network status.
    - **AVAILABLE**
    - **UPDATING**
    - **FAILED**
    - **CREATING**
    - **DELETING**
    - **DELETED**
    - **RESTORING**
  central_network.enterprise_project_id
    string    ID of the enterprise project that the resource belongs to.
  central_network.tags.[N].key
    string    Tag key. The key can contain a maximum of 128 Unicode characters, including letters, digits, hyphens (-), and underscores (_).
  central_network.tags.[N].value
    string    Tag value. The value can contain a maximum of 255 Unicode characters, including letters, digits, hyphens (-), underscores (_), and periods (.).
  central_network.default_plane_id
    string    ID of the default central network plane.
  central_network.auto_associate_route_enabled
    boolean    Whether to enable Default Route Table Association.
  central_network.auto_propagate_route_enabled
    boolean    Whether to enable Default Route Table Propagation.
  central_network.planes.[N]
    array<string>    Details of the central network plane.
  central_network.er_instances.[N]
    array<string>    List of enterprise routers on a central network.
  central_network.connections.[N]
    array<string>    List of the enterprise router attachments on a central network.
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "central_network": {
    "connections": [
      {}
    ],
    "er_instances": [
      {}
    ],
    "planes": [
      {
        "associate_er_tables": [
          {}
        ],
        "custom_er_connections": [
          {
            "connection": [
              {}
            ]
          }
        ],
        "exclude_er_connections": [
          [
            {}
          ]
        ],
        "is_full_mesh": true
      }
    ]
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
