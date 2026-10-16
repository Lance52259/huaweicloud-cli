# CreateInterRegionBandwidth

This API is used to assign an inter-region bandwidth.

- Service: CC (CC)
- API Version: v3
- Request: `POST /v3/{{domain_id}}/ccaas/inter-region-bandwidths`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --domain_id
    required    string    path    Account ID.
  --inter_region_bandwidth.bandwidth
    required    integer    body    Inter-region bandwidth.
  --inter_region_bandwidth.bandwidth_package_id
    required    string    body    Bandwidth package ID.
  --inter_region_bandwidth.cloud_connection_id
    required    string    body    Cloud connection ID.
  --inter_region_bandwidth.inter_region_ids.[N]
    required    array<string>    body    IDs of regions where the inter-region bandwidth is used for communications.
```

## Examples

1. Run `hcloud CC CreateInterRegionBandwidth/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CC CreateInterRegionBandwidth/v3 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "inter_region_bandwidth": {
      "bandwidth": 1,
      "bandwidth_package_id": "value",
      "cloud_connection_id": "value",
      "inter_region_ids": [
        {}
      ]
    }
  },
  "path": {
    "domain_id": "value"
  }
}
```

```bash
hcloud CC CreateInterRegionBandwidth/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "inter_region_bandwidth": {
    "bandwidth": 5,
    "bandwidth_package_id": "XXX",
    "cloud_connection_id": "XXX",
    "created_at": "2023-09-20T11:41:53Z",
    "description": "",
    "domain_id": "XXX",
    "id": "XXX",
    "inter_regions": [
      {
        "id": "XXX",
        "local_region_id": "region_a",
        "project_id": "",
        "remote_region_id": "region_b"
      },
      {
        "id": "XXX",
        "local_region_id": "region_b",
        "project_id": "",
        "remote_region_id": "region_a"
      }
    ],
    "name": "",
    "updated_at": "2023-09-20T11:41:53Z"
  },
  "request_id": "fd403735e22a5213845afbf69425a976"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
