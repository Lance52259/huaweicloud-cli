# UpdatePolicy

Updating Policy

- Service: AAD (AAD)
- API Version: v1
- Request: `PUT /v1/cnad/policies/{{policy_id}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud AAD UpdatePolicy/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AAD UpdatePolicy/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "description": "description",
    "icmp": "block",
    "icmp_traffic_limiting": 100,
    "name": "name",
    "other": "block",
    "other_traffic_limiting": 100,
    "tcp": "bloc",
    "tcp_fragment_rate_limiting": 100,
    "tcp_traffic_limiting": 100,
    "threshold": 100,
    "udp": "block",
    "udp_fragment_rate_limiting": 100,
    "udp_traffic_limiting": 100
  },
  "path": {
    "policy_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud AAD UpdatePolicy/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
