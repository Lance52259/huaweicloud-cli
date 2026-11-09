# UpdateCentralNetworkConnection

This API is used to update a central network connection. Only the bandwidth capacity can be modified.

- Service: CC (CC)
- API Version: v3
- Request: `PUT /v3/{{domain_id}}/gcn/central-network/{{central_network_id}}/connections/{{connection_id}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --central_network_id
    required    string    path    Central network ID.
  --connection_id
    required    string    path    ID of the connection on the central network.
  --domain_id
    required    string    path    Account ID.
  --central_network_connection.bandwidth_type
    required    string    body    Bandwidth type. The bandwidth types are as follows:
    
    - **BandwidthPackage**: A global connection bandwidth billed by fixed bandwidth is required, and cross-site connection bandwidths are assigned from the global connection bandwidth.
    - **TestBandwidth**: The test bandwidth is free. Only the minimum bandwidth is used for testing cross-region connectivity.
  --central_network_connection.bandwidth_size
    optional    integer    body    Bandwidth capacity, in Mbit/s.
  --central_network_connection.global_connection_bandwidth_id
    optional    string    body    Global connection bandwidth ID.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CC UpdateCentralNetworkConnection/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CC UpdateCentralNetworkConnection/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "central_network_connection": {
      "bandwidth_size": 20,
      "bandwidth_type": "BandwidthPackage",
      "global_connection_bandwidth_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b"
    }
  },
  "path": {
    "central_network_id": "b3983675-4c10-46b0-b451-ab2280b025d5",
    "connection_id": [
      "9b49602e-efab-4f9f-8348-8ce5ce5701df"
    ],
    "domain_id": "f87a4b574ba18fbc43fcbdccdcdf48944caa"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CC UpdateCentralNetworkConnection/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 202) fields:

```text
  request_id
    string    Request ID.
  central_network_connection.id
    string    Instance ID.
  central_network_connection.name
    string    Instance name.
  central_network_connection.description
    string    Resource description. Angle brackets (<>) are not allowed.
  central_network_connection.domain_id
    string    ID of the account that the instance belongs to.
  central_network_connection.enterprise_project_id
    string    ID of the enterprise project that the resource belongs to.
  central_network_connection.central_network_id
    string    Central network ID.
  central_network_connection.central_network_plane_id
    string    ID of the central network plane.
  central_network_connection.global_connection_bandwidth_id
    string    Global connection bandwidth ID.
  central_network_connection.bandwidth_type
    string    Bandwidth type. The bandwidth types are as follows:
    
    - **BandwidthPackage**: A global connection bandwidth billed by fixed bandwidth is required, and cross-site connection bandwidths are assigned from the global connection bandwidth.
    - **TestBandwidth**: The test bandwidth is free. Only the minimum bandwidth is used for testing cross-region connectivity.
  central_network_connection.bandwidth_size
    integer    Bandwidth capacity, in Mbit/s.
  central_network_connection.state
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
  central_network_connection.is_frozen
    boolean    Whether the resource is frozen.
  central_network_connection.connection_type
    string    Type of a central network connection.
    
    - **ER-ER**: peering connection between enterprise routers
    - **ER-GDGW**: connection between an enterprise router and a global DC gateway
    - **ER-ER_ROUTE_TABLE**: connection between an enterprise router and an enterprise router route table
  central_network_connection.connection_point_pair.[N]
    array<string>    Central network connection point.
  central_network_connection.index
    integer    Multi-connection index code.
  central_network_connection.created_at
    string    Time when the resource was created. The UTC time is in the *yyyy-MM-ddTHH:mm:ss* format.
  central_network_connection.updated_at
    string    Time when the resource was updated. The UTC time must be in the *yyyy-MM-ddTHH:mm:ss* format.
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "central_network_connection": {
    "bandwidth_type": "TestBandwidth",
    "central_network_id": "43ad756e-2780-463e-a8ed-27a5bd77b7a7",
    "central_network_plane_id": "238f60d5-ed1a-4508-8473-45509c530c8f",
    "connection_point_pair": [
      {
        "id": "1c233723-234c-4b50-8fba-7072b4c6aa1a",
        "instance_id": "d238dd85-f769-485b-aa05-d20e1d3889df",
        "project_id": "XXX",
        "region_id": "region-abc",
        "site_code": "region-abc",
        "type": "ER"
      },
      {
        "id": "8641d7f0-bd0c-49fe-8b70-3649cd7dd9b1",
        "instance_id": "96abbb18-4a77-4103-aa8e-b1c836154282",
        "project_id": "XXX",
        "region_id": "region-abc",
        "site_code": "region-abc",
        "type": "ER"
      }
    ],
    "connection_type": "ER-ER",
    "created_at": "2023-10-09T08:02:43.31Z",
    "domain_id": "XXX",
    "enterprise_project_id": "0",
    "id": "eb350a5c-06c1-4b12-9ae4-3820f31faaa0",
    "is_frozen": false,
    "name": "er-connection",
    "state": "UPDATING",
    "updated_at": "2023-10-09T08:02:43.307Z"
  },
  "request_id": "e108915cd5de228ef252be95ce6ef2c2"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
