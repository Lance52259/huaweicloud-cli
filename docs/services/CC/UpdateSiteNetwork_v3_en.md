# UpdateSiteNetwork

This API is used to update a site network.

- Service: CC (CC)
- API Version: v3
- Request: `PUT /v3/{{domain_id}}/dcaas/site-networks/{{site_network_id}}`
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
  --site_network.description
    optional    string    body    Resource description. Angle brackets (<>) are not allowed.
  --site_network.name
    optional    string    body    Instance name.
  --site_network.tags.[N].key
    optional    string    body    Tag key. The key can contain a maximum of 128 Unicode characters, including letters, digits, hyphens (-), and underscores (_).
  --site_network.tags.[N].value
    optional    string    body    Tag value. The value can contain a maximum of 255 Unicode characters, including letters, digits, hyphens (-), underscores (_), and periods (.).
```

## Examples

1. Run `hcloud CC UpdateSiteNetwork/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CC UpdateSiteNetwork/v3 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "site_network": {
      "description": "value",
      "name": "value",
      "tags": [
        {
          "key": "value",
          "value": "value"
        }
      ]
    }
  },
  "path": {
    "domain_id": "value",
    "site_network_id": "value"
  }
}
```

```bash
hcloud CC UpdateSiteNetwork/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "request_id": "0050ea65af7e190d9a791d9e69f28e63",
  "site_network": {
    "apply_policy_id": "43ad756e-2780-463e-a8ed-27a5bd77b7a7",
    "connections": [
      {
        "bandwidth_size": 20,
        "cross_region_type": "inter-region",
        "edge_pair": [
          {
            "gateway_id": "8641d7f0-bd0c-49fe-8b70-3649cd7dd9b1",
            "gateway_type": "GDGW",
            "id": "1c233723-234c-4b50-8fba-7072b4c6aa1a",
            "project_id": "XXX",
            "region_id": "region-abc",
            "site_code": "region-abc"
          },
          {
            "gateway_id": "8641d7f0-bd0c-49fe-8b70-3649cd7dd9b1",
            "gateway_type": "GDGW",
            "id": "1c233723-234c-4b50-8fba-7072b4c6aa11",
            "project_id": "XXX",
            "region_id": "region-abc",
            "site_code": "region-abc"
          }
        ],
        "global_connection_bandwidth_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
        "id": "1c233723-234c-4b50-8fba-7072b4c6aa1a",
        "is_bind_bandwidth": false,
        "is_frozen": false,
        "state": "AVAILABLE"
      }
    ],
    "created_at": "2023-10-09T10:15:32.134Z",
    "domain_id": "XXX",
    "enterprise_project_id": "0",
    "id": "eb350a5c-06c1-4b12-9ae4-3820f31faaa0",
    "name": "er-connection",
    "sites": [
      {
        "gateway_id": "1c233723-234c-4b50-8fba-7072b4c6aa1a",
        "gateway_type": "GDGW",
        "project_id": "XXX",
        "region_id": "region-abc",
        "site_code": "region-abc"
      },
      {
        "gateway_id": "8641d7f0-bd0c-49fe-8b70-3649cd7dd9b1",
        "gateway_type": "GDGW",
        "project_id": "XXX",
        "region_id": "region-abc",
        "site_code": "region-abc"
      }
    ],
    "state": "AVAILABLE",
    "topology": "p2p",
    "updated_at": "2023-10-09T10:15:32.134Z"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
