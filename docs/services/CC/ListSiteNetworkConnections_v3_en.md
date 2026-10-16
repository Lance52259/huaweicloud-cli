# ListSiteNetworkConnections

This API is used to query the list of site network connections.

- Service: CC (CC)
- API Version: v3
- Request: `GET /v3/{{domain_id}}/dcaas/site-network/{{site_network_id}}/connections`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --domain_id
    required    string    path    Account ID.
  --site_network_id
    required    string    path    Site network ID.
```

## Examples

```bash
hcloud CC ListSiteNetworkConnections/v3 --cli-profile=profileName --domain_id=value --site_network_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    Request ID.
  page_info
    string    -
  page_info.next_marker
    string    Backward pagination identifier.
  page_info.previous_marker
    string    Forward pagination identifier.
  page_info.current_count
    integer    Number of the resources in the current list.
  site_connection
    array    List of site network connections.
  site_connection.id
    string    -
  site_connection.site_network_id
    string    Site network ID.
  site_connection.state
    string    -
  site_connection.created_at
    string    Time when the resource was created. The UTC time is in the *yyyy-MM-ddTHH:mm:ss* format.
  site_connection.updated_at
    string    Time when the resource was updated. The UTC time must be in the *yyyy-MM-ddTHH:mm:ss* format.
  site_connection.edge_pair
    array    Definition of the two ends of a site-to-site connection. The length is fixed to an array of 2.
  site_connection.edge_pair.id
    string    -
  site_connection.edge_pair.region_id
    string    -
  site_connection.edge_pair.gateway_id
    string    Gateway ID.
  site_connection.edge_pair.gateway_type
    string    -
  site_connection.edge_pair.site_code
    string    -
  site_connection.edge_pair.project_id
    string    -
  site_connection.cross_region_type
    string    -
  site_connection.global_connection_bandwidth_id
    string    Global connection bandwidth ID.
  site_connection.bandwidth_size
    string    -
  site_connection.is_frozen
    boolean    Whether the resource is frozen.
  site_connection.frozen_effect
    string    -
  site_connection.is_bind_bandwidth
    boolean    Whether a bandwidth package is bound.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "page_info": {
    "current_count": 1,
    "next_marker": "8EDF12u71N...",
    "previous_marker": "8EDF12u71N..."
  },
  "request_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
  "site_connection": [
    {
      "bandwidth_size": 20,
      "created_at": "string",
      "cross_region_type": "intra-region",
      "edge_pair": [
        {
          "gateway_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
          "gateway_type": "GDGW",
          "id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
          "project_id": "32f7402e18154ce5861c9989df956394",
          "region_id": "region-abc",
          "site_code": "site-abc"
        }
      ],
      "frozen_effect": "RELEASABLE",
      "global_connection_bandwidth_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
      "id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
      "is_bind_bandwidth": false,
      "is_frozen": false,
      "site_network_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
      "state": "AVAILABLE",
      "updated_at": "string"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
