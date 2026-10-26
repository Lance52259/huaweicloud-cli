# UpdateCentralNetworkGdgwAttachment

This API is used to update a global DC gateway on a central network.

- Service: CC (CC)
- API Version: v3
- Request: `PUT /v3/{{domain_id}}/gcn/central-network/{{central_network_id}}/gdgw-attachments/{{gdgw_attachment_id}}`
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
  --gdgw_attachment_id
    required    string    path    ID of the global DC gateway attachment on the central network.
  --central_network_gdgw_attachment
    required    object    body    -
  --central_network_gdgw_attachment.description
    optional    string    body    Resource description. Angle brackets (<>) are not allowed.
  --central_network_gdgw_attachment.name
    optional    string    body    Instance name.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CC UpdateCentralNetworkGdgwAttachment/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CC UpdateCentralNetworkGdgwAttachment/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "central_network_gdgw_attachment": {
      "description": "value",
      "name": "value"
    }
  },
  "path": {
    "central_network_id": "value",
    "domain_id": "value",
    "gdgw_attachment_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CC UpdateCentralNetworkGdgwAttachment/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "central_network_gdgw_attachment": {
    "bandwidth_size": 20,
    "bandwidth_type": "BandwidthPackage",
    "central_network_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
    "central_network_plane_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
    "created_at": "2023-10-09T10:13:18.045Z",
    "description": "description",
    "domain_id": "XXX",
    "enterprise_router_attachment_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
    "enterprise_router_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
    "enterprise_router_project_id": "XXX",
    "enterprise_router_region_id": "region-abc",
    "enterprise_router_site_code": "site-abc",
    "global_connection_bandwidth_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
    "global_dc_gateway_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
    "global_dc_gateway_peer_link_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
    "global_dc_gateway_project_id": "XXX",
    "global_dc_gateway_region_id": "region-abc",
    "global_dc_gateway_site_code": "site-abc",
    "id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
    "is_frozen": false,
    "name": "name",
    "state": "AVAILABLE",
    "updated_at": "2023-10-09T10:13:18.045Z"
  },
  "request_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
