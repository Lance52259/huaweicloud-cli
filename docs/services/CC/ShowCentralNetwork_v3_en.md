# ShowCentralNetwork

This API is used to query the details about a central network.

- Service: CC (CC)
- API Version: v3
- Request: `GET /v3/{{domain_id}}/gcn/central-networks/{{central_network_id}}`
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
hcloud CC ShowCentralNetwork/v3 --cli-profile=profileName --central_network_id=value --domain_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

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

### Successful response example (HTTP 200)

```json
{
  "central_network": {
    "created_at": "2023-10-09T06:22:40.856Z",
    "domain_id": "XXX",
    "enterprise_project_id": "0",
    "id": "e096c86f-817c-418c-945c-6b1d8860a15d",
    "name": "name",
    "state": "AVAILABLE",
    "updated_at": "2023-10-09T06:22:40.856Z"
  },
  "request_id": "ebfebe2205832c9ed7c3d1131041cc0f"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
