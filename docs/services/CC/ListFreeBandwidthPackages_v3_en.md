# ListFreeBandwidthPackages

This API is used to query the intra-city bandwidth packages available to you.

- Service: CC (CC)
- API Version: v3
- Request: `GET /v3/{{domain_id}}/ccaas/bandwidth-packages/free-packages`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_id
    required    string    path    Account ID.
```

## Examples

```bash
hcloud CC ListFreeBandwidthPackages/v3 --cli-profile=profileName --domain_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    Request ID.
  page_info.next_marker
    string    Backward pagination identifier.
  page_info.previous_marker
    string    Forward pagination identifier.
  page_info.current_count
    integer    Number of the resources in the current list.
  free_bandwidth_packages.[N]
    array<string>    Intra-city bandwidth package.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "free_bandwidth_packages": [
    {
      "admin_state_up": true,
      "bandwidth": 100,
      "id": "XXX",
      "local_region_id": "region-abc",
      "remote_region_id": "region-abc"
    }
  ],
  "page_info": {
    "current_count": 1,
    "previous_marker": "XXX"
  },
  "request_id": "XXX"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
