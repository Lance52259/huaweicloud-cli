# ListUnblockQuotaStatistics

Querying Unblock Quota Statistics

- Service: AAD (AAD)
- API Version: v1
- Request: `GET /v1/unblockservice/{{domain_id}}/unblock-quota-statistics`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --domain_id
    required    string    path    domain id
```

## Examples

```bash
hcloud AAD ListUnblockQuotaStatistics/v1 --cli-profile=profileName --domain_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  type
    string    user type
  total_unblocking_quota
    integer    total unblocking quota
  remaining_unblocking_quota
    integer    remaining unblocking quota
  unblocking_quota_today
    integer    unblocking quota today
  remaining_unblocking_quota_today
    integer    remaining unblocking quota today
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "remaining_unblocking_quota": 100,
  "remaining_unblocking_quota_today": 4,
  "total_unblocking_quota": 103,
  "type": "self_unblocking_user",
  "unblocking_quota_today": 4
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
