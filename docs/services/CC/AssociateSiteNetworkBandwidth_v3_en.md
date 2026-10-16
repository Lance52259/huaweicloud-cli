# AssociateSiteNetworkBandwidth

This API is used to bind a global connection bandwidth to a site-to-site connection.

- Service: CC (CC)
- API Version: v3
- Request: `POST /v3/{{domain_id}}/dcaas/site-network/{{site_network_id}}/connections/{{site_connection_id}}/associate`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --domain_id
    required    string    path    Account ID.
  --site_connection_id
    required    string    path    Site-to-site connection ID.
  --site_network_id
    required    string    path    Site network ID.
  --site_connection.bandwidth_size
    optional    integer    body    Bandwidth capacity, in Mbit/s.
  --site_connection.global_connection_bandwidth_id
    optional    string    body    Global connection bandwidth ID.
```

## Examples

1. Run `hcloud CC AssociateSiteNetworkBandwidth/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CC AssociateSiteNetworkBandwidth/v3 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "site_connection": {
      "bandwidth_size": 1,
      "global_connection_bandwidth_id": "value"
    }
  },
  "path": {
    "domain_id": "value",
    "site_connection_id": "value",
    "site_network_id": "value"
  }
}
```

```bash
hcloud CC AssociateSiteNetworkBandwidth/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "request_id": "0050ea65af7e190d9a791d9e69f28e63",
  "site_connection": {
    "bandwidth_size": 0,
    "created_at": "2023-10-09T10:15:32.134Z",
    "cross_region_type": "inter-region",
    "edge_pair": [
      {
        "gateway_id": "1c233723-234c-4b50-8fba-7072b4c6aa1a",
        "gateway_type": "GDGW",
        "id": "1c233723-234c-4b50-8fba-7072b4c6aa1a",
        "project_id": "XXX",
        "region_id": "region-abc",
        "site_code": "region-abc"
      },
      {
        "gateway_id": "8641d7f0-bd0c-49fe-8b70-3649cd7dd9b2",
        "gateway_type": "GDGW",
        "id": "1c233723-234c-4b50-8fba-7072b4c6aa11",
        "project_id": "XXX",
        "region_id": "region-abc",
        "site_code": "region-abc"
      }
    ],
    "id": "eb350a5c-06c1-4b12-9ae4-3820f31faaa0",
    "is_frozen": false,
    "site_network_id": "eb350a5c-06c1-4b12-9ae4-3820f31faaa0",
    "state": "UPDATING",
    "updated_at": "2023-10-09T10:15:32.134Z"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
