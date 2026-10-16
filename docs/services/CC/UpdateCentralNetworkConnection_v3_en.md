# UpdateCentralNetworkConnection

This API is used to update a central network connection. Only the bandwidth capacity can be modified.

- Service: CC (CC)
- API Version: v3
- Request: `PUT /v3/{{domain_id}}/gcn/central-network/{{central_network_id}}/connections/{{connection_id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud CC UpdateCentralNetworkConnection/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CC UpdateCentralNetworkConnection/v3 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "central_network_connection": {
      "bandwidth_size": 1,
      "bandwidth_type": "value",
      "global_connection_bandwidth_id": "value"
    }
  },
  "path": {
    "central_network_id": "value",
    "connection_id": "value",
    "domain_id": "value"
  }
}
```

```bash
hcloud CC UpdateCentralNetworkConnection/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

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
