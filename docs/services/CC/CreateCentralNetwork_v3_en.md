# CreateCentralNetwork

This API is used to create a central network.

- Service: CC (CC)
- API Version: v3
- Request: `POST /v3/{{domain_id}}/gcn/central-networks`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_id
    required    string    path    Account ID.
  --central_network.name
    required    string    body    Instance name.
  --central_network.auto_associate_route_enabled
    optional    boolean    body    Whether to enable Default Route Table Association.
  --central_network.auto_propagate_route_enabled
    optional    boolean    body    Whether to enable Default Route Table Propagation.
  --central_network.description
    optional    string    body    Resource description. Angle brackets (<>) are not allowed.
  --central_network.enterprise_project_id
    optional    string    body    ID of the enterprise project that the resource belongs to.
  --central_network.policy_document.default_plane
    optional    string    body    Name of the default central network plane.
  --central_network.policy_document.er_instances.[N]
    optional    array<string>    body    Details of the central network.
  --central_network.policy_document.planes.[N]
    optional    array<string>    body    Central network plane document.
  --central_network.tags.[N].key
    optional    string    body    Tag key. The key can contain a maximum of 128 Unicode characters, including letters, digits, hyphens (-), and underscores (_).
  --central_network.tags.[N].value
    optional    string    body    Tag value. The value can contain a maximum of 255 Unicode characters, including letters, digits, hyphens (-), underscores (_), and periods (.).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CC CreateCentralNetwork/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CC CreateCentralNetwork/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "central_network": {
      "auto_associate_route_enabled": true,
      "auto_propagate_route_enabled": true,
      "description": "description",
      "enterprise_project_id": "0c478f9e-73a4-4c45-b9bc-b2c3bfc0d4c0",
      "name": "name",
      "policy_document": {
        "default_plane": "default-plane",
        "er_instances": [
          {}
        ],
        "planes": [
          {}
        ]
      },
      "tags": [
        {
          "key": "key",
          "value": "value"
        }
      ]
    }
  },
  "path": {
    "domain_id": "f87a4b574ba18fbc43fcbdccdcdf48944caa"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CC CreateCentralNetwork/v3 --cli-profile=profileName --cli-jsonInput=request.json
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
    "created_at": "2023-10-09T06:22:40.856Z",
    "domain_id": "XXX",
    "enterprise_project_id": "0",
    "id": "e096c86f-817c-418c-945c-6b1d8860a15d",
    "name": "name",
    "state": "CREATING",
    "updated_at": "2023-10-09T06:22:40.856Z"
  },
  "request_id": "e9837622a6d4f31e4417b5432f42fafe"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
