# ShowBlockStatistics

Querying Block Statistics

- Service: AAD (AAD)
- API Version: v1
- Request: `GET /v1/unblockservice/{{domain_id}}/block-statistics`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_id
    required    string    path    domain id
```

## Examples

```bash
hcloud AAD ShowBlockStatistics/v1 --cli-profile=profileName --domain_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_unblocking_times
    integer    total times of unblocking
  manual_unblocking_times
    integer    times of manual unblocking
  automatic_unblocking_times
    integer    times of automatic unblocking
  current_blocked_ip_numbers
    integer    current number of blocked ips
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "automatic_unblocking_times": 5,
  "current_blocked_ip_numbers": 1,
  "manual_unblocking_times": 3,
  "total_unblocking_times": 8
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
