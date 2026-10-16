# ListGlobalConnectionBandwidthConfigs

This API is used to query the tenant configuration of a global connection bandwidth.

- Service: CC (CC)
- API Version: v3
- Request: `GET /v3/{{domain_id}}/gcb/configs`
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
hcloud CC ListGlobalConnectionBandwidthConfigs/v3 --cli-profile=profileName --domain_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "configs": {
    "bind_limit": 200,
    "charge_mode": [
      "bwd",
      95,
      "95avr"
    ],
    "crossborder": false,
    "gcb_type": [
      "Region",
      "SubArea",
      "Area",
      "TrsArea"
    ],
    "quotas": [
      {
        "quota": 99999999,
        "type": "gcb.size",
        "used": 3451
      },
      {
        "quota": 10000,
        "type": "gcb.count",
        "used": 16
      }
    ],
    "ratio_95peak_guar": 0,
    "services": [
      "GEIP",
      "CC",
      "GCN",
      "GSN"
    ],
    "size_range": [
      {
        "max": 300,
        "min": 2,
        "type": "bwd"
      }
    ],
    "sla_level": [
      "Pt",
      "Au",
      "Ag"
    ]
  },
  "request_id": "61126320a1802d5c6444f9d2d76526c2"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
