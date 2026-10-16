# ListFreeBandwidthPackages

This API is used to query the intra-city bandwidth packages available to you.

- Service: CC (CC)
- API Version: v3
- Request: `GET /v3/{{domain_id}}/ccaas/bandwidth-packages/free-packages`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --domain_id
    required    string    path    Account ID.
```

## Examples

```bash
hcloud CC ListFreeBandwidthPackages/v3 --cli-profile=profileName --domain_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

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
