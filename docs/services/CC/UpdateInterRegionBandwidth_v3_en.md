# UpdateInterRegionBandwidth

This API is used to change the capacity of an inter-region bandwidth.

- Service: CC (CC)
- API Version: v3
- Request: `PUT /v3/{{domain_id}}/ccaas/inter-region-bandwidths/{{id}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_id
    required    string    path    Account ID.
  --id
    required    string    path    Instance ID.
  --inter_region_bandwidth.bandwidth
    required    integer    body    Inter-region bandwidth.
```

## Examples

```bash
hcloud CC UpdateInterRegionBandwidth/v3 --cli-profile=profileName --domain_id=value --id=value --inter_region_bandwidth.bandwidth=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    Request ID.
  inter_region_bandwidth.id
    string    Instance ID.
  inter_region_bandwidth.name
    string    Instance name.
  inter_region_bandwidth.description
    string    Resource description. Angle brackets (<>) are not allowed.
  inter_region_bandwidth.domain_id
    string    ID of the account that the instance belongs to.
  inter_region_bandwidth.created_at
    string    Time when the resource was created. The UTC time is in the *yyyy-MM-ddTHH:mm:ss* format.
  inter_region_bandwidth.updated_at
    string    Time when the resource was updated. The UTC time must be in the *yyyy-MM-ddTHH:mm:ss* format.
  inter_region_bandwidth.cloud_connection_id
    string    Cloud connection ID.
  inter_region_bandwidth.bandwidth_package_id
    string    Bandwidth package ID.
  inter_region_bandwidth.inter_regions.[N]
    array<string>    Inter-region bandwidth details.
  inter_region_bandwidth.bandwidth
    integer    Bandwidth capacity, in Mbit/s.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "inter_region_bandwidth": {
    "bandwidth": 10,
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
    "updated_at": "2023-09-20T11:45:53Z"
  },
  "request_id": "fd403735e22a5213845afbf69425a976"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
