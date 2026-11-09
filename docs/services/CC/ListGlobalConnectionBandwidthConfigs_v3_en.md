# ListGlobalConnectionBandwidthConfigs

This API is used to query the tenant configuration of a global connection bandwidth.

- Service: CC (CC)
- API Version: v3
- Request: `GET /v3/{{domain_id}}/gcb/configs`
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
hcloud CC ListGlobalConnectionBandwidthConfigs/v3 --cli-profile=profileName --domain_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    Request ID.
  configs.size_range.[N].type
    string    Billing option of a global connection bandwidth.
    
    Value options:
    
    - **bwd**: billing by bandwidth capacity
    - **95**: standard 95th percentile bandwidth billing
    - **95avr**: average daily 95th percentile bandwidth
  configs.size_range.[N].min
    integer    Minimum global connection bandwidth, in Mbit/s.
  configs.size_range.[N].max
    integer    Maximum global connection bandwidth, in Mbit/s.
  configs.charge_mode.[N]
    array<string>    Billing option.
    
    - **bwd**: billing by bandwidth capacity
    - **95**: standard 95th percentile bandwidth billing
    - **95avr**: average daily 95th percentile bandwidth
  configs.services.[N]
    array<string>    Instance type.
    
    - **Cloud Connect**: cloud connection
    - **GEIP**: global EIP
    - **GCN**: central network
    - **GSN**: site network
  configs.gcb_type.[N]
    array<string>    Bandwidth type.
    
    - **TrsArea**: cross-geographic-region bandwidth
    - **Area**: geographic-region bandwidth
    - **SubArea**: region bandwidth
    - **Region**: multi-city bandwidth
  configs.ratio_95peak_plus
    integer    Percentage of the minimum bandwidth in enhanced 95th percentile bandwidth billing.
  configs.ratio_95peak_guar
    integer    Percentage of the minimum bandwidth in standard 95th percentile bandwidth billing.
  configs.crossborder
    boolean    Whether a cross-border permit is approved.
  configs.quotas.[N].quota
    integer    Quotas.
  configs.quotas.[N].used
    integer    Used quotas.
  configs.quotas.[N].type
    string    Quota type.
    
    - **gcb.size**: global connection bandwidth capacity
    - **gcb.count**: number of global connection bandwidths
  configs.sla_level.[N]
    array<string>    Line grade.
    
    - **Pt**: Platinum
    - **Au**: Gold
    - **Ag**: Silver
  configs.bind_limit
    integer    Maximum number of instances that are allowed to use a shared bandwidth.
  configs.enable_area_bandwidth
    boolean    Whether to enable the geographic region bandwidth.
  configs.enable_change_95
    boolean    Whether standard 95th percentile bandwidth billing can be changed to billing by bandwidth capacity.
  configs.enable_spec_code
    boolean    Whether multiple line specifications are supported.
  configs.ces_enabled
    boolean    Whether to enable Cloud Eye monitoring.
```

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
