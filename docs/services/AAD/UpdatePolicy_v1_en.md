# UpdatePolicy

Updating Policy

- Service: AAD (AAD)
- API Version: v1
- Request: `PUT /v1/cnad/policies/{{policy_id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --policy_id
    required    string    path    policy id
  --description
    optional    string    body    description
  --icmp
    optional    string    body    ICMP protocol settings. Block: block, Unblock: unblock, Limiting: rate limiting
  --icmp_traffic_limiting
    optional    integer    body    ICMP custom rate limit value. When ICMP is set to limiting, if this value is empty, it indicates no rate limiting.
  --name
    optional    string    body    policy name
  --other
    optional    string    body    Other protocol settings. Block: block, Unblock: unblock, Limiting: rate limiting
  --other_traffic_limiting
    optional    integer    body    Other custom rate limit value. When other is set to limiting, if this value is empty, it indicates no rate limiting.
  --tcp
    optional    string    body    TCP protocol settings. Block: block, Unblock: unblock, Limiting: rate limiting
  --tcp_fragment_rate_limiting
    optional    integer    body    Custom rate limit value for TCP fragmentation. When TCP is set to limiting, if this value is empty, it indicates no rate limiting.
  --tcp_traffic_limiting
    optional    integer    body    Custom TCP rate limit value. When TCP is set to limiting, if this value is empty, it indicates no rate limiting.
  --threshold
    optional    integer    body    clean threshold
  --udp
    optional    string    body    UDP protocol settings. Block: block, Unblock: unblock, Limiting: rate limiting
  --udp_fragment_rate_limiting
    optional    integer    body    Custom rate limit value for UDP fragmentation. When UDP is set to limiting, if this value is empty, it indicates no rate limiting.
  --udp_traffic_limiting
    optional    integer    body    UDP custom rate limit value. In the case of UDP limiting, if this value is empty, it indicates no rate limit.
```

## Examples

1. Run `hcloud AAD UpdatePolicy/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AAD UpdatePolicy/v1 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "description": "value",
    "icmp": "value",
    "icmp_traffic_limiting": 1,
    "name": "value",
    "other": "value",
    "other_traffic_limiting": 1,
    "tcp": "value",
    "tcp_fragment_rate_limiting": 1,
    "tcp_traffic_limiting": 1,
    "threshold": 1,
    "udp": "value",
    "udp_fragment_rate_limiting": 1,
    "udp_traffic_limiting": 1
  },
  "path": {
    "policy_id": "value"
  }
}
```

```bash
hcloud AAD UpdatePolicy/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
